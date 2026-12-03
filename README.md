# git-wrapped

**Your team's year in code, as a slideshow.** Point it at one or more git repositories and get a polished
"year in review" presentation: who shipped what, when the work happens, the busiest month, the longest streak,
the words you keep writing in commit messages, the files that never rest.

![Preview](docs/preview.png)

- **Private by design.** Runs entirely on your machine. Nothing is uploaded, no telemetry, and the report makes no
  network requests. Emails never appear in the output.
- **One file out.** A single self-contained HTML file. Open it, present it, send it, or print it to PDF.
- **Zero dependencies.** Just Node.js and git, with nothing to audit in `node_modules`.
- **Looks good everywhere.** Responsive from a projector down to a phone, with keyboard, swipe and print support.
- **Your brand or a neutral look.** Five built-in themes, or a small JSON file with your colours, font and logo.
- **One repo or many.** Combine a whole organisation's repositories into one story.

## Quick start

```sh
npx @nintoryan/git-wrapped            # the repo you're in, this year
npx @nintoryan/git-wrapped --open     # …and open it in the browser
```

You can also install it globally. Because the binary is called `git-wrapped`, git picks it up as a subcommand,
and the examples below use that short name:

```sh
npm i -g @nintoryan/git-wrapped
git wrapped --year 2025 --theme midnight
```

Requires Node.js 18.3+ and git.

### Without Node.js

There is also a native build: a single ~4 MB binary that needs nothing but git. Run this inside a repository
to install it and get the report straight away:

```sh
curl -fsSL https://raw.githubusercontent.com/Nintoryan/git-wrapped/main/install.sh | sh -s -- --open
```

Anything after `--` goes to git-wrapped. Leave out `-s -- --open` to only install. Afterwards `git wrapped` works
in any repository.

The script picks the build for macOS or Linux (Intel or ARM) and checks its SHA-256. It installs next to an
existing copy if there is one, otherwise into the first writable folder already on your `PATH` (`~/.local/bin`,
`/opt/homebrew/bin`, `/usr/local/bin`, `~/bin`), so the command works at once. If there's no such folder, it uses
`~/.local/bin` and adds one line to your shell profile (`~/.zshrc`, `~/.bash_profile`/`~/.bashrc` or fish's
`config.fish`). Set `GIT_WRAPPED_DIR` to choose the folder, or `GIT_WRAPPED_NO_MODIFY_PATH=1` to leave your profile
alone.

