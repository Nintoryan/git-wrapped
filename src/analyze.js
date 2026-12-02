// Pure statistics over collected commits. No I/O — easy to test.
import { wordsOf, commitType, makeExcluder, languageOf, isBot, DEFAULT_EXCLUDES } from './text.js';

export const DATA_VERSION = 1;

/** Union-find over identity keys so "Bob <a@x>" and "bob <b@y>" become one person. */
class Identities {
  constructor() { this.parent = new Map(); }
  find(k) {
    if (!this.parent.has(k)) this.parent.set(k, k);
    let r = k;
    while (this.parent.get(r) !== r) r = this.parent.get(r);
    let c = k;
    while (this.parent.get(c) !== r) { const n = this.parent.get(c); this.parent.set(c, r); c = n; }
    return r;
  }
  union(a, b) { const ra = this.find(a); const rb = this.find(b); if (ra !== rb) this.parent.set(ra, rb); }
}

const emailKey = (e) => `e:${(e || '').trim().toLowerCase()}`;
const nameKey = (n) => `n:${(n || '').trim().toLowerCase().replace(/\s+/g, ' ')}`;
const usefulEmail = (e) => e && !/^(none|noreply|no-reply)@|@localhost$|^$/i.test(e.trim());

/** "2025-03-04T23:15:02+03:00" → parts in the author's own local time. */
function localParts(iso) {
  const y = +iso.slice(0, 4);
  const mo = +iso.slice(5, 7);
  const d = +iso.slice(8, 10);
  const h = +iso.slice(11, 13);
  const dow = new Date(Date.UTC(y, mo - 1, d)).getUTCDay(); // 0=Sun
  return { day: iso.slice(0, 10), month: mo - 1, hour: h, weekday: (dow + 6) % 7 }; // 0=Mon
}

function dayDiff(a, b) {
  return Math.round((Date.parse(`${b}T00:00:00Z`) - Date.parse(`${a}T00:00:00Z`)) / 86400000);
}

function topN(map, n, keyName = 'name', valName = 'count') {
  return [...map].sort((a, b) => b[1] - a[1] || String(a[0]).localeCompare(String(b[0]))).slice(0, n)
    .map(([k, v]) => ({ [keyName]: k, [valName]: v }));
}

/**
 * @param {{name:string, commits:object[], priorIdentities:object[], branches:object[], tags:string[]}[]} repos
 * @param {object} opts
 */
