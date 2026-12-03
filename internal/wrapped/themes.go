// Theme loading: built-in presets or a user JSON file (which may `extends` a preset).
// Fonts and logos referenced by a custom theme are embedded as data URLs, so the
// report stays a single offline file. Mirrors src/themes.js.
package wrapped

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	gitwrapped "github.com/Nintoryan/git-wrapped"
)

type FontFace struct{ Name, Src, Weight string }

// Theme is a loaded theme, ready to render.
type Theme struct {
	Colors        map[string]string
	Palette       []string
	Radius        string
	FontFamily    string
	HeadingFamily string
	FontFaces     []FontFace
	Logo          string
}

type ThemeInfo struct{ Name, Description string }

type jsonObj = map[string]any

func ListThemes() []ThemeInfo {
	entries, _ := gitwrapped.Themes.ReadDir("src/themes")
	var out []ThemeInfo
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		t, err := readBuiltinFile(e.Name())
		if err != nil {
			continue
		}
		name, _ := t["name"].(string)
		desc, _ := t["description"].(string)
		out = append(out, ThemeInfo{name, desc})
	}
	return out
}

func readBuiltinFile(file string) (jsonObj, error) {
	b, err := gitwrapped.Themes.ReadFile(path.Join("src/themes", file))
	if err != nil {
		return nil, err
	}
	var t jsonObj
	err = json.Unmarshal(b, &t)
	return t, err
}

var reThemeName = regexp.MustCompile(`(?i)^[a-z0-9-]+$`)

func readBuiltin(name string) jsonObj {
	if !reThemeName.MatchString(name) {
		return nil
	}
	t, err := readBuiltinFile(name + ".json")
	if err != nil {
		return nil
	}
	return t
}

var mimeByExt = map[string]string{
	".woff2": "font/woff2", ".woff": "font/woff", ".ttf": "font/ttf", ".otf": "font/otf",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".svg": "image/svg+xml", ".webp": "image/webp", ".gif": "image/gif",
}

func dataURL(p string) (string, error) {
	mime, ok := mimeByExt[strings.ToLower(filepath.Ext(p))]
	if !ok {
		return "", fmt.Errorf("Unsupported file type for theme asset: %s", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}

// CSS values come from a file the user controls; keep them from breaking out of their declaration.
var reSafeCSS = regexp.MustCompile(`^[^;{}<>\\]*$`)

func checkCSS(v any, where string) (string, error) {
	s, ok := v.(string)
	if !ok || !reSafeCSS.MatchString(s) {
		j, _ := json.Marshal(v)
		if v == nil {
			j = []byte("undefined")
		}
		return "", fmt.Errorf("Invalid CSS value for %s: %s", where, j)
	}
	return s, nil
}

// truthy follows JavaScript truthiness for JSON values.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	default:
		return true
	}
}

func asObj(v any) jsonObj {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return jsonObj{}
}

func spread(objs ...jsonObj) jsonObj {
	out := jsonObj{}
	for _, o := range objs {
		for k, v := range o {
			out[k] = v
		}
	}
	return out
}

func mergeTheme(base, over jsonObj) jsonObj {
	out := spread(base, over)
	out["colors"] = spread(asObj(base["colors"]), asObj(over["colors"]))
	if truthy(over["palette"]) {
		out["palette"] = over["palette"]
	} else {
		out["palette"] = base["palette"]
	}
	out["font"] = spread(asObj(base["font"]), asObj(over["font"]))
	switch {
	case truthy(over["headingFont"]):
		out["headingFont"] = over["headingFont"]
	case truthy(base["headingFont"]):
		out["headingFont"] = base["headingFont"]
	default:
		out["headingFont"] = nil
	}
	return out
}

func resolveFrom(base, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(base, p)
}

