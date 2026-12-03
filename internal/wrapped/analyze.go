// Pure statistics over collected commits. No I/O. Mirrors src/analyze.js; keep the two in sync,
// including field order, because the JSON written by --json must match the Node build.
package wrapped

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

const DataVersion = 1

// ── output shape (same keys and order as the Node build) ────────────────────

type RepoStat struct {
	Name    string `json:"name"`
	Commits int    `json:"commits"`
	Merges  int    `json:"merges"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	People  int    `json:"people"`
}

type Totals struct {
	Commits    int  `json:"commits"`
	Merges     int  `json:"merges"`
	Authors    int  `json:"authors"`
	Newcomers  *int `json:"newcomers"`
	Added      int  `json:"added"`
	Deleted    int  `json:"deleted"`
	Files      int  `json:"files"`
	ActiveDays int  `json:"activeDays"`
}

type Author struct {
	Name    string `json:"name"`
	Commits int    `json:"commits"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
}

type PeakDay struct {
	Date    string `json:"date"`
	Commits int    `json:"commits"`
}

type Peak struct {
	Month   int      `json:"month"`
	Weekday int      `json:"weekday"`
	Hour    int      `json:"hour"`
	Day     *PeakDay `json:"day"`
}

type Streak struct {
	Days  int     `json:"days"`
	Start *string `json:"start"`
	End   *string `json:"end"`
}

type WordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type TypeCount struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type FileCount struct {
	Path    string `json:"path"`
	Commits int    `json:"commits"`
}

type Language struct {
	Name  *string `json:"name"` // null = "Other"
	Lines int     `json:"lines"`
}

type BranchStats struct {
	Total  int `json:"total"`
	Active int `json:"active"`
	Tags   int `json:"tags"`
}

type Bookend struct {
	Date    string `json:"date"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
	Repo    string `json:"repo"`
}

type Biggest struct {
	Lines   int    `json:"lines"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

type Data struct {
	Version       int         `json:"version"`
	GeneratedAt   string      `json:"generatedAt"`
	Year          int         `json:"year"`
	Repos         []RepoStat  `json:"repos"`
	Totals        Totals      `json:"totals"`
	Authors       []Author    `json:"authors"`
	AuthorsHidden int         `json:"authorsHidden"`
	Newcomers     []string    `json:"newcomers"`
	Monthly       []int       `json:"monthly"`
	Weekday       []int       `json:"weekday"`
	Hour          []int       `json:"hour"`
	Heatmap       [][]int     `json:"heatmap"`
	Peak          Peak        `json:"peak"`
	Streak        Streak      `json:"streak"`
	NightShare    float64     `json:"nightShare"`
	WeekendShare  float64     `json:"weekendShare"`
	Words         []WordCount `json:"words"`
	CommitTypes   []TypeCount `json:"commitTypes"` // nil → null
	Files         []FileCount `json:"files"`
	Languages     []Language  `json:"languages"`
	Branches      BranchStats `json:"branches"`
	FirstCommit   *Bookend    `json:"firstCommit,omitempty"`
	LastCommit    *Bookend    `json:"lastCommit,omitempty"`
	BiggestCommit *Biggest    `json:"biggestCommit"`
}

type Options struct {
	Year        int
	IncludeBots bool
	Excludes    []string
	Anonymize   bool
	TopAuthors  int
	TopWords    int
	TopFiles    int
}

// ── helpers ─────────────────────────────────────────────────────────────────

// orderedCount is a string → int map that remembers insertion order, like a JS Map.
type orderedCount struct {
	keys []string
	m    map[string]int
}

func newOrderedCount() *orderedCount { return &orderedCount{m: map[string]int{}} }

func (o *orderedCount) add(k string, n int) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] += n
}

type kv struct {
	k string
	v int
}

func (o *orderedCount) entries() []kv {
	out := make([]kv, len(o.keys))
	for i, k := range o.keys {
		out[i] = kv{k, o.m[k]}
	}
	return out
}

// localeCompare approximates String.prototype.localeCompare (ICU root collation).
var collator = collate.New(language.Und)

func localeCompare(a, b string) int { return collator.CompareString(a, b) }

// topN sorts by value descending, then by key (locale order), and keeps n.
func topN(o *orderedCount, n int) []kv {
	e := o.entries()
	sort.SliceStable(e, func(i, j int) bool {
		if e[i].v != e[j].v {
			return e[i].v > e[j].v
		}
		return localeCompare(e[i].k, e[j].k) < 0
	})
	if len(e) > n {
		e = e[:n]
	}
	return e
}

