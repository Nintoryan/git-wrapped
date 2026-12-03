// Renders the analysis into one self-contained HTML slideshow.
// No external requests: no CDNs, no web fonts unless a custom theme embeds one.
import { getStrings } from '../i18n.js';
import { STYLES } from './styles.js';
import { CLIENT_JS } from './client.js';

// Linked from the last slide. A plain link: nothing is loaded from it.
export const REPO_URL = 'https://github.com/Nintoryan/git-wrapped';

const ESC = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
export const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ESC[c]);
const call = (v, ...a) => (typeof v === 'function' ? v(...a) : v);
const cap = (s) => (s ? s[0].toLocaleUpperCase() + s.slice(1) : s);

function makeFormat(locale) {
  const nf = new Intl.NumberFormat(locale);
  const cf = new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 });
  const pf = new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 0 });
  const df = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'long', timeZone: 'UTC' });
  const mShort = new Intl.DateTimeFormat(locale, { month: 'short', timeZone: 'UTC' });
  const mLong = new Intl.DateTimeFormat(locale, { month: 'long', timeZone: 'UTC' });
  const wShort = new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' });
  const wLong = new Intl.DateTimeFormat(locale, { weekday: 'long', timeZone: 'UTC' });
  const monday = (i) => new Date(Date.UTC(2024, 0, 1 + i)); // 2024-01-01 is a Monday
  return {
    n: (x) => nf.format(x),
    big: (x) => (x >= 100000 ? cf.format(x) : nf.format(x)),
    // A real but tiny share shows as "<1%" rather than "0%" (and a near-whole one as ">99%").
    pct: (x) => {
      const s = pf.format(x);
      if (x > 0 && s === pf.format(0)) return `<${pf.format(0.01)}`;
      if (x < 1 && s === pf.format(1)) return `>${pf.format(0.99)}`;
      return s;
    },
    date: (iso) => df.format(new Date(`${iso}T12:00:00Z`)),
    month: (m) => mShort.format(new Date(Date.UTC(2024, m, 15))).replace('.', ''),
    monthLong: (m) => mLong.format(new Date(Date.UTC(2024, m, 15))),
    wd: (i) => wShort.format(monday(i)).replace('.', ''),
    wdLong: (i) => wLong.format(monday(i)),
    hour: (h) => `${String(h).padStart(2, '0')}:00`,
  };
}

// A number tile's value, sized by its length so it stays on one line inside the tile.
function tileValue(text) {
  return `<div class="tile-value" style="--chars:${[...text].length}">${esc(text)}</div>`;
}

function slide(cls, inner, label) {
  return `<section class="slide ${cls}" aria-label="${esc(label)}">${inner}</section>`;
}

// ── individual slides ────────────────────────────────────────────────────────

function hero(d, t, f, ctx) {
  const logo = ctx.theme.logo ? `<img class="logo" src="${esc(ctx.theme.logo)}" alt="">` : '';
  return slide('hero', `
    ${logo}
    <div class="hero-inner">
      <span class="pill">${esc(t.heroKicker(d.year))}</span>
      <h1 class="hero-title">${esc(ctx.title)}</h1>
      <p class="hero-line">${esc(t.heroLine)}</p>
      <div class="hero-number" data-count="${d.totals.commits}">${esc(f.n(d.totals.commits))}</div>
      <p class="hero-line">${esc(t.heroTail(d.totals.commits))}</p>
    </div>`, ctx.title);
}

function numbers(d, t, f) {
  const T = d.totals;
  const tiles = [
    [T.commits, call(t.statCommits, T.commits)],
    [T.authors, call(t.statAuthors, T.authors)],
    [T.added, call(t.statAdded, T.added), 'plus'],
    [T.deleted, call(t.statDeleted, T.deleted), 'minus'],
    [T.activeDays, call(t.statDays, T.activeDays)],
    [T.files, call(t.statFiles, T.files)],
  ];
  if (T.merges) tiles.push([T.merges, call(t.statMerges, T.merges)]);
  if (T.newcomers) tiles.push([T.newcomers, call(t.statNewcomers, T.newcomers)]);
  const html = tiles.map(([v, label, kind]) => `
      <div class="tile${kind ? ` ${kind}` : ''}">
        ${tileValue((kind === 'plus' ? '+' : kind === 'minus' ? '−' : '') + f.big(v))}
        <div class="tile-label">${esc(label)}</div>
      </div>`).join('');
  return slide('', `<h2>${esc(t.numbersTitle)}</h2><div class="content"><div class="tiles">${html}</div></div>`, t.numbersTitle);
}

