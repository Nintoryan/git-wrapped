package wrapped

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

var hashN int

func cm(name, email, date, subject string, files ...FileChange) *Commit {
	hashN++
	return &Commit{Hash: "h" + itoa(hashN), Parents: 1, Name: name, Email: email, Date: date, Subject: subject, Files: files}
}

func fc(path string, a, d int) FileChange { return FileChange{Path: path, Added: a, Deleted: d} }

func repoOf(commits ...*Commit) *Repo { return &Repo{Name: "demo", Commits: commits} }

func run(o Options, repos ...*Repo) *Data {
	if o.Year == 0 {
		o.Year = 2025
	}
	return Analyze(repos, o, time.Now())
}

func TestMergesIdentities(t *testing.T) {
	d := run(Options{}, repoOf(
		cm("Ann Lee", "ann@work.com", "2025-01-02T10:00:00+00:00", "a"),
		cm("ann lee", "ann@home.com", "2025-01-03T10:00:00+00:00", "b"),
		cm("annl", "ann@work.com", "2025-01-04T10:00:00+00:00", "c"),
		cm("Bob", "bob@x.com", "2025-01-04T11:00:00+00:00", "d"),
	))
	if d.Totals.Authors != 2 || d.Authors[0].Name != "Ann Lee" || d.Authors[0].Commits != 3 || d.Authors[1].Name != "Bob" {
		t.Fatalf("got %+v", d.Authors)
	}
}

func TestNoreplyDoesNotMerge(t *testing.T) {
	d := run(Options{}, repoOf(
		cm("A", "none@none", "2025-01-02T10:00:00+00:00", "a"),
		cm("B", "none@none", "2025-01-02T11:00:00+00:00", "b"),
	))
	if d.Totals.Authors != 2 {
		t.Fatal(d.Totals.Authors)
	}
}

func TestBotsAndMerges(t *testing.T) {
	merge := cm("Ann", "ann@x.com", "2025-02-01T10:00:00+00:00", "Merge branch dev")
	merge.Parents = 2
	commits := []*Commit{
		cm("dependabot[bot]", "49699333+dependabot[bot]@users.noreply.github.com", "2025-02-01T10:00:00+00:00", "bump x"),
		merge,
		cm("Ann", "ann@x.com", "2025-02-01T12:00:00+00:00", "real work"),
	}
	d := run(Options{}, repoOf(commits...))
	if d.Totals.Commits != 1 || d.Totals.Merges != 1 || d.Totals.Authors != 1 {
		t.Fatalf("%+v", d.Totals)
	}
	if run(Options{IncludeBots: true}, repoOf(commits...)).Totals.Commits != 2 {
		t.Fatal("bots not included")
	}
}

func TestAuthorLocalTime(t *testing.T) {
	d := run(Options{}, repoOf(cm("A", "a@x", "2025-03-02T23:30:00+03:00", "late")))
	if d.Hour[23] != 1 || d.Weekday[6] != 1 || d.Heatmap[6][23] != 1 || d.Monthly[2] != 1 {
		t.Fatal("wrong local time buckets")
	}
}

func TestStreakAndBusiestDay(t *testing.T) {
	d := run(Options{}, repoOf(
		cm("A", "a@x", "2025-05-01T10:00:00+00:00", "x"),
		cm("A", "a@x", "2025-05-02T10:00:00+00:00", "x"),
		cm("A", "a@x", "2025-05-02T11:00:00+00:00", "x"),
		cm("A", "a@x", "2025-05-03T10:00:00+00:00", "x"),
		cm("A", "a@x", "2025-05-10T10:00:00+00:00", "x"),
	))
	if d.Streak.Days != 3 || *d.Streak.Start != "2025-05-01" || *d.Streak.End != "2025-05-03" {
		t.Fatalf("%+v", d.Streak)
	}
	if *d.Peak.Day != (PeakDay{"2025-05-02", 2}) {
		t.Fatalf("%+v", d.Peak.Day)
	}
}

func TestExcludesLockfiles(t *testing.T) {
	d := run(Options{Excludes: []string{"package-lock.json"}}, repoOf(
		cm("A", "a@x", "2025-01-01T10:00:00+00:00", "deps", fc("package-lock.json", 5000, 4000), fc("src/app.js", 10, 2)),
	))
	if d.Totals.Added != 10 || d.Totals.Deleted != 2 || len(d.Files) != 1 || d.Files[0].Path != "src/app.js" || *d.Languages[0].Name != "JavaScript" {
		t.Fatalf("%+v %+v", d.Totals, d.Files)
	}
}

func TestNewcomers(t *testing.T) {
	r := repoOf(
		cm("Old Timer", "old@x", "2025-01-01T10:00:00+00:00", "x"),
		cm("New Kid", "new@x", "2025-01-01T11:00:00+00:00", "x"),
	)
	r.PriorIdentities = []Identity{{"Old Timer", "old@x"}}
	d := run(Options{}, r)
	if *d.Totals.Newcomers != 1 || !reflect.DeepEqual(d.Newcomers, []string{"New Kid"}) {
		t.Fatalf("%v", d.Newcomers)
	}
}

