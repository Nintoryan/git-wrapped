// Renders the analysis into one self-contained HTML slideshow. Mirrors src/render/html.js
// byte for byte (the parity test compares the two). No external requests.
package wrapped

import (
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	gitwrapped "github.com/Nintoryan/git-wrapped"
)

// RepoURL is linked from the last slide. A plain link: nothing is loaded from it.
const RepoURL = "https://github.com/Nintoryan/git-wrapped"

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

func esc(s string) string { return escaper.Replace(s) }

// toFixed matches Number.prototype.toFixed for non-negative values: exact binary value, ties up.
func toFixed(x float64, digits int) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	neg := x < 0
	r := new(big.Rat).SetFloat64(math.Abs(x))
	ip, fp := roundHalfUp(r, digits)
	s := ip
	if digits > 0 {
		s += "." + fp
	}
	if neg && strings.Trim(s, "0.") != "" {
		s = "-" + s
	}
	return s
}

// numStr matches String(n) for the numbers that reach the page.
func numStr(x float64) string {
	if x == math.Trunc(x) && math.Abs(x) < 1e21 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}

func capFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func maxInt(min int, xs ...int) int {
	m := min
	for _, x := range xs {
		if x > m {
			m = x
		}
	}
	return m
}

type renderCtx struct {
	theme *Theme
	title string
	outro *string
}

func slide(cls, inner, label string) string {
	return `<section class="slide ` + cls + `" aria-label="` + esc(label) + `">` + inner + `</section>`
}

// ── individual slides ────────────────────────────────────────────────────────

func heroSlide(d *Data, t *Strings, ctx *renderCtx) string {
	f := t.fmt
	logo := ""
	if ctx.theme.Logo != "" {
		logo = `<img class="logo" src="` + esc(ctx.theme.Logo) + `" alt="">`
	}
	return slide("hero", `
    `+logo+`
    <div class="hero-inner">
      <span class="pill">`+esc(t.heroKicker(d.Year))+`</span>
      <h1 class="hero-title">`+esc(ctx.title)+`</h1>
      <p class="hero-line">`+esc(t.heroLine)+`</p>
      <div class="hero-number" data-count="`+itoa(d.Totals.Commits)+`">`+esc(f.n(d.Totals.Commits))+`</div>
      <p class="hero-line">`+esc(t.heroTail(d.Totals.Commits))+`</p>
    </div>`, ctx.title)
}

func numbersSlide(d *Data, t *Strings, _ *renderCtx) string {
	f := t.fmt
	T := d.Totals
	type tile struct {
		v     int
		label string
		kind  string
	}
	tiles := []tile{
		{T.Commits, t.statCommits(T.Commits), ""},
		{T.Authors, t.statAuthors(T.Authors), ""},
		{T.Added, t.statAdded(T.Added), "plus"},
		{T.Deleted, t.statDeleted(T.Deleted), "minus"},
		{T.ActiveDays, t.statDays(T.ActiveDays), ""},
		{T.Files, t.statFiles(T.Files), ""},
	}
	if T.Merges != 0 {
		tiles = append(tiles, tile{T.Merges, t.statMerges(T.Merges), ""})
	}
	if T.Newcomers != nil && *T.Newcomers != 0 {
		tiles = append(tiles, tile{*T.Newcomers, t.statNewcomers(*T.Newcomers), ""})
	}
	var b strings.Builder
	for _, x := range tiles {
		cls, sign := "", ""
		if x.kind != "" {
			cls = " " + x.kind
		}
		switch x.kind {
		case "plus":
			sign = "+"
		case "minus":
			sign = "−"
		}
		b.WriteString(`
      <div class="tile` + cls + `">
        ` + tileValue(sign+f.big(x.v)) + `
        <div class="tile-label">` + esc(x.label) + `</div>
      </div>`)
	}
	return slide("", `<h2>`+esc(t.numbersTitle)+`</h2><div class="content"><div class="tiles">`+b.String()+`</div></div>`, t.numbersTitle)
}