function months(d, t, f) {
  const max = Math.max(1, ...d.monthly);
  const cols = d.monthly.map((v, i) => `
      <div class="col${i === d.peak.month ? ' peak' : ''}">
        <span class="col-value">${esc(f.n(v))}</span>
        <div class="col-track"><div class="col-bar grow-y" style="--v:${(v / max).toFixed(4)}"></div></div>
        <span class="col-label">${esc(f.month(i))}</span>
      </div>`).join('');
  return slide('chart', `
    <h2>${esc(t.monthsTitle)}</h2>
    <div class="content">
      <div class="columns">${cols}</div>
      <p class="fact">${esc(t.monthsPeak(cap(f.monthLong(d.peak.month))))}</p>
    </div>`, t.monthsTitle);
}

function when(d, t, f) {
  const max = Math.max(1, ...d.heatmap.flat());
  const head = `<span></span>${Array.from({ length: 24 }, (_, h) => `<span class="hm-h">${h % 3 === 0 ? h : ''}</span>`).join('')}`;
  const rows = d.heatmap.map((row, wd) => `<span class="hm-wd">${esc(f.wd(wd))}</span>${row.map((v, h) => `<span class="hm-cell${v ? '' : ' zero'}" style="--v:${(v / max).toFixed(3)}" title="${esc(`${f.wdLong(wd)} ${f.hour(h)} — ${v}`)}"></span>`).join('')}`).join('');
  const facts = [t.whenPeak(f.wdLong(d.peak.weekday), f.hour(d.peak.hour))];
  if (d.nightShare >= 0.01) facts.push(t.whenNight(f.pct(d.nightShare)));
  if (d.weekendShare >= 0.01) facts.push(t.whenWeekend(f.pct(d.weekendShare)));
  return slide('', `
    <h2>${esc(t.whenTitle)}</h2>
    <div class="content">
      <div class="heatmap" role="img" aria-label="${esc(t.whenTitle)}">${head}${rows}</div>
      <div class="facts">${facts.map((x) => `<p class="fact">${esc(x)}</p>`).join('')}</div>
    </div>`, t.whenTitle);
}

function momentum(d, t, f) {
  if (!d.streak.days) return '';
  const cards = [`
    <div class="tile big">
      ${tileValue(f.n(d.streak.days))}
      <div class="tile-label">${esc(call(t.streakDays, d.streak.days))}</div>
      <div class="tile-sub">${esc(t.streakRange(f.date(d.streak.start), f.date(d.streak.end)))}</div>
    </div>`];
  if (d.peak.day) cards.push(`
    <div class="tile big">
      <div class="tile-value text">${esc(f.date(d.peak.day.date))}</div>
      <div class="tile-label">${esc(t.busiestDay)}</div>
      <div class="tile-sub">${esc(t.busiestDayCommits(d.peak.day.commits))}</div>
    </div>`);
  if (d.biggestCommit) cards.push(`
    <div class="tile big wide">
      <div class="tile-label">${esc(t.biggestCommit)} · ${esc(t.biggestLines(f.n(d.biggestCommit.lines)))}</div>
      <div class="quote">“${esc(d.biggestCommit.subject)}”</div>
      <div class="tile-sub">${esc(d.biggestCommit.author)} · ${esc(f.date(d.biggestCommit.date))}</div>
    </div>`);
  return slide('', `<h2>${esc(t.streakTitle)}</h2><div class="content"><div class="tiles two">${cards.join('')}</div></div>`, t.streakTitle);
}

function hbars(items, f, valueOf, labelOf, extra = '') {
  const max = Math.max(1, ...items.map(valueOf));
  return `<div class="hbars">${items.map((it, i) => `
      <div class="hbar${i === 0 ? ' first' : ''}">
        <span class="hbar-label">${esc(labelOf(it))}</span>
        <div class="hbar-track"><div class="hbar-fill grow-x" style="--v:${(valueOf(it) / max).toFixed(4)}"></div></div>
        <span class="hbar-value">${esc(f.n(valueOf(it)))}</span>
      </div>`).join('')}${extra}</div>`;
}