func TestAnonymizeAndNoEmails(t *testing.T) {
	d := run(Options{Anonymize: true}, repoOf(
		cm("Secret Person", "s@x", "2025-01-01T10:00:00+00:00", "first"),
		cm("Other", "private@example.com", "2025-01-02T10:00:00+00:00", "last"),
	))
	b, _ := json.Marshal(d)
	for _, s := range []string{"Secret Person", `"Other"`, "s@x", "private@example.com"} {
		if strings.Contains(string(b), s) {
			t.Fatalf("leaked %q", s)
		}
	}
}

func TestDedupeAcrossRepos(t *testing.T) {
	shared := cm("A", "a@x", "2025-01-01T10:00:00+00:00", "x")
	fork := repoOf(shared)
	fork.Name = "fork"
	if d := run(Options{}, repoOf(shared), fork); d.Totals.Commits != 1 {
		t.Fatal(d.Totals.Commits)
	}
}

func TestTextHelpers(t *testing.T) {
	sorted := func(s []string) []string { sort.Strings(s); return s }
	if got := sorted(wordsOf("Fix: the login bug in auth (#123) a1b2c3d4e5")); !reflect.DeepEqual(got, []string{"auth", "bug", "fix", "login"}) {
		t.Fatal(got)
	}
	if got := sorted(wordsOf("Исправил баг в авторизации")); !reflect.DeepEqual(got, []string{"авторизации", "баг", "исправил"}) {
		t.Fatal(got)
	}
	cases := map[string]string{
		commitType("feat(api)!: new thing"):         "feat",
		commitType("just a message"):                "",
		resolveRenamedPath("src/{old => new}/a.js"): "src/new/a.js",
		resolveRenamedPath("{ => lib}/a.js"):        "lib/a.js",
		resolveRenamedPath("a.txt => b.txt"):        "b.txt",
		languageOf("Assets/Scenes/Main.unity"):      "Unity scenes",
		languageOf("Dockerfile"):                    "Dockerfile",
		languageOf("README"):                        "",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	if !globToMatcher("*.min.js")("dist/app.min.js") || !globToMatcher("docs/**")("docs/a/b.md") || globToMatcher("docs/**")("src/docs.md") {
		t.Error("glob")
	}
	if !isBot("renovate[bot]", "x@y") || isBot("Robot Robertson", "rr@x.com") {
		t.Error("isBot")
	}
}

// Expected values come from Node's Intl (ICU) for the same inputs.
func TestFormatMatchesIntl(t *testing.T) {
	en, ru := newFormatter("en"), newFormatter("ru")
	check := func(got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	check(en.n(1234567), "1,234,567")
	check(ru.n(1234), "1 234")
	for in, want := range map[int]string{100000: "100K", 123456: "123.5K", 999949: "999.9K", 999950: "1M", 1250000: "1.3M", 1049999: "1M", 1050000: "1.1M", 99999999: "100M", 2500000000000: "2.5T", 1500000000000000: "1500T"} {
		check(en.big(in), want)
	}
	check(ru.big(123456), "123,5 тыс.")
	check(ru.big(15500000), "15,5 млн")
	for in, want := range map[float64]string{0: "0%", 0.004: "<1%", 0.0001: "<1%", 0.996: ">99%", 0.994: "99%", 0.005: "1%", 0.0149: "1%", 0.015: "2%", 0.125: "13%", 0.285: "29%", 0.145: "15%", 1: "100%"} {
		check(en.pct(in), want)
	}
	check(ru.pct(0.5), "50 %")
	check(ru.pct(0.001), "<1 %")
	check(en.date("2025-03-04"), "March 4")
	check(ru.date("2025-03-04"), "4 марта")
	check(toFixed(0.03125, 4), "0.0313")
	check(toFixed(0.00005, 4), "0.0001")
	check(toFixed(1.2, 2), "1.20")
}

func TestThemes(t *testing.T) {
	if _, err := LoadTheme("does-not-exist", ""); err == nil || !strings.Contains(err.Error(), "Unknown theme") {
		t.Fatal(err)
	}
	th, err := LoadTheme("midnight", "#ff5a1f")
	if err != nil || th.Colors["accent"] != "#ff5a1f" || th.Palette[0] != "#ff5a1f" || th.Colors["bg"] != "#0b0d17" {
		t.Fatal(err, th)
	}
	if _, err := LoadTheme("minimal", "red;}</style>"); err == nil || !strings.Contains(err.Error(), "Invalid CSS") {
		t.Fatal("CSS injection accepted")
	}
	if len(ListThemes()) != 5 {
		t.Fatal(ListThemes())
	}
}