// identities is union-find over identity keys so "Bob <a@x>" and "bob <b@y>" become one person.
type identities struct{ parent map[string]string }

func (s *identities) find(k string) string {
	if _, ok := s.parent[k]; !ok {
		s.parent[k] = k
	}
	r := k
	for s.parent[r] != r {
		r = s.parent[r]
	}
	for c := k; s.parent[c] != r; {
		n := s.parent[c]
		s.parent[c] = r
		c = n
	}
	return r
}

func (s *identities) union(a, b string) {
	ra, rb := s.find(a), s.find(b)
	if ra != rb {
		s.parent[ra] = rb
	}
}

var (
	reSpaces  = regexp.MustCompile(jsSpace + `+`)
	reUseless = regexp.MustCompile(`(?i)^(none|noreply|no-reply)@|@localhost$|^$`)
	jsTrimSet = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"
)

func jsTrim(s string) string { return strings.Trim(s, jsTrimSet) }

func emailKey(e string) string { return "e:" + strings.ToLower(jsTrim(e)) }
func nameKey(n string) string {
	return "n:" + reSpaces.ReplaceAllString(strings.ToLower(jsTrim(n)), " ")
}
func usefulEmail(e string) bool { return e != "" && !reUseless.MatchString(jsTrim(e)) }

type localTime struct {
	day                  string
	month, hour, weekday int
	ok                   bool
}

// localParts reads "2025-03-04T23:15:02+03:00" in the author's own local time.
func localParts(iso string) localTime {
	if len(iso) < 13 {
		return localTime{}
	}
	y, e1 := strconv.Atoi(iso[0:4])
	mo, e2 := strconv.Atoi(iso[5:7])
	d, e3 := strconv.Atoi(iso[8:10])
	h, e4 := strconv.Atoi(iso[11:13])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || mo < 1 || mo > 12 || h < 0 || h > 23 {
		return localTime{}
	}
	dow := int(time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC).Weekday()) // 0=Sun
	return localTime{day: iso[:10], month: mo - 1, hour: h, weekday: (dow + 6) % 7, ok: true}
}

func dayDiff(a, b string) int {
	ta, _ := time.Parse("2006-01-02", a)
	tb, _ := time.Parse("2006-01-02", b)
	return int(tb.Sub(ta).Hours() / 24)
}

func parseMillis(iso string) (int64, bool) {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return 0, false
	}
	return t.UnixMilli(), true
}

func sliceDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func strPtr(s string) *string { return &s }

// ── analyze ─────────────────────────────────────────────────────────────────

type person struct {
	names           *orderedCount
	commits, merges int
	added, deleted  int
}

type repoAcc struct {
	stat   RepoStat
	people map[string]bool
}

