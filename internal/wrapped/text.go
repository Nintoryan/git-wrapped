// Commit-message tokenizing, stopwords, globs and file-extension → language.
// Mirrors src/text.js; keep the two in sync.
package wrapped

import (
	"regexp"
	"strings"
)

const stopEN = `a about above after again against all also am an and any are as at be because been before being
below between both but by can could did do does doing done down during each few for from further had has have
having he her here hers him his how i if in into is it its itself just let me more most my no nor not now of off
on once only or other our ours out over own same she should so some such than that the their them then there
these they this those through to too under until up very was we were what when where which while who whom why
will with would you your yours yet via per etc use used using get got make made new now still some lot lots ok
merge merged merging branch branches pull request requests remote tracking origin into master main head pr wip`

const stopRU = `и в во не что он на я с со как а то все она так его но да ты к у же вы за бы по только ее мне было
вот от меня еще нет о из ему теперь когда даже ну вдруг ли если уже или ни быть был него до вас нибудь опять уж
вам ведь там потом себя ничего ей может они тут где есть надо ней для мы тебя их чем была сам чтоб без будто чего
раз тоже себе под будет ж тогда кто этот того потому этого какой совсем ним здесь этом один почти мой тем чтобы нее
сейчас были куда зачем всех никогда можно при наконец два об другой хоть после над больше тот через эти нас про
всего них какая много разве три эту моя впрочем хорошо свою этой перед иногда лучше чуть том нельзя такой им более
всегда конечно всю между это эти этих этим ещё также ветка ветки мерж мердж слияние`

var stopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(stopEN + " " + stopRU) {
		m[w] = true
	}
	return m
}()

// jsSpace is JavaScript's \s, which (unlike RE2's) includes Unicode spaces.
const jsSpace = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`
const jsNonSpace = `[^\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	reURL        = regexp.MustCompile(`https?://` + jsNonSpace + `+`)
	reIssue      = regexp.MustCompile(`#[0-9]+`)
	reTokenSplit = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	reDigits     = regexp.MustCompile(`^[0-9]+$`)
	reHexish     = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	reConvention = regexp.MustCompile(`^(\w+)(?:\([^)]*\))?!?:` + jsSpace)
)

