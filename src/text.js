// Commit-message tokenizing, stopwords, globs and file-extension → language.

const STOP_EN = `a about above after again against all also am an and any are as at be because been before being
below between both but by can could did do does doing done down during each few for from further had has have
having he her here hers him his how i if in into is it its itself just let me more most my no nor not now of off
on once only or other our ours out over own same she should so some such than that the their them then there
these they this those through to too under until up very was we were what when where which while who whom why
will with would you your yours yet via per etc use used using get got make made new now still some lot lots ok
merge merged merging branch branches pull request requests remote tracking origin into master main head pr wip`;

const STOP_RU = `и в во не что он на я с со как а то все она так его но да ты к у же вы за бы по только ее мне было
вот от меня еще нет о из ему теперь когда даже ну вдруг ли если уже или ни быть был него до вас нибудь опять уж
вам ведь там потом себя ничего ей может они тут где есть надо ней для мы тебя их чем была сам чтоб без будто чего
раз тоже себе под будет ж тогда кто этот того потому этого какой совсем ним здесь этом один почти мой тем чтобы нее
сейчас были куда зачем всех никогда можно при наконец два об другой хоть после над больше тот через эти нас про
всего них какая много разве три эту моя впрочем хорошо свою этой перед иногда лучше чуть том нельзя такой им более
всегда конечно всю между это эти этих этим ещё также ветка ветки мерж мердж слияние`;

export const STOPWORDS = new Set(`${STOP_EN} ${STOP_RU}`.split(/\s+/).filter(Boolean));

const TOKEN_SPLIT = /[^\p{L}\p{N}]+/u;
const HEXISH = /^[0-9a-f]{7,40}$/;

/** Unique interesting words of one commit subject. */
export function wordsOf(subject) {
  const clean = subject
    .toLowerCase()
    .replace(/https?:\/\/\S+/g, ' ')
    .replace(/#\d+/g, ' ');
  const out = new Set();
  for (const w of clean.split(TOKEN_SPLIT)) {
    if (w.length < 3 || w.length > 24) continue;
    if (/^\d+$/.test(w) || HEXISH.test(w)) continue;
    if (STOPWORDS.has(w)) continue;
    out.add(w);
  }
  return out;
}

const CONVENTIONAL = /^(\w+)(?:\([^)]*\))?!?:\s/;
export function commitType(subject) {
  const m = CONVENTIONAL.exec(subject);
  return m ? m[1].toLowerCase() : null;
}

// Files that change a lot without anyone really "working" on them.
export const DEFAULT_EXCLUDES = [
  'package-lock.json', 'yarn.lock', 'pnpm-lock.yaml', 'bun.lockb', 'npm-shrinkwrap.json',
  'Cargo.lock', 'Gemfile.lock', 'composer.lock', 'poetry.lock', 'Pipfile.lock', 'uv.lock',
  'go.sum', 'packages.lock.json', 'Podfile.lock', 'pubspec.lock', 'flake.lock',
  '*.min.js', '*.min.css', '*.map',
];

/** Minimal glob: `*` (no slash), `**` (anything), `?`. Patterns without a slash match the basename. */
export function globToMatcher(pattern) {
  let re = '';
  for (let i = 0; i < pattern.length; i++) {
    const c = pattern[i];
    if (c === '*') {
      if (pattern[i + 1] === '*') {
        re += '.*';
        i++;
        if (pattern[i + 1] === '/') i++;
      } else re += '[^/]*';
    } else if (c === '?') re += '[^/]';
    else re += c.replace(/[.+^${}()|[\]\\]/g, '\\$&');
  }
  const rx = new RegExp(`^${re}$`);
  const basenameOnly = !pattern.includes('/');
  return (path) => rx.test(basenameOnly ? path.slice(path.lastIndexOf('/') + 1) : path);
}

export function makeExcluder(patterns) {
  const ms = patterns.map(globToMatcher);
  return (path) => ms.some((m) => m(path));
}

/** numstat paths may be "old => new" or "dir/{old => new}/f". Keep the new path. */
export function resolveRenamedPath(p) {
  if (!p.includes(' => ')) return p;
  if (p.includes('{')) {
    return p.replace(/\{([^{}]*) => ([^{}]*)\}/g, (_m, _a, b) => b).replace(/\/\/+/g, '/').replace(/^\//, '');
  }
  return p.split(' => ')[1];
}

const LANG = {
  js: 'JavaScript', mjs: 'JavaScript', cjs: 'JavaScript', jsx: 'JavaScript',
  ts: 'TypeScript', tsx: 'TypeScript', mts: 'TypeScript', cts: 'TypeScript',
  py: 'Python', ipynb: 'Jupyter', rb: 'Ruby', go: 'Go', rs: 'Rust', java: 'Java', kt: 'Kotlin', kts: 'Kotlin',
  scala: 'Scala', swift: 'Swift', m: 'Objective-C', mm: 'Objective-C', c: 'C', h: 'C/C++ header',
  cc: 'C++', cpp: 'C++', cxx: 'C++', hpp: 'C++', hh: 'C++', cs: 'C#', fs: 'F#', vb: 'Visual Basic',
  php: 'PHP', pl: 'Perl', lua: 'Lua', r: 'R', jl: 'Julia', dart: 'Dart', ex: 'Elixir', exs: 'Elixir',
  erl: 'Erlang', hs: 'Haskell', clj: 'Clojure', ml: 'OCaml', zig: 'Zig', nim: 'Nim', sol: 'Solidity',
  sh: 'Shell', bash: 'Shell', zsh: 'Shell', fish: 'Shell', ps1: 'PowerShell', bat: 'Batch',
  html: 'HTML', htm: 'HTML', css: 'CSS', scss: 'SCSS', sass: 'SCSS', less: 'Less',
  vue: 'Vue', svelte: 'Svelte', astro: 'Astro',
  sql: 'SQL', graphql: 'GraphQL', gql: 'GraphQL', proto: 'Protobuf',
  md: 'Markdown', mdx: 'Markdown', rst: 'reStructuredText', tex: 'TeX',
  json: 'JSON', yaml: 'YAML', yml: 'YAML', toml: 'TOML', xml: 'XML', ini: 'INI',
  tf: 'Terraform', hcl: 'HCL', nix: 'Nix', gradle: 'Gradle', cmake: 'CMake',
  shader: 'Shaders', hlsl: 'Shaders', glsl: 'Shaders', cginc: 'Shaders', compute: 'Shaders', wgsl: 'Shaders',
  unity: 'Unity scenes', prefab: 'Unity prefabs', asset: 'Unity assets', mat: 'Unity assets', anim: 'Unity assets',
  controller: 'Unity assets', meta: 'Unity meta',
  gd: 'GDScript', tscn: 'Godot scenes', uasset: 'Unreal assets', umap: 'Unreal assets',
};
const SPECIAL = { Dockerfile: 'Dockerfile', Makefile: 'Makefile', 'CMakeLists.txt': 'CMake' };

export function languageOf(path) {
  const base = path.slice(path.lastIndexOf('/') + 1);
  if (SPECIAL[base]) return SPECIAL[base];
  const dot = base.lastIndexOf('.');
  if (dot <= 0) return null;
  return LANG[base.slice(dot + 1).toLowerCase()] || null;
}

const BOT = /\[bot\]|(^|[^a-z])bot$|dependabot|renovate|github-actions|greenkeeper|snyk|semantic-release|allcontributors|pre-commit-ci/i;
export function isBot(name, email) {
  return BOT.test(name) || /\[bot\]@/i.test(email) || /^(bot|noreply-bot)@/i.test(email);
}