func Analyze(repos []*Repo, o Options, now time.Time) *Data {
	if o.TopAuthors == 0 {
		o.TopAuthors = 15
	}
	if o.TopWords == 0 {
		o.TopWords = 40
	}
	if o.TopFiles == 0 {
		o.TopFiles = 10
	}
	if o.Excludes == nil {
		o.Excludes = DefaultExcludes
	}
	excluded := makeExcluder(o.Excludes)

	// 1. Flatten, dedupe (forks share hashes), drop bots.
	seen := map[string]bool{}
	var all []*Commit
	for _, r := range repos {
		for _, c := range r.Commits {
			if seen[c.Hash] {
				continue
			}
			seen[c.Hash] = true
			if !o.IncludeBots && isBot(c.Name, c.Email) {
				continue
			}
			cc := *c
			cc.repo = r.Name
			all = append(all, &cc)
		}
	}

	// 2. Identity merging.
	ids := &identities{parent: map[string]string{}}
	for _, c := range all {
		nk := nameKey(c.Name)
		ids.find(nk)
		if usefulEmail(c.Email) {
			ids.union(emailKey(c.Email), nk)
		}
	}
	personOf := func(name string) string { return ids.find(nameKey(name)) }

	priorPeople := map[string]bool{}
	for _, r := range repos {
		for _, p := range r.PriorIdentities {
			// Only look up: never merge new people through old identities.
			nk, ek := nameKey(p.Name), emailKey(p.Email)
			if _, ok := ids.parent[nk]; ok {
				priorPeople[ids.find(nk)] = true
			}
			if _, ok := ids.parent[ek]; ok && usefulEmail(p.Email) {
				priorPeople[ids.find(ek)] = true
			}
		}
	}

	// 3. Walk commits.
	people := map[string]*person{}
	var peopleOrder []string
	monthly := make([]int, 12)
	weekday := make([]int, 7)
	hour := make([]int, 24)
	heatmap := make([][]int, 7)
	for i := range heatmap {
		heatmap[i] = make([]int, 24)
	}
	days := newOrderedCount()
	words := newOrderedCount()
	types := newOrderedCount()
	files := newOrderedCount() // key → commits
	langs := newOrderedCount()
	perRepo := map[string]*repoAcc{}
	var repoOrder []string
	for _, r := range repos {
		if _, ok := perRepo[r.Name]; !ok {
			repoOrder = append(repoOrder, r.Name)
		}
		perRepo[r.Name] = &repoAcc{stat: RepoStat{Name: r.Name}, people: map[string]bool{}}
	}
	merges, added, deleted, typed := 0, 0, 0, 0
	type biggestT struct {
		lines        int
		subject, pid string
		date         string
	}
	var biggest *biggestT

	sorted := append([]*Commit(nil), all...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, okA := parseMillis(sorted[i].Date)
		b, okB := parseMillis(sorted[j].Date)
		return okA && okB && a < b
	})

	for _, c := range sorted {
		pid := personOf(c.Name)
		p := people[pid]
		if p == nil {
			p = &person{names: newOrderedCount()}
			people[pid] = p
			peopleOrder = append(peopleOrder, pid)
		}
		p.names.add(c.Name, 1)
		r := perRepo[c.repo]
		r.people[pid] = true

		if c.Parents > 1 {
			merges++
			p.merges++
			r.stat.Merges++
			continue // merges don't count as "work" commits
		}

		p.commits++
		r.stat.Commits++
		if t := localParts(c.Date); t.ok {
			monthly[t.month]++
			weekday[t.weekday]++
			hour[t.hour]++
			heatmap[t.weekday][t.hour]++
			days.add(t.day, 1)
		}

		for _, w := range wordsOf(c.Subject) {
			words.add(w, 1)
		}
		if ty := commitType(c.Subject); ty != "" {
			typed++
			types.add(ty, 1)
		}

		lines := 0
		for _, f := range c.Files {
			if excluded(f.Path) {
				continue
			}
			lines += f.Added + f.Deleted
			added += f.Added
			deleted += f.Deleted
			p.added += f.Added
			p.deleted += f.Deleted
			r.stat.Added += f.Added
			r.stat.Deleted += f.Deleted
			key := f.Path
			if len(repos) > 1 {
				key = c.repo + "/" + f.Path
			}
			files.add(key, 1)
			if lang := languageOf(f.Path); lang != "" && !f.Binary {
				langs.add(lang, f.Added+f.Deleted)
			}
		}
		if biggest == nil || lines > biggest.lines {
			biggest = &biggestT{lines: lines, subject: c.Subject, pid: pid, date: sliceDate(c.Date)}
		}
	}

	// 4. People → display names (most-used spelling), optional anonymization.
	var ranked []string
	for _, pid := range peopleOrder {
		if people[pid].commits > 0 {
			ranked = append(ranked, pid)
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := people[ranked[i]], people[ranked[j]]
		if a.commits != b.commits {
			return a.commits > b.commits
		}
		return a.added > b.added
	})
	display := map[string]string{}
	for i, pid := range ranked {
		names := people[pid].names.entries()
		sort.SliceStable(names, func(a, b int) bool { return names[a].v > names[b].v })
		if o.Anonymize {
			display[pid] = "Contributor " + strconv.Itoa(i+1)
		} else {
			display[pid] = names[0].k
		}
	}
	for _, pid := range peopleOrder {
		if _, ok := display[pid]; !ok {
			if o.Anonymize {
				display[pid] = "Contributor"
			} else {
				display[pid] = people[pid].names.keys[0]
			}
		}
	}

	commitsTotal := 0
	for _, v := range monthly {
		commitsTotal += v
	}
	authors := make([]Author, 0, len(ranked))
	newcomers := []string{}
	for _, pid := range ranked {
		p := people[pid]
		authors = append(authors, Author{Name: display[pid], Commits: p.commits, Added: p.added, Deleted: p.deleted})
		if !priorPeople[pid] {
			newcomers = append(newcomers, display[pid])
		}
	}
	// If there was no history before this year at all, "newcomers" is meaningless.
	hadHistory := false
	for _, r := range repos {
		if len(r.PriorIdentities) > 0 {
			hadHistory = true
		}
	}

	// 5. Time facts.
	dayList := append([]string(nil), days.keys...)
	sort.Strings(dayList)
	streak := Streak{}
	for i, runStart := 0, 0; i < len(dayList); i++ {
		if i > 0 && dayDiff(dayList[i-1], dayList[i]) != 1 {
			runStart = i
		}
		if l := i - runStart + 1; l > streak.Days {
			streak = Streak{Days: l, Start: strPtr(dayList[runStart]), End: strPtr(dayList[i])}
		}
	}
	var busiest *PeakDay
	for _, e := range days.entries() {
		if busiest == nil || e.v > busiest.Commits || (e.v == busiest.Commits && e.k < busiest.Date) {
			busiest = &PeakDay{Date: e.k, Commits: e.v}
		}
	}
	argmax := func(arr []int) int {
		bi := 0
		for i, v := range arr {
			if v > arr[bi] {
				bi = i
			}
		}
		return bi
	}
	share := func(n int) float64 {
		if commitsTotal == 0 {
			return 0
		}
		return float64(n) / float64(commitsTotal)
	}
	var work []*Commit
	for _, c := range sorted {
		if c.Parents <= 1 {
			work = append(work, c)
		}
	}
	pick := func(c *Commit) *Bookend {
		return &Bookend{Date: sliceDate(c.Date), Subject: c.Subject, Author: display[personOf(c.Name)], Repo: c.repo}
	}

	// 6. Languages: top 6 + other.
	var langSorted []kv
	for _, e := range langs.entries() {
		if e.v > 0 {
			langSorted = append(langSorted, e)
		}
	}
	sort.SliceStable(langSorted, func(i, j int) bool { return langSorted[i].v > langSorted[j].v })
	languages := []Language{}
	other := 0
	for i, e := range langSorted {
		if i < 6 {
			languages = append(languages, Language{Name: strPtr(e.k), Lines: e.v})
		} else {
			other += e.v
		}
	}
	if other > 0 {
		languages = append(languages, Language{Lines: other})
	}

	// 7. Branches & tags.
	ys := strconv.Itoa(o.Year)
	var bs BranchStats
	for _, r := range repos {
		bs.Total += len(r.Branches)
		for _, b := range r.Branches {
			if len(b.LastCommit) >= 4 && b.LastCommit[:4] == ys {
				bs.Active++
			}
		}
		bs.Tags += len(r.Tags)
	}

	d := &Data{
		Version:     DataVersion,
		GeneratedAt: now.UTC().Format("2006-01-02T15:04:05.000Z"),
		Year:        o.Year,
		Repos:       []RepoStat{},
		Totals: Totals{
			Commits: commitsTotal, Merges: merges, Authors: len(authors),
			Added: added, Deleted: deleted, Files: len(files.keys), ActiveDays: len(days.keys),
		},
		Newcomers:    []string{},
		Monthly:      monthly,
		Weekday:      weekday,
		Hour:         hour,
		Heatmap:      heatmap,
		Peak:         Peak{Month: argmax(monthly), Weekday: argmax(weekday), Hour: argmax(hour), Day: busiest},
		Streak:       streak,
		NightShare:   share(hour[0] + hour[1] + hour[2] + hour[3] + hour[4]),
		WeekendShare: share(weekday[5] + weekday[6]),
		Words:        []WordCount{},
		Files:        []FileCount{},
		Languages:    languages,
		Branches:     bs,
	}
	for _, name := range repoOrder {
		r := perRepo[name]
		r.stat.People = len(r.people)
		d.Repos = append(d.Repos, r.stat)
	}
	if hadHistory {
		n := len(newcomers)
		d.Totals.Newcomers = &n
		if len(newcomers) > 30 {
			newcomers = newcomers[:30]
		}
		d.Newcomers = newcomers
	}
	if len(authors) > o.TopAuthors {
		d.AuthorsHidden = len(authors) - o.TopAuthors
		authors = authors[:o.TopAuthors]
	}
	d.Authors = authors
	for _, e := range topN(words, o.TopWords) {
		d.Words = append(d.Words, WordCount{e.k, e.v})
	}
	if commitsTotal > 0 && float64(typed)/float64(commitsTotal) >= 0.2 {
		d.CommitTypes = []TypeCount{}
		for _, e := range topN(types, 8) {
			d.CommitTypes = append(d.CommitTypes, TypeCount{e.k, e.v})
		}
	}
	for _, e := range topN(files, o.TopFiles) {
		d.Files = append(d.Files, FileCount{e.k, e.v})
	}
	if len(work) > 0 {
		d.FirstCommit = pick(work[0])
		d.LastCommit = pick(work[len(work)-1])
	}
	if biggest != nil && biggest.lines > 0 {
		d.BiggestCommit = &Biggest{Lines: biggest.lines, Subject: biggest.subject, Author: display[biggest.pid], Date: biggest.date}
	}
	return d
}