func monthsSlide(d *Data, t *Strings, _ *renderCtx) string {
	f := t.fmt
	max := maxInt(1, d.Monthly...)
	var cols strings.Builder
	for i, v := range d.Monthly {
		peak := ""
		if i == d.Peak.Month {
			peak = " peak"
		}
		cols.WriteString(`
      <div class="col` + peak + `">
        <span class="col-value">` + esc(f.n(v)) + `</span>
        <div class="col-track"><div class="col-bar grow-y" style="--v:` + toFixed(float64(v)/float64(max), 4) + `"></div></div>
        <span class="col-label">` + esc(f.month(i)) + `</span>
      </div>`)
	}
	return slide("chart", `
    <h2>`+esc(t.monthsTitle)+`</h2>
    <div class="content">
      <div class="columns">`+cols.String()+`</div>
      <p class="fact">`+esc(t.monthsPeak(capFirst(f.monthLong(d.Peak.Month))))+`</p>
    </div>`, t.monthsTitle)
}

func whenSlide(d *Data, t *Strings, _ *renderCtx) string {
	f := t.fmt
	max := 1
	for _, row := range d.Heatmap {
		max = maxInt(max, row...)
	}
	var head strings.Builder
	head.WriteString(`<span></span>`)
	for h := 0; h < 24; h++ {
		label := ""
		if h%3 == 0 {
			label = itoa(h)
		}
		head.WriteString(`<span class="hm-h">` + label + `</span>`)
	}
	var rows strings.Builder
	for wd, row := range d.Heatmap {
		rows.WriteString(`<span class="hm-wd">` + esc(f.wd(wd)) + `</span>`)
		for h, v := range row {
			zero := ""
			if v == 0 {
				zero = " zero"
			}
			rows.WriteString(`<span class="hm-cell` + zero + `" style="--v:` + toFixed(float64(v)/float64(max), 3) + `" title="` + esc(f.wdLong(wd)+" "+f.hour(h)+" — "+itoa(v)) + `"></span>`)
		}
	}
	facts := []string{t.whenPeak(f.wdLong(d.Peak.Weekday), f.hour(d.Peak.Hour))}
	if d.NightShare >= 0.01 {
		facts = append(facts, t.whenNight(f.pct(d.NightShare)))
	}
	if d.WeekendShare >= 0.01 {
		facts = append(facts, t.whenWeekend(f.pct(d.WeekendShare)))
	}
	var fb strings.Builder
	for _, x := range facts {
		fb.WriteString(`<p class="fact">` + esc(x) + `</p>`)
	}
	return slide("", `
    <h2>`+esc(t.whenTitle)+`</h2>
    <div class="content">
      <div class="heatmap" role="img" aria-label="`+esc(t.whenTitle)+`">`+head.String()+rows.String()+`</div>
      <div class="facts">`+fb.String()+`</div>
    </div>`, t.whenTitle)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func momentumSlide(d *Data, t *Strings, _ *renderCtx) string {
	f := t.fmt
	if d.Streak.Days == 0 {
		return ""
	}
	cards := `
    <div class="tile big">
      ` + tileValue(f.n(d.Streak.Days)) + `
      <div class="tile-label">` + esc(t.streakDays(d.Streak.Days)) + `</div>
      <div class="tile-sub">` + esc(t.streakRange(f.date(deref(d.Streak.Start)), f.date(deref(d.Streak.End)))) + `</div>
    </div>`
	if d.Peak.Day != nil {
		cards += `
    <div class="tile big">
      <div class="tile-value text">` + esc(f.date(d.Peak.Day.Date)) + `</div>
      <div class="tile-label">` + esc(t.busiestDay) + `</div>
      <div class="tile-sub">` + esc(t.busiestCommits(d.Peak.Day.Commits)) + `</div>
    </div>`
	}
	if b := d.BiggestCommit; b != nil {
		cards += `
    <div class="tile big wide">
      <div class="tile-label">` + esc(t.biggestCommit) + ` · ` + esc(t.biggestLines(f.n(b.Lines))) + `</div>
      <div class="quote">“` + esc(b.Subject) + `”</div>
      <div class="tile-sub">` + esc(b.Author) + ` · ` + esc(f.date(b.Date)) + `</div>
    </div>`
	}
	return slide("", `<h2>`+esc(t.streakTitle)+`</h2><div class="content"><div class="tiles two">`+cards+`</div></div>`, t.streakTitle)
}

type barItem struct {
	label string
	value int
}

func hbars(items []barItem, f *formatter, extra string) string {
	max := 1
	for _, it := range items {
		max = maxInt(max, it.value)
	}
	var b strings.Builder
	b.WriteString(`<div class="hbars">`)
	for i, it := range items {
		first := ""
		if i == 0 {
			first = " first"
		}
		b.WriteString(`
      <div class="hbar` + first + `">
        <span class="hbar-label">` + esc(it.label) + `</span>
        <div class="hbar-track"><div class="hbar-fill grow-x" style="--v:` + toFixed(float64(it.value)/float64(max), 4) + `"></div></div>
        <span class="hbar-value">` + esc(f.n(it.value)) + `</span>
      </div>`)
	}
	b.WriteString(extra + `</div>`)
	return b.String()
}

func peopleSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.Authors) == 0 {
		return ""
	}
	more := ""
	if d.AuthorsHidden != 0 {
		more = `<p class="muted center">` + esc(t.peopleMore(d.AuthorsHidden)) + `</p>`
	}
	items := make([]barItem, len(d.Authors))
	for i, a := range d.Authors {
		items[i] = barItem{a.Name, a.Commits}
	}
	return slide("", `<h2>`+esc(t.peopleTitle)+`</h2><div class="content">`+hbars(items, t.fmt, more)+`</div>`, t.peopleTitle)
}

func newcomersSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.Newcomers) == 0 || d.Totals.Newcomers == nil || *d.Totals.Newcomers == 0 {
		return ""
	}
	var chips strings.Builder
	for _, n := range d.Newcomers {
		chips.WriteString(`<span class="chip">` + esc(n) + `</span>`)
	}
	return slide("", `
    <h2>`+esc(t.newcomersTitle)+`</h2>
    <div class="content">
      <p class="lead center">`+esc(t.newcomersLead(*d.Totals.Newcomers))+`</p>
      <div class="chips">`+chips.String()+`</div>
    </div>`, t.newcomersTitle)
}

func wordsSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.Words) < 3 {
		return ""
	}
	minC, maxC := d.Words[0].Count, d.Words[0].Count
	for _, w := range d.Words {
		if w.Count < minC {
			minC = w.Count
		}
		if w.Count > maxC {
			maxC = w.Count
		}
	}
	lo, hi := math.Log(float64(minC)), math.Log(float64(maxC))
	size := func(c int) float64 {
		if hi == lo {
			return 1.2
		}
		return 0.85 + (1.15*(math.Log(float64(c))-lo))/(hi-lo)
	}
	var chips strings.Builder
	for i, w := range d.Words {
		hot := ""
		if i < 3 {
			hot = " hot"
		}
		chips.WriteString(`<span class="word` + hot + `" style="font-size:` + toFixed(size(w.Count), 2) + `em">` + esc(w.Word) + `<small>` + esc(t.fmt.n(w.Count)) + `</small></span>`)
	}
	return slide("", `<h2>`+esc(t.wordsTitle)+`</h2><div class="content"><div class="words">`+chips.String()+`</div></div>`, t.wordsTitle)
}

func typesSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.CommitTypes) < 2 {
		return ""
	}
	items := make([]barItem, len(d.CommitTypes))
	for i, x := range d.CommitTypes {
		items[i] = barItem{x.Type, x.Count}
	}
	return slide("", `<h2>`+esc(t.typesTitle)+`</h2><div class="content">`+hbars(items, t.fmt, "")+`</div>`, t.typesTitle)
}

func filesSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.Files) == 0 {
		return ""
	}
	var items strings.Builder
	for i, x := range d.Files {
		slash := strings.LastIndexByte(x.Path, '/')
		dir := ""
		if slash >= 0 {
			dir = x.Path[:slash+1]
		}
		base := x.Path[slash+1:]
		items.WriteString(`<li class="file"><span class="file-rank">` + itoa(i+1) + `</span><span class="file-path"><span class="file-dir">` + esc(dir) + `</span><span class="file-base">` + esc(base) + `</span></span><span class="file-count">` + esc(t.filesCommits(x.Commits)) + `</span></li>`)
	}
	return slide("", `<h2>`+esc(t.filesTitle)+`</h2><div class="content"><ol class="files">`+items.String()+`</ol></div>`, t.filesTitle)
}