export function analyze(repos, opts = {}) {
  const {
    year,
    includeBots = false,
    excludes = DEFAULT_EXCLUDES,
    anonymize = false,
    topAuthors = 15,
    topWords = 40,
    topFiles = 10,
  } = opts;
  const excluded = makeExcluder(excludes);

  // 1. Flatten, dedupe (forks share hashes), drop bots.
  const seen = new Set();
  const all = [];
  for (const repo of repos) {
    for (const c of repo.commits) {
      if (seen.has(c.hash)) continue;
      seen.add(c.hash);
      if (!includeBots && isBot(c.name, c.email)) continue;
      all.push({ ...c, repo: repo.name });
    }
  }

  // 2. Identity merging.
  const ids = new Identities();
  const link = (name, email) => {
    const nk = nameKey(name);
    ids.find(nk);
    if (usefulEmail(email)) ids.union(emailKey(email), nk);
  };
  for (const c of all) link(c.name, c.email);
  const personOf = (name, email) => ids.find(nameKey(name));

  const priorPeople = new Set();
  for (const r of repos) {
    for (const p of r.priorIdentities || []) {
      // Only look up — never merge new people through old identities.
      const nk = nameKey(p.name);
      const ek = emailKey(p.email);
      if (ids.parent.has(nk)) priorPeople.add(ids.find(nk));
      if (usefulEmail(p.email) && ids.parent.has(ek)) priorPeople.add(ids.find(ek));
    }
  }

  // 3. Walk commits.
  const people = new Map(); // root → stats
  const monthly = Array(12).fill(0);
  const weekday = Array(7).fill(0);
  const hour = Array(24).fill(0);
  const heatmap = Array.from({ length: 7 }, () => Array(24).fill(0));
  const days = new Map();
  const words = new Map();
  const types = new Map();
  const files = new Map();
  const langs = new Map();
  const perRepo = new Map(repos.map((r) => [r.name, { name: r.name, commits: 0, merges: 0, added: 0, deleted: 0, people: new Set() }]));
  let merges = 0;
  let added = 0;
  let deleted = 0;
  let typed = 0;
  let biggest = null;
  const sorted = [...all].sort((a, b) => Date.parse(a.date) - Date.parse(b.date));

  for (const c of sorted) {
    const pid = personOf(c.name, c.email);
    let p = people.get(pid);
    if (!p) {
      p = { names: new Map(), commits: 0, merges: 0, added: 0, deleted: 0, first: c.date };
      people.set(pid, p);
    }
    p.names.set(c.name, (p.names.get(c.name) || 0) + 1);
    const r = perRepo.get(c.repo);
    r.people.add(pid);

    if (c.parents > 1) {
      merges++;
      p.merges++;
      r.merges++;
      continue; // merges don't count as "work" commits
    }

    p.commits++;
    r.commits++;
    const t = localParts(c.date);
    monthly[t.month]++;
    weekday[t.weekday]++;
    hour[t.hour]++;
    heatmap[t.weekday][t.hour]++;
    days.set(t.day, (days.get(t.day) || 0) + 1);

    for (const w of wordsOf(c.subject)) words.set(w, (words.get(w) || 0) + 1);
    const ty = commitType(c.subject);
    if (ty) { typed++; types.set(ty, (types.get(ty) || 0) + 1); }

    let lines = 0;
    for (const f of c.files) {
      if (excluded(f.path)) continue;
      lines += f.added + f.deleted;
      added += f.added;
      deleted += f.deleted;
      p.added += f.added;
      p.deleted += f.deleted;
      r.added += f.added;
      r.deleted += f.deleted;
      const key = repos.length > 1 ? `${c.repo}/${f.path}` : f.path;
      const fe = files.get(key) || { commits: 0, lines: 0 };
      fe.commits++;
      fe.lines += f.added + f.deleted;
      files.set(key, fe);
      const lang = languageOf(f.path);
      if (lang && !f.binary) langs.set(lang, (langs.get(lang) || 0) + f.added + f.deleted);
    }
    if (!biggest || lines > biggest.lines) biggest = { lines, subject: c.subject, pid, date: c.date.slice(0, 10) };
  }

  // 4. People → display names (most-used spelling), optional anonymization.
  const ranked = [...people].filter(([, p]) => p.commits > 0)
    .sort((a, b) => b[1].commits - a[1].commits || b[1].added - a[1].added);
  const display = new Map();
  ranked.forEach(([pid, p], i) => {
    const best = [...p.names].sort((a, b) => b[1] - a[1])[0][0];
    display.set(pid, anonymize ? `Contributor ${i + 1}` : best);
  });
  for (const [pid] of people) if (!display.has(pid)) display.set(pid, anonymize ? 'Contributor' : [...people.get(pid).names.keys()][0]);

  const commitsTotal = monthly.reduce((a, b) => a + b, 0);
  const authors = ranked.map(([pid, p]) => ({ name: display.get(pid), commits: p.commits, added: p.added, deleted: p.deleted }));
  const newcomers = ranked.filter(([pid]) => !priorPeople.has(pid)).map(([pid]) => display.get(pid));
  // If there was no history before this year at all, "newcomers" is meaningless.
  const hadHistory = repos.some((r) => (r.priorIdentities || []).length > 0);

  // 5. Time facts.
  const dayList = [...days.keys()].sort();
  let streak = { days: 0, start: null, end: null };
  for (let i = 0, runStart = 0; i < dayList.length; i++) {
    if (i > 0 && dayDiff(dayList[i - 1], dayList[i]) !== 1) runStart = i;
    const len = i - runStart + 1;
    if (len > streak.days) streak = { days: len, start: dayList[runStart], end: dayList[i] };
  }
  const busiest = [...days].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))[0];
  const argmax = (arr) => arr.reduce((bi, v, i) => (v > arr[bi] ? i : bi), 0);
  const share = (n) => (commitsTotal ? n / commitsTotal : 0);
  const workCommits = sorted.filter((c) => c.parents <= 1);
  const first = workCommits[0];
  const last = workCommits[workCommits.length - 1];
  const pick = (c) => c && { date: c.date.slice(0, 10), subject: c.subject, author: display.get(personOf(c.name, c.email)), repo: c.repo };

  // 6. Languages: top 6 + other.
  const langSorted = [...langs].filter(([, v]) => v > 0).sort((a, b) => b[1] - a[1]);
  const languages = langSorted.slice(0, 6).map(([name, lines]) => ({ name, lines }));
  const otherLines = langSorted.slice(6).reduce((s, [, v]) => s + v, 0);
  if (otherLines > 0) languages.push({ name: null, lines: otherLines });

  // 7. Branches & tags.
  let branchesTotal = 0;
  let branchesActive = 0;
  let tagsTotal = 0;
  for (const r of repos) {
    branchesTotal += r.branches.length;
    branchesActive += r.branches.filter((b) => (b.lastCommit || '').slice(0, 4) === String(year)).length;
    tagsTotal += r.tags.length;
  }

  return {
    version: DATA_VERSION,
    generatedAt: new Date().toISOString(),
    year,
    repos: [...perRepo.values()].map((r) => ({ name: r.name, commits: r.commits, merges: r.merges, added: r.added, deleted: r.deleted, people: r.people.size })),
    totals: {
      commits: commitsTotal,
      merges,
      authors: authors.length,
      newcomers: hadHistory ? newcomers.length : null,
      added,
      deleted,
      files: files.size,
      activeDays: days.size,
    },
    authors: authors.slice(0, topAuthors),
    authorsHidden: Math.max(0, authors.length - topAuthors),
    newcomers: hadHistory ? newcomers.slice(0, 30) : [],
    monthly,
    weekday,
    hour,
    heatmap,
    peak: {
      month: argmax(monthly),
      weekday: argmax(weekday),
      hour: argmax(hour),
      day: busiest ? { date: busiest[0], commits: busiest[1] } : null,
    },
    streak,
    nightShare: share(hour.slice(0, 5).reduce((a, b) => a + b, 0)),
    weekendShare: share(weekday[5] + weekday[6]),
    words: topN(words, topWords, 'word'),
    commitTypes: commitsTotal && typed / commitsTotal >= 0.2 ? topN(types, 8, 'type') : null,
    files: topN(new Map([...files].map(([k, v]) => [k, v.commits])), topFiles, 'path', 'commits'),
    languages,
    branches: { total: branchesTotal, active: branchesActive, tags: tagsTotal },
    firstCommit: pick(first),
    lastCommit: pick(last),
    biggestCommit: biggest && biggest.lines > 0
      ? { lines: biggest.lines, subject: biggest.subject, author: display.get(biggest.pid), date: biggest.date }
      : null,
  };
}
