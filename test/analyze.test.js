import { test } from 'node:test';
import assert from 'node:assert/strict';
import { analyze } from '../src/analyze.js';
import { wordsOf, globToMatcher, resolveRenamedPath, isBot, languageOf, commitType } from '../src/text.js';

let n = 0;
const c = (name, email, date, subject, files = [], parents = 1) => ({
  hash: `h${n++}`, parents, name, email, date, subject,
  files: files.map(([path, added, deleted]) => ({ path, added, deleted, binary: false })),
});
const repo = (commits, extra = {}) => ({ name: 'demo', commits, priorIdentities: [], branches: [], tags: [], ...extra });

test('merges identities that share an email or a name', () => {
  const d = analyze([repo([
    c('Ann Lee', 'ann@work.com', '2025-01-02T10:00:00+00:00', 'a'),
    c('ann lee', 'ann@home.com', '2025-01-03T10:00:00+00:00', 'b'),
    c('annl', 'ann@work.com', '2025-01-04T10:00:00+00:00', 'c'),
    c('Bob', 'bob@x.com', '2025-01-04T11:00:00+00:00', 'd'),
  ])], { year: 2025 });
  assert.equal(d.totals.authors, 2);
  assert.deepEqual(d.authors.map((a) => [a.name, a.commits]), [['Ann Lee', 3], ['Bob', 1]]);
});

test('noreply-style emails do not merge strangers', () => {
  const d = analyze([repo([
    c('A', 'none@none', '2025-01-02T10:00:00+00:00', 'a'),
    c('B', 'none@none', '2025-01-02T11:00:00+00:00', 'b'),
  ])], { year: 2025 });
  assert.equal(d.totals.authors, 2);
});

test('skips bots unless asked, counts merges separately', () => {
  const commits = [
    c('dependabot[bot]', '49699333+dependabot[bot]@users.noreply.github.com', '2025-02-01T10:00:00+00:00', 'bump x'),
    c('Ann', 'ann@x.com', '2025-02-01T10:00:00+00:00', 'Merge branch dev', [], 2),
    c('Ann', 'ann@x.com', '2025-02-01T12:00:00+00:00', 'real work'),
  ];
  const d = analyze([repo(commits)], { year: 2025 });
  assert.equal(d.totals.commits, 1);
  assert.equal(d.totals.merges, 1);
  assert.equal(d.totals.authors, 1);
  const withBots = analyze([repo(commits)], { year: 2025, includeBots: true });
  assert.equal(withBots.totals.commits, 2);
});

test('uses the author local time for hours and weekdays', () => {
  // 23:30 in Moscow on Sunday 2025-03-02 is 20:30 UTC — must count as Sunday 23h.
  const d = analyze([repo([c('A', 'a@x', '2025-03-02T23:30:00+03:00', 'late')])], { year: 2025 });
  assert.equal(d.hour[23], 1);
  assert.equal(d.weekday[6], 1);
  assert.equal(d.heatmap[6][23], 1);
  assert.equal(d.monthly[2], 1);
});

test('longest streak and busiest day', () => {
  const d = analyze([repo([
    c('A', 'a@x', '2025-05-01T10:00:00+00:00', 'x'),
    c('A', 'a@x', '2025-05-02T10:00:00+00:00', 'x'),
    c('A', 'a@x', '2025-05-02T11:00:00+00:00', 'x'),
    c('A', 'a@x', '2025-05-03T10:00:00+00:00', 'x'),
    c('A', 'a@x', '2025-05-10T10:00:00+00:00', 'x'),
  ])], { year: 2025 });
  assert.deepEqual(d.streak, { days: 3, start: '2025-05-01', end: '2025-05-03' });
  assert.deepEqual(d.peak.day, { date: '2025-05-02', commits: 2 });
});

test('excludes lockfiles from line counts and file ranking', () => {
  const d = analyze([repo([
    c('A', 'a@x', '2025-01-01T10:00:00+00:00', 'deps', [['package-lock.json', 5000, 4000], ['src/app.js', 10, 2]]),
  ])], { year: 2025, excludes: ['package-lock.json'] });
  assert.equal(d.totals.added, 10);
  assert.equal(d.totals.deleted, 2);
  assert.deepEqual(d.files.map((f) => f.path), ['src/app.js']);
  assert.equal(d.languages[0].name, 'JavaScript');
});

test('newcomers are people without commits before the year', () => {
  const d = analyze([repo([
    c('Old Timer', 'old@x', '2025-01-01T10:00:00+00:00', 'x'),
    c('New Kid', 'new@x', '2025-01-01T11:00:00+00:00', 'x'),
  ], { priorIdentities: [{ name: 'Old Timer', email: 'old@x' }] })], { year: 2025 });
  assert.equal(d.totals.newcomers, 1);
  assert.deepEqual(d.newcomers, ['New Kid']);
});

test('anonymize hides every name', () => {
  const d = analyze([repo([
    c('Secret Person', 's@x', '2025-01-01T10:00:00+00:00', 'first'),
    c('Other', 'o@x', '2025-01-02T10:00:00+00:00', 'last'),
  ])], { year: 2025, anonymize: true });
  const json = JSON.stringify(d);
  assert.ok(!json.includes('Secret Person'));
  assert.ok(!json.includes('"Other"'));
  assert.ok(!json.includes('s@x'));
});

test('never includes emails in the output', () => {
  const d = analyze([repo([c('A', 'private@example.com', '2025-01-01T10:00:00+00:00', 'x')])], { year: 2025 });
  assert.ok(!JSON.stringify(d).includes('private@example.com'));
});

test('dedupes the same commit across repositories', () => {
  const shared = c('A', 'a@x', '2025-01-01T10:00:00+00:00', 'x');
  const d = analyze([repo([shared]), { ...repo([shared]), name: 'fork' }], { year: 2025 });
  assert.equal(d.totals.commits, 1);
});

test('text helpers', () => {
  assert.deepEqual([...wordsOf('Fix: the login bug in auth (#123) a1b2c3d4e5')].sort(), ['auth', 'bug', 'fix', 'login']);
  assert.deepEqual([...wordsOf('Исправил баг в авторизации')].sort(), ['авторизации', 'баг', 'исправил']);
  assert.equal(commitType('feat(api)!: new thing'), 'feat');
  assert.equal(commitType('just a message'), null);
  assert.equal(resolveRenamedPath('src/{old => new}/a.js'), 'src/new/a.js');
  assert.equal(resolveRenamedPath('{ => lib}/a.js'), 'lib/a.js');
  assert.equal(resolveRenamedPath('a.txt => b.txt'), 'b.txt');
  assert.ok(globToMatcher('*.min.js')('dist/app.min.js'));
  assert.ok(globToMatcher('docs/**')('docs/a/b.md'));
  assert.ok(!globToMatcher('docs/**')('src/docs.md'));
  assert.ok(isBot('renovate[bot]', 'x@y'));
  assert.ok(!isBot('Robot Robertson', 'rr@x.com'));
  assert.equal(languageOf('Assets/Scenes/Main.unity'), 'Unity scenes');
  assert.equal(languageOf('Dockerfile'), 'Dockerfile');
  assert.equal(languageOf('README'), null);
});