// LoadTheme loads a built-in theme by name or a JSON theme file by path.
func LoadTheme(nameOrPath, accent string) (*Theme, error) {
	theme := readBuiltin(nameOrPath)
	baseDir := ""
	if theme == nil {
		p, _ := filepath.Abs(nameOrPath)
		raw, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				var names []string
				for _, t := range ListThemes() {
					names = append(names, t.Name)
				}
				return nil, fmt.Errorf("Unknown theme \"%s\". Built-in themes: %s. Or pass a path to a .json theme file.", nameOrPath, strings.Join(names, ", "))
			}
			return nil, err
		}
		var custom jsonObj
		if err := json.Unmarshal(raw, &custom); err != nil {
			return nil, fmt.Errorf("Theme %s is not valid JSON: %v", p, err)
		}
		baseDir = filepath.Dir(p)
		ext := "minimal"
		if truthy(custom["extends"]) {
			ext = fmt.Sprint(custom["extends"])
		}
		parent := readBuiltin(ext)
		if parent == nil {
			return nil, fmt.Errorf("Theme %s extends unknown theme \"%v\"", p, custom["extends"])
		}
		theme = mergeTheme(parent, custom)
	}
	if accent != "" {
		pal, _ := theme["palette"].([]any)
		theme = mergeTheme(theme, jsonObj{"colors": jsonObj{"accent": accent, "heroAccent": accent}})
		np := []any{accent}
		if len(pal) > 1 {
			np = append(np, pal[1:]...)
		}
		theme["palette"] = np
	}

	out := &Theme{Colors: map[string]string{}}
	colors := asObj(theme["colors"])
	keys := make([]string, 0, len(colors))
	for k := range colors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s, err := checkCSS(colors[k], "colors."+k)
		if err != nil {
			return nil, err
		}
		out.Colors[k] = s
	}
	pal, ok := theme["palette"].([]any)
	if !ok {
		return nil, fmt.Errorf("Invalid theme: palette must be a list of colours")
	}
	for i, v := range pal {
		s, err := checkCSS(v, fmt.Sprintf("palette[%d]", i))
		if err != nil {
			return nil, err
		}
		out.Palette = append(out.Palette, s)
	}
	radius := any("16px")
	if truthy(theme["radius"]) {
		radius = theme["radius"]
	}
	r, err := checkCSS(radius, "radius")
	if err != nil {
		return nil, err
	}
	out.Radius = r

	addFont := func(fv any, alias string) (string, error) {
		if !truthy(fv) {
			return "null", nil
		}
		f := asObj(fv)
		family, err := checkCSS(f["family"], alias+".family")
		if err != nil {
			return "", err
		}
		var src string
		if truthy(f["file"]) {
			if baseDir == "" {
				return "", fmt.Errorf("Built-in themes cannot reference font files")
			}
			if src, err = dataURL(resolveFrom(baseDir, fmt.Sprint(f["file"]))); err != nil {
				return "", err
			}
		} else if truthy(f["url"]) {
			src = fmt.Sprint(f["url"])
		}
		if src == "" {
			return family, nil
		}
		name := "gw-" + alias
		weight := "normal"
		if truthy(f["weight"]) {
			weight = fmt.Sprint(f["weight"])
		}
		out.FontFaces = append(out.FontFaces, FontFace{name, src, weight})
		return "'" + name + "', " + family, nil
	}
	if out.FontFamily, err = addFont(theme["font"], "body"); err != nil {
		return nil, err
	}
	if truthy(theme["headingFont"]) {
		if out.HeadingFamily, err = addFont(theme["headingFont"], "heading"); err != nil {
			return nil, err
		}
	} else {
		out.HeadingFamily = out.FontFamily
	}
	if truthy(theme["logo"]) {
		logo := fmt.Sprint(theme["logo"])
		if strings.HasPrefix(logo, "http:") || strings.HasPrefix(logo, "https:") || strings.HasPrefix(logo, "data:") {
			out.Logo = logo
		} else if baseDir == "" {
			return nil, fmt.Errorf("Built-in themes cannot reference logo files")
		} else if out.Logo, err = dataURL(resolveFrom(baseDir, logo)); err != nil {
			return nil, err
		}
	}
	return out, nil
}