On Windows, download `git-wrapped-windows-amd64.zip` from the
[latest release](https://github.com/Nintoryan/git-wrapped/releases/latest). With Go installed you can also run
`go install github.com/Nintoryan/git-wrapped/cmd/git-wrapped@latest`.

Both builds take the same options and produce the same report.

## Examples

```sh
# Several repositories in one report
git-wrapped ~/code/api ~/code/web ~/code/mobile --title "Acme Platform"

# A remote repository (cloned to a temp dir with your own git credentials, then deleted)
git-wrapped https://github.com/you/project.git

# Russian slides, dark theme, your accent colour
git-wrapped --lang ru --theme midnight --accent "#ff5a1f"

# Share publicly without naming anyone
git-wrapped --anonymize

# Only the main branch, ignore generated code
git-wrapped --branch main --exclude "src/generated/**" --exclude "*.snap"

# Compute once, then render as many looks as you like
git-wrapped --json stats.json
git-wrapped --from-json stats.json --theme sunny -o sunny.html
```

## What's in the deck

| Slide | What it shows |
| --- | --- |
| Intro | Total commits, with a count-up |
| The year in numbers | Commits, contributors, lines added/removed, active days, files touched, merges, first-timers |
| How the year unfolded | Commits per month and the peak month |
| When the work happens | Weekday × hour heatmap in each author's own time zone, plus night-owl and weekend shares |
| Momentum | Longest daily streak, busiest day, biggest commit |
| Who made it happen | Top contributors |
| Welcome aboard | People whose first commit landed this year |
| Commit-message words | The words your team writes the most |
| What kind of work | Conventional-commit types (`feat`, `fix`, …), shown when the repo uses them |
| Most-touched files | Files changed in the most commits |
| Where the lines went | Lines changed per language |
| Branches & releases | Branches, branches active this year, merges, tags |
| Repository by repository | Shown when there's more than one repo |
| First and last | The first and last commits of the year |

Slides with nothing interesting to show are skipped.

**Navigation:** use ← → or Space to move, Home/End to jump, `F` for fullscreen, or swipe on a phone. The URL hash
(`#5`) links straight to a slide. To export to PDF, print the page and choose "Save as PDF": you get one slide per page.

## Themes

```sh
git-wrapped --list-themes
```

| Theme | Look |
| --- | --- |
| `minimal` (default) | Clean, light, neutral |
| `midnight` | Dark violet, calm |
| `sunny` | Warm yellow, loud and happy |
| `ocean` | Fresh teal and blue |
| `terminal` | Green-on-black monospace |

### Your own brand

Create a JSON file. Everything is optional, and anything you leave out comes from the theme you `extends`:

```json
{
  "extends": "minimal",
  "colors": {
    "accent": "#ff5a1f",
    "heroBg": "linear-gradient(135deg, #1b1b1f, #3a1f14)",
    "heroText": "#ffffff",
    "heroAccent": "#ff8a5c"
  },
  "font": { "family": "Inter, sans-serif", "file": "./fonts/Inter-Variable.woff2" },
  "logo": "./logo.svg"
}
```

```sh
git-wrapped --theme ./brand.json
```

Font and logo files are embedded into the HTML, so the report still works offline. Paths are relative to the
theme file. See [`examples/brand-theme.json`](examples/brand-theme.json) for every available key.

| Key | Meaning |
| --- | --- |
| `colors.bg`, `surface`, `border`, `text`, `muted` | Base palette of regular slides |
| `colors.accent`, `accentText` | Highlights, bars and the text on top of them |
| `colors.heroBg`, `heroText`, `heroAccent` | First and last slide (any CSS background, gradients included) |
| `palette` | Seven colours for the language chart; the last one is used for "Other" |
| `font`, `headingFont` | `family` (CSS stack), plus optional `file` (local .woff2/.ttf/.otf) or `url` |
| `radius` | Corner radius, e.g. `"16px"` |
| `logo` | Local image file (svg/png/jpg/webp) shown on the first slide |

## Options

```
-y, --year <yyyy>        Year to review (default: this year; last year during January)
-o, --out <file>         Output HTML file (default: git-wrapped-<year>.html)
-t, --theme <name|file>  Built-in theme or path to a theme .json (default: minimal)
    --accent <color>     Override the theme's accent colour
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
    --open               Open the report when done
    --list-themes        Show built-in themes
```

## How the numbers are counted

- **Commits** are non-merge commits *authored* in the selected year, read from every branch, remote branch and tag,
  and deduplicated by hash (so forks and cherry-picks across repos aren't double-counted). Merge commits are counted
  separately.
- **People.** Different spellings of the same person are merged when they share an email address or a name
  (case-insensitive). Your repository's `.mailmap` is respected too. Bots are skipped unless you pass `--include-bots`.
- **Time** uses each author's own local time zone, so the heatmap reflects when people actually worked.
- **Lines and files** skip lockfiles, minified files and source maps by default. Add your own with `--exclude`.
- **First-timers** are people with no commits in the scanned history before the year started.

## Privacy

- Everything runs locally. git is called directly, without a shell, and only read-only commands are used on your repos.
- The HTML loads nothing from the internet: no CDNs, no analytics, no web fonts (unless your theme sets a font `url`).
- Email addresses are never written to the report or the JSON.
- `--anonymize` replaces names. Commit messages and file paths still appear. If they're sensitive, review the
  `--json` output, edit it, and render with `--from-json`.

## Adding a language

Copy the `en` block in [`src/i18n.js`](src/i18n.js), translate it, and register it in `LANGS`. Do the same in
[`internal/wrapped/i18n.go`](internal/wrapped/i18n.go) for the native build, including the month and weekday names.
Pull requests are welcome.

## Development

```sh
npm test                      # node:test, no dependencies
node bin/git-wrapped.js . --open
```

The native build lives in [`internal/wrapped`](internal/wrapped) and mirrors `src/` file by file. The slide CSS,
the in-page script and the themes are shared (`src/render/assets`, `src/themes`), so only the logic is written
twice. Any change to the logic goes into both, and CI checks that they still produce byte-identical output:

```sh
go test ./...
go build -o gw ./cmd/git-wrapped
scripts/fixture-repo.sh /tmp/fixture && scripts/parity.sh ./gw 2025 /tmp/fixture
```

To release, bump the version in `package.json`, publish to npm, then push a matching tag (`git tag v0.2.0 &&
git push --tags`). The release workflow builds the binaries for every platform and attaches them to a GitHub
release.

## License

MIT
