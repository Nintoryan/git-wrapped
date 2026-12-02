import { parseArgs } from 'node:util';
import { readFileSync, writeFileSync, mkdtempSync, rmSync, existsSync, statSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve, basename } from 'node:path';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { collectRepo } from './collect.js';
import { analyze, DATA_VERSION } from './analyze.js';
import { renderHtml } from './render/html.js';
import { loadTheme, listThemes } from './themes.js';
import { detectLang, LANGS } from './i18n.js';
import { isGitRepo, cloneBare } from './git.js';
import { DEFAULT_EXCLUDES } from './text.js';

const pkg = JSON.parse(readFileSync(fileURLToPath(new URL('../package.json', import.meta.url)), 'utf8'));

const HELP = `
git-wrapped ${pkg.version} — a "year in review" slideshow for your git repositories.
Runs 100% locally. The result is one self-contained HTML file.

Usage
  git-wrapped [repo ...] [options]
  git wrapped [repo ...] [options]        (works as a git subcommand too)

  repo   a local path (default: current directory) or a clone URL.
         URLs are cloned into a temp dir with your own git credentials and deleted afterwards.

Options
  -y, --year <yyyy>        Year to review (default: this year; last year during January)
  -o, --out <file>         Output HTML file (default: git-wrapped-<year>.html)
  -t, --theme <name|file>  Built-in theme or path to a theme .json (default: minimal)
      --accent <color>     Override the theme's accent colour, e.g. "#ff5a1f"
  -l, --lang <en|ru>       Language of the slides (default: from $LANG)
      --title <text>       Title on the first slide (default: repository names)
      --outro <text>       Message on the last slide
  -b, --branch <ref>       Only scan these refs (repeatable). Default: all branches and tags
  -x, --exclude <glob>     Ignore matching files in line/file stats (repeatable)
      --no-default-excludes  Don't ignore lockfiles and minified files
      --include-bots       Keep dependabot, renovate & co.
      --anonymize          Replace contributor names with "Contributor N"
      --top <n>            Contributors to show (default: 15)
      --json <file>        Also write the computed stats as JSON
      --from-json <file>   Render from a stats JSON instead of reading git
      --open               Open the report in your browser when done
      --list-themes        Show built-in themes
  -q, --quiet              Only print errors
  -h, --help               Show this help
  -v, --version            Show version

Examples
  git-wrapped                                   # current repo, this year
  git-wrapped ~/code/api ~/code/web -y 2025 -t midnight --open
  git-wrapped https://github.com/you/project.git --lang ru
  git-wrapped . --theme ./brand.json --anonymize --json stats.json
`;

function defaultYear(now = new Date()) {
  return now.getMonth() === 0 ? now.getFullYear() - 1 : now.getFullYear();
}

const isUrl = (s) => /^(https?|ssh|git):\/\//.test(s) || /^[\w.-]+@[\w.-]+:/.test(s);

function repoNameFromUrl(url) {
  return basename(url.replace(/\/+$/, '')).replace(/\.git$/, '') || 'repository';
}

function openInBrowser(file) {
  const [cmd, args] = process.platform === 'darwin' ? ['open', [file]]
    : process.platform === 'win32' ? ['cmd', ['/c', 'start', '""', file]]
      : ['xdg-open', [file]];
  spawn(cmd, args, { stdio: 'ignore', detached: true }).on('error', () => {}).unref();
}