func langsSlide(d *Data, t *Strings, ctx *renderCtx) string {
	if len(d.Languages) < 1 {
		return ""
	}
	total := 0
	for _, l := range d.Languages {
		total += l.Lines
	}
	if total == 0 {
		total = 1
	}
	pal := ctx.theme.Palette
	color := func(i int, l Language) string {
		if len(pal) == 0 {
			return "undefined"
		}
		if l.Name != nil && *l.Name != "" {
			if len(pal) == 1 {
				return "undefined" // i % 0 is NaN in JS
			}
			return pal[i%(len(pal)-1)]
		}
		return pal[len(pal)-1]
	}
	var seg, legend strings.Builder
	for i, l := range d.Languages {
		seg.WriteString(`<span class="seg grow-x" style="flex:` + itoa(l.Lines) + `;background:` + esc(color(i, l)) + `"></span>`)
	}
	for i, l := range d.Languages {
		name := t.langsOther
		if l.Name != nil && *l.Name != "" {
			name = *l.Name
		}
		legend.WriteString(`
      <li><span class="dot" style="background:` + esc(color(i, l)) + `"></span><span class="lg-name">` + esc(name) + `</span><span class="lg-val">` + esc(t.fmt.pct(float64(l.Lines)/float64(total))) + `</span></li>`)
	}
	return slide("", `<h2>`+esc(t.langsTitle)+`</h2><div class="content"><div class="stack">`+seg.String()+`</div><ul class="legend">`+legend.String()+`</ul></div>`, t.langsTitle)
}

func branchesSlide(d *Data, t *Strings, _ *renderCtx) string {
	b := d.Branches
	if b.Total == 0 && b.Tags == 0 {
		return ""
	}
	type tile struct {
		v int
		l string
	}
	var tiles []tile
	if b.Total != 0 {
		tiles = append(tiles, tile{b.Total, t.branchesTotal(b.Total)}, tile{b.Active, t.branchesActive})
	}
	if d.Totals.Merges != 0 {
		tiles = append(tiles, tile{d.Totals.Merges, t.statMerges(d.Totals.Merges)})
	}
	if b.Tags != 0 {
		tiles = append(tiles, tile{b.Tags, t.tags(b.Tags)})
	}
	var s strings.Builder
	for _, x := range tiles {
		s.WriteString(`<div class="tile accent">` + tileValue(t.fmt.big(x.v)) + `<div class="tile-label">` + esc(x.l) + `</div></div>`)
	}
	return slide("", `<h2>`+esc(t.branchesTitle)+`</h2><div class="content"><div class="tiles">`+s.String()+`</div></div>`, t.branchesTitle)
}

func reposSlide(d *Data, t *Strings, _ *renderCtx) string {
	if len(d.Repos) < 2 {
		return ""
	}
	rows := append([]RepoStat(nil), d.Repos...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Commits > rows[j].Commits })
	items := make([]barItem, len(rows))
	for i, r := range rows {
		items[i] = barItem{r.Name, r.Commits}
	}
	return slide("", `<h2>`+esc(t.reposTitle)+`</h2><div class="content">`+hbars(items, t.fmt, "")+`</div>`, t.reposTitle)
}

func bookendsSlide(d *Data, t *Strings, _ *renderCtx) string {
	if d.FirstCommit == nil || d.LastCommit == nil || d.Totals.Commits < 2 {
		return ""
	}
	card := func(title string, c *Bookend) string {
		return `
    <div class="tile big">
      <div class="tile-label">` + esc(title) + `</div>
      <div class="quote">“` + esc(c.Subject) + `”</div>
      <div class="tile-sub">` + esc(c.Author) + ` · ` + esc(t.fmt.date(c.Date)) + `</div>
    </div>`
	}
	return slide("", `<h2>`+esc(t.bookendsTitle)+`</h2><div class="content"><div class="tiles two">`+card(t.firstCommit, d.FirstCommit)+card(t.lastCommit, d.LastCommit)+`</div></div>`, t.bookendsTitle)
}

func outroSlide(d *Data, t *Strings, ctx *renderCtx) string {
	text := t.outroText(d.Year)
	if ctx.outro != nil {
		text = *ctx.outro
	}
	return slide("hero outro", `
    <div class="hero-inner">
      <div class="confetti" aria-hidden="true">🎉</div>
      <h1 class="hero-title">`+esc(t.outroTitle(d.Year))+`</h1>
      <p class="hero-line">`+esc(text)+`</p>
      <p class="made"><a href="`+RepoURL+`" target="_blank" rel="noopener">`+esc(t.generated)+`</a></p>
    </div>`, t.outroTitle(d.Year))
}