// jsLen is the length of s in UTF-16 code units, like String.prototype.length.
func jsLen(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// wordsOf returns the unique interesting words of one commit subject, in first-seen order.
func wordsOf(subject string) []string {
	clean := strings.ToLower(subject)
	clean = reURL.ReplaceAllString(clean, " ")
	clean = reIssue.ReplaceAllString(clean, " ")
	seen := map[string]bool{}
	var out []string
	for _, w := range reTokenSplit.Split(clean, -1) {
		l := jsLen(w)
		if l < 3 || l > 24 {
			continue
		}
		if reDigits.MatchString(w) || reHexish.MatchString(w) || stopwords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// commitType returns the conventional-commit type ("feat", "fix", …) or "".
func commitType(subject string) string {
	m := reConvention.FindStringSubmatch(subject)
	if m == nil {
		return ""
	}
	return strings.ToLower(m[1])
}

// DefaultExcludes are files that change a lot without anyone really "working" on them.
var DefaultExcludes = []string{
	"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lockb", "npm-shrinkwrap.json",
	"Cargo.lock", "Gemfile.lock", "composer.lock", "poetry.lock", "Pipfile.lock", "uv.lock",
	"go.sum", "packages.lock.json", "Podfile.lock", "pubspec.lock", "flake.lock",
	"*.min.js", "*.min.css", "*.map",
}

// globToMatcher: `*` (no slash), `**` (anything), `?`. Patterns without a slash match the basename.
func globToMatcher(pattern string) func(string) bool {
	var re strings.Builder
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				re.WriteString(".*")
				i++
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
				}
			} else {
				re.WriteString("[^/]*")
			}
		case c == '?':
			re.WriteString("[^/]")
		case strings.IndexByte(`.+^${}()|[]\`, c) >= 0:
			re.WriteByte('\\')
			re.WriteByte(c)
		default:
			re.WriteByte(c)
		}
	}
	rx, err := regexp.Compile("^(?:" + re.String() + ")$")
	if err != nil {
		return func(string) bool { return false }
	}
	basenameOnly := !strings.Contains(pattern, "/")
	return func(p string) bool {
		if basenameOnly {
			p = p[strings.LastIndexByte(p, '/')+1:]
		}
		return rx.MatchString(p)
	}
}

func makeExcluder(patterns []string) func(string) bool {
	ms := make([]func(string) bool, len(patterns))
	for i, p := range patterns {
		ms[i] = globToMatcher(p)
	}
	return func(p string) bool {
		for _, m := range ms {
			if m(p) {
				return true
			}
		}
		return false
	}
}

var (
	reBraceRename = regexp.MustCompile(`\{([^{}]*) => ([^{}]*)\}`)
	reMultiSlash  = regexp.MustCompile(`//+`)
)

// resolveRenamedPath: numstat paths may be "old => new" or "dir/{old => new}/f". Keep the new path.
func resolveRenamedPath(p string) string {
	if !strings.Contains(p, " => ") {
		return p
	}
	if strings.Contains(p, "{") {
		p = reBraceRename.ReplaceAllString(p, "${2}")
		p = reMultiSlash.ReplaceAllString(p, "/")
		return strings.TrimPrefix(p, "/")
	}
	return strings.Split(p, " => ")[1]
}

var langByExt = map[string]string{
	"js": "JavaScript", "mjs": "JavaScript", "cjs": "JavaScript", "jsx": "JavaScript",
	"ts": "TypeScript", "tsx": "TypeScript", "mts": "TypeScript", "cts": "TypeScript",
	"py": "Python", "ipynb": "Jupyter", "rb": "Ruby", "go": "Go", "rs": "Rust", "java": "Java", "kt": "Kotlin", "kts": "Kotlin",
	"scala": "Scala", "swift": "Swift", "m": "Objective-C", "mm": "Objective-C", "c": "C", "h": "C/C++ header",
	"cc": "C++", "cpp": "C++", "cxx": "C++", "hpp": "C++", "hh": "C++", "cs": "C#", "fs": "F#", "vb": "Visual Basic",
	"php": "PHP", "pl": "Perl", "lua": "Lua", "r": "R", "jl": "Julia", "dart": "Dart", "ex": "Elixir", "exs": "Elixir",
	"erl": "Erlang", "hs": "Haskell", "clj": "Clojure", "ml": "OCaml", "zig": "Zig", "nim": "Nim", "sol": "Solidity",
	"sh": "Shell", "bash": "Shell", "zsh": "Shell", "fish": "Shell", "ps1": "PowerShell", "bat": "Batch",
	"html": "HTML", "htm": "HTML", "css": "CSS", "scss": "SCSS", "sass": "SCSS", "less": "Less",
	"vue": "Vue", "svelte": "Svelte", "astro": "Astro",
	"sql": "SQL", "graphql": "GraphQL", "gql": "GraphQL", "proto": "Protobuf",
	"md": "Markdown", "mdx": "Markdown", "rst": "reStructuredText", "tex": "TeX",
	"json": "JSON", "yaml": "YAML", "yml": "YAML", "toml": "TOML", "xml": "XML", "ini": "INI",
	"tf": "Terraform", "hcl": "HCL", "nix": "Nix", "gradle": "Gradle", "cmake": "CMake",
	"shader": "Shaders", "hlsl": "Shaders", "glsl": "Shaders", "cginc": "Shaders", "compute": "Shaders", "wgsl": "Shaders",
	"unity": "Unity scenes", "prefab": "Unity prefabs", "asset": "Unity assets", "mat": "Unity assets", "anim": "Unity assets",
	"controller": "Unity assets", "meta": "Unity meta",
	"gd": "GDScript", "tscn": "Godot scenes", "uasset": "Unreal assets", "umap": "Unreal assets",
}

var langSpecial = map[string]string{"Dockerfile": "Dockerfile", "Makefile": "Makefile", "CMakeLists.txt": "CMake"}

// languageOf returns the language of a path, or "" if unknown.
func languageOf(p string) string {
	base := p[strings.LastIndexByte(p, '/')+1:]
	if l, ok := langSpecial[base]; ok {
		return l
	}
	dot := strings.LastIndexByte(base, '.')
	if dot <= 0 {
		return ""
	}
	return langByExt[strings.ToLower(base[dot+1:])]
}

var (
	reBotName     = regexp.MustCompile(`(?i)\[bot\]|(^|[^a-z])bot$|dependabot|renovate|github-actions|greenkeeper|snyk|semantic-release|allcontributors|pre-commit-ci`)
	reBotEmail    = regexp.MustCompile(`(?i)\[bot\]@`)
	reBotEmailPre = regexp.MustCompile(`(?i)^(bot|noreply-bot)@`)
)

func isBot(name, email string) bool {
	return reBotName.MatchString(name) || reBotEmail.MatchString(email) || reBotEmailPre.MatchString(email)
}