export async function main(argv = process.argv.slice(2)) {
  let args;
  try {
    args = parseArgs({
      args: argv,
      allowPositionals: true,
      options: {
        year: { type: 'string', short: 'y' },
        out: { type: 'string', short: 'o' },
        theme: { type: 'string', short: 't', default: 'minimal' },
        accent: { type: 'string' },
        lang: { type: 'string', short: 'l' },
        title: { type: 'string' },
        outro: { type: 'string' },
        branch: { type: 'string', short: 'b', multiple: true },
        exclude: { type: 'string', short: 'x', multiple: true },
        'no-default-excludes': { type: 'boolean', default: false },
        'include-bots': { type: 'boolean', default: false },
        anonymize: { type: 'boolean', default: false },
        top: { type: 'string', default: '15' },
        json: { type: 'string' },
        'from-json': { type: 'string' },
        open: { type: 'boolean', default: false },
        'list-themes': { type: 'boolean', default: false },
        quiet: { type: 'boolean', short: 'q', default: false },
        help: { type: 'boolean', short: 'h', default: false },
        version: { type: 'boolean', short: 'v', default: false },
      },
    });
  } catch (e) {
    console.error(`git-wrapped: ${e.message}\nRun git-wrapped --help for usage.`);
    return 2;
  }
  const o = args.values;
  if (o.help) { console.log(HELP); return 0; }
  if (o.version) { console.log(pkg.version); return 0; }
  if (o['list-themes']) {
    for (const t of listThemes()) console.log(`  ${t.name.padEnd(10)} ${t.description}`);
    return 0;
  }
  const log = o.quiet ? () => {} : (m) => process.stderr.write(`${m}\n`);

  const lang = o.lang || detectLang();
  if (!LANGS[lang]) { console.error(`git-wrapped: unsupported language "${lang}" (available: ${Object.keys(LANGS).join(', ')})`); return 2; }
  if ((o.branch || []).some((b) => b.startsWith('-'))) { console.error('git-wrapped: --branch must be a ref name'); return 2; }
  const top = Number.parseInt(o.top, 10);
  if (!(top > 0)) { console.error('git-wrapped: --top must be a positive number'); return 2; }

  let theme;
  try {
    theme = loadTheme(o.theme, { accent: o.accent });
  } catch (e) {
    console.error(`git-wrapped: ${e.message}`);
    return 2;
  }

  let data;
  if (o['from-json']) {
    data = JSON.parse(readFileSync(o['from-json'], 'utf8'));
    if (data.version !== DATA_VERSION) { console.error('git-wrapped: this JSON was made by an incompatible version'); return 2; }
  } else {
    const year = o.year ? Number.parseInt(o.year, 10) : defaultYear();
    if (!(year > 1970 && year < 3000)) { console.error(`git-wrapped: invalid year "${o.year}"`); return 2; }
    const targets = args.positionals.length ? args.positionals : ['.'];
    const temp = [];
    const repos = [];
    try {
      for (const target of targets) {
        let dir;
        let name;
        if (isUrl(target)) {
          const tmp = mkdtempSync(join(tmpdir(), 'git-wrapped-'));
          temp.push(tmp);
          dir = join(tmp, 'repo.git');
          name = repoNameFromUrl(target);
          log(`↓ cloning ${target}`);
          await cloneBare(target, dir);
        } else {
          dir = resolve(target);
          if (!existsSync(dir) || !statSync(dir).isDirectory()) throw new Error(`Not a directory: ${target}`);
          if (!(await isGitRepo(dir))) throw new Error(`Not a git repository: ${target}`);
          name = basename(dir).replace(/\.git$/, '') || basename(dir);
        }
        log(`… reading ${name}`);
        const raw = await collectRepo(dir, { year, branches: o.branch });
        repos.push({ name, ...raw });
      }
    } catch (e) {
      console.error(`git-wrapped: ${e.message}`);
      return 1;
    } finally {
      for (const t of temp) rmSync(t, { recursive: true, force: true });
    }
    // Disambiguate identical folder names.
    const counts = new Map();
    for (const r of repos) {
      const n = (counts.get(r.name) || 0) + 1;
      counts.set(r.name, n);
      if (n > 1) r.name = `${r.name} (${n})`;
    }

    const excludes = [...(o['no-default-excludes'] ? [] : DEFAULT_EXCLUDES), ...(o.exclude || [])];
    data = analyze(repos, { year, excludes, includeBots: o['include-bots'], anonymize: o.anonymize, topAuthors: top });
    if (!data.totals.commits) {
      console.error(`git-wrapped: no commits found in ${year}. Try another --year?`);
      return 1;
    }
  }

  if (o.json) {
    writeFileSync(o.json, `${JSON.stringify(data, null, 2)}\n`);
    log(`✓ stats → ${o.json}`);
  }

  const out = resolve(o.out || `git-wrapped-${data.year}.html`);
  writeFileSync(out, renderHtml(data, { theme, lang, title: o.title, outro: o.outro }));
  log(`✓ ${data.totals.commits} commits from ${data.totals.authors} contributor(s) → ${out}`);
  if (o.open) openInBrowser(out);
  return 0;
}
