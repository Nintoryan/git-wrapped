// Command-line interface. Mirrors src/cli.js: same flags, messages and exit codes.
package wrapped

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	gitwrapped "github.com/Nintoryan/git-wrapped"
)

func helpText() string {
	return `
git-wrapped ` + gitwrapped.Version + ` — a "year in review" slideshow for your git repositories.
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
`
}

// ── argument parsing (same rules as node:util parseArgs in strict mode) ─────

type optSpec struct {
	long, short string
	takesValue  bool
	multiple    bool
}

var optSpecs = []optSpec{
	{"year", "y", true, false},
	{"out", "o", true, false},
	{"theme", "t", true, false},
	{"accent", "", true, false},
	{"lang", "l", true, false},
	{"title", "", true, false},
	{"outro", "", true, false},
	{"branch", "b", true, true},
	{"exclude", "x", true, true},
	{"no-default-excludes", "", false, false},
	{"include-bots", "", false, false},
	{"anonymize", "", false, false},
	{"top", "", true, false},
	{"json", "", true, false},
	{"from-json", "", true, false},
	{"open", "", false, false},
	{"list-themes", "", false, false},
	{"quiet", "q", false, false},
	{"help", "h", false, false},
	{"version", "v", false, false},
}

type parsedArgs struct {
	values      map[string][]string // set string options (last wins unless multiple)
	flags       map[string]bool
	positionals []string
}

func (p *parsedArgs) str(name string) (string, bool) {
	v, ok := p.values[name]
	if !ok || len(v) == 0 {
		return "", false
	}
	return v[len(v)-1], true
}

func parseArgs(argv []string) (*parsedArgs, error) {
	p := &parsedArgs{values: map[string][]string{}, flags: map[string]bool{}}
	byLong := map[string]optSpec{}
	byShort := map[string]optSpec{}
	for _, s := range optSpecs {
		byLong[s.long] = s
		if s.short != "" {
			byShort[s.short] = s
		}
	}
	set := func(s optSpec, val string) {
		if s.multiple {
			p.values[s.long] = append(p.values[s.long], val)
		} else {
			p.values[s.long] = []string{val}
		}
	}
	label := func(s optSpec) string {
		if s.short != "" {
			return "-" + s.short + ", --" + s.long
		}
		return "--" + s.long
	}
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--":
			p.positionals = append(p.positionals, argv[i+1:]...)
			return p, nil
		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a[2:], "=")
			s, ok := byLong[name]
			if !ok {
				return nil, fmt.Errorf("Unknown option '--%s'", name)
			}
			if !s.takesValue {
				if hasVal {
					return nil, fmt.Errorf("Option '--%s' does not take an argument", name)
				}
				p.flags[s.long] = true
				continue
			}
			if !hasVal {
				if i+1 >= len(argv) || strings.HasPrefix(argv[i+1], "-") {
					return nil, fmt.Errorf("Option '%s <value>' argument missing", label(s))
				}
				i++
				val = argv[i]
			}
			set(s, val)
		case strings.HasPrefix(a, "-") && len(a) > 1:
			for j := 1; j < len(a); j++ {
				c := a[j : j+1]
				s, ok := byShort[c]
				if !ok {
					return nil, fmt.Errorf("Unknown option '-%s'", c)
				}
				if !s.takesValue {
					p.flags[s.long] = true
					continue
				}
				if j+1 < len(a) {
					set(s, a[j+1:])
				} else {
					if i+1 >= len(argv) || strings.HasPrefix(argv[i+1], "-") {
						return nil, fmt.Errorf("Option '%s <value>' argument missing", label(s))
					}
					i++
					set(s, argv[i])
				}
				break
			}
		default:
			p.positionals = append(p.positionals, a)
		}
	}
	return p, nil
}

// parseInt mimics Number.parseInt(s, 10): leading digits after optional whitespace and sign.
func parseInt(s string) (int, bool) {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	m := regexp.MustCompile(`^[+-]?[0-9]+`).FindString(s)
	if m == "" {
		return 0, false
	}
	n, err := strconv.Atoi(m)
	return n, err == nil
}

func defaultYear(now time.Time) int {
	if now.Month() == time.January {
		return now.Year() - 1
	}
	return now.Year()
}

var (
	reURLScheme = regexp.MustCompile(`^(https?|ssh|git)://`)
	reScpLike   = regexp.MustCompile(`^[\w.-]+@[\w.-]+:`)
)

func isURL(s string) bool { return reURLScheme.MatchString(s) || reScpLike.MatchString(s) }

func repoNameFromURL(u string) string {
	name := strings.TrimSuffix(path.Base(strings.TrimRight(u, "/")), ".git")
	if name == "" || name == "." || name == "/" {
		return "repository"
	}
	return name
}

func openInBrowser(file string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", file)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", file)
	default:
		cmd = exec.Command("xdg-open", file)
	}
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
		time.Sleep(300 * time.Millisecond) // let the opener start before we exit
	}
}

func writeJSON(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	return b.Bytes()
}