var slides = []func(*Data, *Strings, *renderCtx) string{
	heroSlide, numbersSlide, monthsSlide, whenSlide, momentumSlide, peopleSlide, newcomersSlide,
	wordsSlide, typesSlide, filesSlide, langsSlide, branchesSlide, reposSlide, bookendsSlide, outroSlide,
}

// ── document ─────────────────────────────────────────────────────────────────

func themeCSS(th *Theme) string {
	var faces strings.Builder
	for _, ff := range th.FontFaces {
		faces.WriteString(`@font-face{font-family:'` + ff.Name + `';src:url("` + ff.Src + `");font-weight:` + ff.Weight + `;font-display:swap}`)
	}
	c := func(k string) string {
		if v, ok := th.Colors[k]; ok {
			return v
		}
		return "undefined"
	}
	radius := th.Radius
	if radius == "" {
		radius = "16px"
	}
	return faces.String() + "\n:root{--bg:" + c("bg") + ";--surface:" + c("surface") + ";--border:" + c("border") +
		";--text:" + c("text") + ";--muted:" + c("muted") + ";--accent:" + c("accent") + ";--accent-text:" + c("accentText") +
		";--hero-bg:" + c("heroBg") + ";--hero-text:" + c("heroText") + ";--hero-accent:" + c("heroAccent") +
		";--radius:" + radius + ";--font:" + th.FontFamily + ";--font-heading:" + th.HeadingFamily + ";}"
}

func DefaultTitle(d *Data) string {
	names := make([]string, len(d.Repos))
	for i, r := range d.Repos {
		names[i] = r.Name
	}
	if len(names) <= 3 {
		return strings.Join(names, " · ")
	}
	return strings.Join(names[:2], " · ") + " +" + itoa(len(names)-2)
}

type RenderOptions struct {
	Theme *Theme
	Lang  string
	Title string
	Outro *string
}

func RenderHTML(d *Data, o RenderOptions) string {
	t := GetStrings(o.Lang)
	title := o.Title
	if title == "" {
		title = DefaultTitle(d)
	}
	ctx := &renderCtx{theme: o.Theme, title: title, outro: o.Outro}
	var parts []string
	for _, fn := range slides {
		if s := fn(d, t, ctx); s != "" {
			parts = append(parts, s)
		}
	}
	lang := "en"
	if o.Lang == "ru" {
		lang = "ru"
	}
	var meta bytes.Buffer
	enc := json.NewEncoder(&meta)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(struct {
		Prev  string `json:"prev"`
		Next  string `json:"next"`
		Slide string `json:"slide"`
	}{t.prev, t.next, t.slide})
	metaJSON := strings.ReplaceAll(strings.TrimSuffix(meta.String(), "\n"), "<", `<`)

	return `<!DOCTYPE html>
<html lang="` + lang + `">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="generator" content="git-wrapped">
<meta name="color-scheme" content="light dark">
<title>` + esc(ctx.title) + ` — ` + esc(t.heroKicker(d.Year)) + `</title>
<style>` + themeCSS(o.Theme) + gitwrapped.Styles + `</style>
<noscript><style>.slide{display:flex!important;position:relative;min-height:100vh;height:auto}.nav{display:none}.grow-x,.grow-y{transform:none!important}</style></noscript>
</head>
<body>
<div class="progress" aria-hidden="true"><div class="progress-bar"></div></div>
<main class="deck">
` + strings.Join(parts, "\n") + `
</main>
<nav class="nav" aria-label="Slides">
  <button class="nav-btn prev" type="button" aria-label="` + esc(t.prev) + `">‹</button>
  <div class="dots"></div>
  <button class="nav-btn next" type="button" aria-label="` + esc(t.next) + `">›</button>
</nav>
<script type="application/json" id="gw-meta">` + metaJSON + `</script>
<script>` + gitwrapped.ClientJS + `</script>
</body>
</html>
`
}

// tileValue is a number tile's value, sized by its length so it stays on one line.
func tileValue(text string) string {
	return `<div class="tile-value" style="--chars:` + strconv.Itoa(utf8.RuneCountInString(text)) + `">` + esc(text) + `</div>`
}
