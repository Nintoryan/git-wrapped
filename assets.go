// Package gitwrapped holds the files shared by the Node.js and the native (Go) builds:
// slide CSS, the in-page script, built-in themes and the package version.
package gitwrapped

import (
	"embed"
	"encoding/json"
)

//go:embed src/render/assets/styles.css
var Styles string

//go:embed src/render/assets/client.js
var ClientJS string

// Themes holds the built-in themes under src/themes/*.json.
//
//go:embed src/themes/*.json
var Themes embed.FS

//go:embed package.json
var packageJSON []byte

// Version is the version from package.json, so both builds always agree.
var Version = func() string {
	var p struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(packageJSON, &p); err != nil || p.Version == "" {
		return "0.0.0"
	}
	return p.Version
}()