function peopleSlide(d, t, f) {
  if (!d.authors.length) return '';
  const more = d.authorsHidden ? `<p class="muted center">${esc(t.peopleMore(d.authorsHidden))}</p>` : '';
  return slide('', `<h2>${esc(t.peopleTitle)}</h2><div class="content">${hbars(d.authors, f, (a) => a.commits, (a) => a.name, more)}</div>`, t.peopleTitle);
}

function newcomersSlide(d, t) {
  if (!d.newcomers.length || !d.totals.newcomers) return '';
  const chips = d.newcomers.map((n) => `<span class="chip">${esc(n)}</span>`).join('');
  return slide('', `
    <h2>${esc(t.newcomersTitle)}</h2>
    <div class="content">
      <p class="lead center">${esc(t.newcomersLead(d.totals.newcomers))}</p>
      <div class="chips">${chips}</div>
    </div>`, t.newcomersTitle);
}

function wordsSlide(d, t, f) {
  if (d.words.length < 3) return '';
  const counts = d.words.map((w) => w.count);
  const lo = Math.log(Math.min(...counts));
  const hi = Math.log(Math.max(...counts));
  const size = (c) => (hi === lo ? 1.2 : 0.85 + (1.15 * (Math.log(c) - lo)) / (hi - lo));
  const chips = d.words.map((w, i) => `<span class="word${i < 3 ? ' hot' : ''}" style="font-size:${size(w.count).toFixed(2)}em">${esc(w.word)}<small>${esc(f.n(w.count))}</small></span>`).join('');
  return slide('', `<h2>${esc(t.wordsTitle)}</h2><div class="content"><div class="words">${chips}</div></div>`, t.wordsTitle);
}

function typesSlide(d, t, f) {
  if (!d.commitTypes || d.commitTypes.length < 2) return '';
  return slide('', `<h2>${esc(t.typesTitle)}</h2><div class="content">${hbars(d.commitTypes, f, (x) => x.count, (x) => x.type)}</div>`, t.typesTitle);
}

function filesSlide(d, t, f) {
  if (!d.files.length) return '';
  const items = d.files.map((x, i) => {
    const slash = x.path.lastIndexOf('/');
    const dir = slash >= 0 ? x.path.slice(0, slash + 1) : '';
    const base = x.path.slice(slash + 1);
    return `<li class="file"><span class="file-rank">${i + 1}</span><span class="file-path"><span class="file-dir">${esc(dir)}</span><span class="file-base">${esc(base)}</span></span><span class="file-count">${esc(t.filesCommits(x.commits))}</span></li>`;
  }).join('');
  return slide('', `<h2>${esc(t.filesTitle)}</h2><div class="content"><ol class="files">${items}</ol></div>`, t.filesTitle);
}

function langsSlide(d, t, f, ctx) {
  if (d.languages.length < 1) return '';
  const total = d.languages.reduce((s, l) => s + l.lines, 0) || 1;
  const pal = ctx.theme.palette;
  const color = (i, l) => (l.name ? pal[i % (pal.length - 1)] : pal[pal.length - 1]);
  const seg = d.languages.map((l, i) => `<span class="seg grow-x" style="flex:${l.lines};background:${esc(color(i, l))}"></span>`).join('');
  const legend = d.languages.map((l, i) => `
      <li><span class="dot" style="background:${esc(color(i, l))}"></span><span class="lg-name">${esc(l.name || t.langsOther)}</span><span class="lg-val">${esc(f.pct(l.lines / total))}</span></li>`).join('');
  return slide('', `<h2>${esc(t.langsTitle)}</h2><div class="content"><div class="stack">${seg}</div><ul class="legend">${legend}</ul></div>`, t.langsTitle);
}

function branchesSlide(d, t, f) {
  const b = d.branches;
  if (!b.total && !b.tags) return '';
  const tiles = [];
  if (b.total) {
    tiles.push([b.total, call(t.branchesTotal, b.total)]);
    tiles.push([b.active, t.branchesActive]);
  }
  if (d.totals.merges) tiles.push([d.totals.merges, call(t.statMerges, d.totals.merges)]);
  if (b.tags) tiles.push([b.tags, call(t.tags, b.tags)]);
  return slide('', `<h2>${esc(t.branchesTitle)}</h2><div class="content"><div class="tiles">${tiles.map(([v, l]) => `<div class="tile accent">${tileValue(f.big(v))}<div class="tile-label">${esc(l)}</div></div>`).join('')}</div></div>`, t.branchesTitle);
}

