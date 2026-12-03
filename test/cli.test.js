import { test, before, after } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync, readFileSync, existsSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execFileSync } from 'node:child_process';
import { main } from '../src/cli.js';
import { loadTheme } from '../src/themes.js';

let dir;
let repoDir;

function commit(file, content, name, email, date, msg) {
  writeFileSync(join(repoDir, file), content);
  execFileSync('git', ['-C', repoDir, 'add', '-A']);
  execFileSync('git', ['-C', repoDir, 'commit', '-q', '-m', msg], {
    env: { ...process.env, GIT_AUTHOR_NAME: name, GIT_AUTHOR_EMAIL: email, GIT_AUTHOR_DATE: date, GIT_COMMITTER_NAME: name, GIT_COMMITTER_EMAIL: email, GIT_COMMITTER_DATE: date },
  });
}

before(() => {
  dir = mkdtempSync(join(tmpdir(), 'gw-test-'));
  repoDir = join(dir, 'my-project');
  execFileSync('git', ['init', '-q', '-b', 'main', repoDir]);
  commit('a.js', 'one\n', 'Old Timer', 'old@x.com', '2024-06-01T10:00:00+02:00', 'init');
  commit('a.js', 'one\ntwo\n', 'Old Timer', 'old@x.com', '2025-01-15T10:00:00+02:00', 'feat: add two');
  commit('b.py', 'print(1)\n', 'New <Kid>', 'kid@x.com', '2025-03-03T23:10:00+02:00', 'fix: <script>alert(1)</script>');
  commit('c.md', '# hi\n', 'New <Kid>', 'kid@x.com', '2025-03-04T09:00:00+02:00', 'docs: readme');
});

after(() => rmSync(dir, { recursive: true, force: true }));

test('end to end: produces a self-contained, escaped HTML file', async () => {
  const out = join(dir, 'out.html');
  const json = join(dir, 'stats.json');
  const code = await main([repoDir, '-y', '2025', '-o', out, '--json', json, '-q', '-l', 'en']);
  assert.equal(code, 0);
  const html = readFileSync(out, 'utf8');
  assert.match(html, /<title>my-project/);
  assert.ok(!html.includes('<script>alert(1)</script>'), 'commit messages must be escaped');
  assert.ok(!html.includes('New <Kid>'), 'names must be escaped');
  assert.ok(!/src="https?:|<link[^>]+href="https?:|url\(["']?https?:/.test(html), 'no external resources');
  assert.match(html, /<a href="https:\/\/github\.com\/Nintoryan\/git-wrapped"/, 'links back to the project');
  assert.ok(!html.includes('kid@x.com'), 'no emails');
  const data = JSON.parse(readFileSync(json, 'utf8'));
  assert.equal(data.totals.commits, 3);
  assert.equal(data.totals.newcomers, 1);
});

test('re-render from JSON with another theme and language', async () => {
  const json = join(dir, 'stats.json');
  const out = join(dir, 'ru.html');
  const code = await main(['--from-json', json, '-o', out, '-t', 'midnight', '-l', 'ru', '-q']);
  assert.equal(code, 0);
  assert.match(readFileSync(out, 'utf8'), /коммит/);
});

test('custom theme extends a preset and embeds assets', () => {
  const themeFile = join(dir, 'brand.json');
  writeFileSync(join(dir, 'logo.svg'), '<svg xmlns="http://www.w3.org/2000/svg"/>');
  writeFileSync(themeFile, JSON.stringify({ extends: 'midnight', colors: { accent: '#ff0066' }, logo: 'logo.svg' }));
  const t = loadTheme(themeFile);
  assert.equal(t.colors.accent, '#ff0066');
  assert.equal(t.colors.bg, '#0b0d17');
  assert.match(t.logo, /^data:image\/svg\+xml;base64,/);
});

test('rejects CSS injection in themes', () => {
  const themeFile = join(dir, 'evil.json');
  writeFileSync(themeFile, JSON.stringify({ colors: { accent: 'red;}</style><script>x</script>' } }));
  assert.throws(() => loadTheme(themeFile), /Invalid CSS/);
});

test('friendly errors', async () => {
  assert.equal(await main([join(dir, 'nope'), '-q']), 1);
  assert.equal(await main([repoDir, '-y', '1999', '-q', '-o', join(dir, 'x.html')]), 1);
  assert.equal(existsSync(join(dir, 'x.html')), false);
  assert.equal(await main(['--theme', 'does-not-exist', '-q']), 2);
});