// Main runs the CLI and returns the process exit code.
func Main(argv []string, stdout, stderr io.Writer) int {
	errf := func(format string, a ...any) { fmt.Fprintf(stderr, "git-wrapped: "+format+"\n", a...) }
	args, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintf(stderr, "git-wrapped: %s\nRun git-wrapped --help for usage.\n", err)
		return 2
	}
	if args.flags["help"] {
		fmt.Fprintln(stdout, helpText())
		return 0
	}
	if args.flags["version"] {
		fmt.Fprintln(stdout, gitwrapped.Version)
		return 0
	}
	if args.flags["list-themes"] {
		for _, t := range ListThemes() {
			fmt.Fprintf(stdout, "  %-10s %s\n", t.Name, t.Description)
		}
		return 0
	}
	log := func(m string) {
		if !args.flags["quiet"] {
			fmt.Fprintln(stderr, m)
		}
	}

	lang, ok := args.str("lang")
	if !ok || lang == "" {
		lang = DetectLang()
	}
	if lang != "en" && lang != "ru" {
		errf("unsupported language \"%s\" (available: %s)", lang, strings.Join(Langs, ", "))
		return 2
	}
	for _, b := range args.values["branch"] {
		if strings.HasPrefix(b, "-") {
			errf("--branch must be a ref name")
			return 2
		}
	}
	topStr, ok := args.str("top")
	if !ok {
		topStr = "15"
	}
	top, ok := parseInt(topStr)
	if !ok || top <= 0 {
		errf("--top must be a positive number")
		return 2
	}

	themeName, ok := args.str("theme")
	if !ok {
		themeName = "minimal"
	}
	accent, _ := args.str("accent")
	theme, err := LoadTheme(themeName, accent)
	if err != nil {
		errf("%s", err)
		return 2
	}

	var data *Data
	if fromJSON, ok := args.str("from-json"); ok {
		raw, err := os.ReadFile(fromJSON)
		if err != nil {
			errf("%s", err)
			return 1
		}
		var probe struct {
			Version any `json:"version"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			errf("%s is not valid JSON: %s", fromJSON, err)
			return 1
		}
		if v, ok := probe.Version.(float64); !ok || v != DataVersion {
			errf("this JSON was made by an incompatible version")
			return 2
		}
		data = &Data{}
		if err := json.Unmarshal(raw, data); err != nil {
			errf("%s: %s", fromJSON, err)
			return 1
		}
	} else {
		year := defaultYear(time.Now())
		if ys, ok := args.str("year"); ok {
			var valid bool
			if year, valid = parseInt(ys); !valid {
				year = 0
			}
		}
		if !(year > 1970 && year < 3000) {
			ys, _ := args.str("year")
			errf("invalid year \"%s\"", ys)
			return 2
		}
		targets := args.positionals
		if len(targets) == 0 {
			targets = []string{"."}
		}
		var temp []string
		defer func() {
			for _, t := range temp {
				_ = os.RemoveAll(t)
			}
		}()
		var repos []*Repo
		for _, target := range targets {
			var dir, name string
			if isURL(target) {
				tmp, err := os.MkdirTemp("", "git-wrapped-")
				if err != nil {
					errf("%s", err)
					return 1
				}
				temp = append(temp, tmp)
				dir = filepath.Join(tmp, "repo.git")
				name = repoNameFromURL(target)
				log("↓ cloning " + target)
				if err := cloneBare(target, dir); err != nil {
					errf("%s", err)
					return 1
				}
			} else {
				dir, _ = filepath.Abs(target)
				if st, err := os.Stat(dir); err != nil || !st.IsDir() {
					errf("Not a directory: %s", target)
					return 1
				}
				if !isGitRepo(dir) {
					errf("Not a git repository: %s", target)
					return 1
				}
				base := filepath.Base(dir)
				name = strings.TrimSuffix(base, ".git")
				if name == "" {
					name = base
				}
			}
			log("… reading " + name)
			r, err := collectRepo(dir, year, args.values["branch"])
			if err != nil {
				errf("%s", err)
				return 1
			}
			r.Name = name
			repos = append(repos, r)
		}
		// Disambiguate identical folder names.
		counts := map[string]int{}
		for _, r := range repos {
			counts[r.Name]++
			if n := counts[r.Name]; n > 1 {
				r.Name = fmt.Sprintf("%s (%d)", r.Name, n)
			}
		}

		excludes := []string{}
		if !args.flags["no-default-excludes"] {
			excludes = append(excludes, DefaultExcludes...)
		}
		excludes = append(excludes, args.values["exclude"]...)
		data = Analyze(repos, Options{
			Year: year, Excludes: excludes, IncludeBots: args.flags["include-bots"],
			Anonymize: args.flags["anonymize"], TopAuthors: top,
		}, time.Now())
		if data.Totals.Commits == 0 {
			errf("no commits found in %d. Try another --year?", year)
			return 1
		}
	}

	if jsonOut, ok := args.str("json"); ok {
		if err := os.WriteFile(jsonOut, writeJSON(data), 0o644); err != nil {
			errf("%s", err)
			return 1
		}
		log("✓ stats → " + jsonOut)
	}

	outName, ok := args.str("out")
	if !ok || outName == "" {
		outName = fmt.Sprintf("git-wrapped-%d.html", data.Year)
	}
	out, _ := filepath.Abs(outName)
	title, _ := args.str("title")
	var outro *string
	if v, ok := args.str("outro"); ok {
		outro = &v
	}
	html := RenderHTML(data, RenderOptions{Theme: theme, Lang: lang, Title: title, Outro: outro})
	if err := os.WriteFile(out, []byte(html), 0o644); err != nil {
		errf("%s", err)
		return 1
	}
	log(fmt.Sprintf("✓ %d commits from %d contributor(s) → %s", data.Totals.Commits, data.Totals.Authors, out))
	if args.flags["open"] {
		openInBrowser(out)
	}
	return 0
}