function reposSlide(d, t, f) {
  if (d.repos.length < 2) return '';
  const rows = [...d.repos].sort((a, b) => b.commits - a.commits);
  return slide('', `<h2>${esc(t.reposTitle)}</h2><div class="content">${hbars(rows, f, (r) => r.commits, (r) => r.name)}</div>`, t.reposTitle);
}

function bookends(d, t, f) {
  if (!d.firstCommit || !d.lastCommit || d.totals.commits < 2) return '';
  const card = (title, c) => `
    <div class="tile big">
      <div class="tile-label">${esc(title)}</div>
      <div class="quote">“${esc(c.subject)}”</div>
      <div class="tile-sub">${esc(c.author)} · ${esc(f.date(c.date))}</div>
    </div>`;
  return slide('', `<h2>${esc(t.bookendsTitle)}</h2><div class="content"><div class="tiles two">${card(t.firstCommit, d.firstCommit)}${card(t.lastCommit, d.lastCommit)}</div></div>`, t.bookendsTitle);
}

function outro(d, t, f, ctx) {
  const text = ctx.outro ?? t.outroText(d.year);
  return slide('hero outro', `
    <div class="hero-inner">
      <div class="confetti" aria-hidden="true">🎉</div>
      <h1 class="hero-title">${esc(t.outroTitle(d.year))}</h1>
      <p class="hero-line">${esc(text)}</p>
      <p class="made"><a href="${REPO_URL}" target="_blank" rel="noopener">${esc(t.generated)}</a></p>
    </div>`, t.outroTitle(d.year));
}

const SLIDES = [hero, numbers, months, when, momentum, peopleSlide, newcomersSlide, wordsSlide, typesSlide, filesSlide, langsSlide, branchesSlide, reposSlide, bookends, outro];

// ── document ─────────────────────────────────────────────────────────────────

function themeCss(theme) {
  const c = theme.colors;
  const faces = theme.fontFaces.map((ff) => `@font-face{font-family:'${ff.name}';src:url("${ff.src}");font-weight:${ff.weight};font-display:swap}`).join('');
  return `${faces}
:root{--bg:${c.bg};--surface:${c.surface};--border:${c.border};--text:${c.text};--muted:${c.muted};--accent:${c.accent};--accent-text:${c.accentText};--hero-bg:${c.heroBg};--hero-text:${c.heroText};--hero-accent:${c.heroAccent};--radius:${theme.radius || '16px'};--font:${theme.fontFamily};--font-heading:${theme.headingFamily};}`;
}

export function defaultTitle(data) {
  const names = data.repos.map((r) => r.name);
  if (names.length <= 3) return names.join(' · ');
  return `${names.slice(0, 2).join(' · ')} +${names.length - 2}`;
}

/**
 * @param {object} data   output of analyze()
 * @param {{theme: object, lang?: string, title?: string, outro?: string}} opts
 */
export function renderHtml(data, opts) {
  const t = getStrings(opts.lang);
  const f = makeFormat(t.locale);
  const ctx = { theme: opts.theme, title: opts.title || defaultTitle(data), outro: opts.outro };
  const slides = SLIDES.map((fn) => fn(data, t, f, ctx)).filter(Boolean);
  const lang = opts.lang === 'ru' ? 'ru' : 'en';
  const meta = { prev: t.prev, next: t.next, slide: t.slide };
  return `<!DOCTYPE html>
<html lang="${lang}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="generator" content="git-wrapped">
<meta name="color-scheme" content="light dark">
<title>${esc(ctx.title)} — ${esc(t.heroKicker(data.year))}</title>
<style>${themeCss(opts.theme)}${STYLES}</style>
<noscript><style>.slide{display:flex!important;position:relative;min-height:100vh;height:auto}.nav{display:none}.grow-x,.grow-y{transform:none!important}</style></noscript>
</head>
<body>
<div class="progress" aria-hidden="true"><div class="progress-bar"></div></div>
<main class="deck">
${slides.join('\n')}
</main>
<nav class="nav" aria-label="Slides">
  <button class="nav-btn prev" type="button" aria-label="${esc(t.prev)}">‹</button>
  <div class="dots"></div>
  <button class="nav-btn next" type="button" aria-label="${esc(t.next)}">›</button>
</nav>
<script type="application/json" id="gw-meta">${JSON.stringify(meta).replace(/</g, '\\u003c')}</script>
<script>${CLIENT_JS}</script>
</body>
</html>
`;
}
