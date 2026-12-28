package templ

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// themesFS embeds named theme bundles. Each theme is a directory under themes/
// containing an optional theme.css and theme.js, which are appended after the
// renderer's DefaultCSS / DefaultJS to restyle a presentation without editing
// the core templates.
//
//go:embed themes
var themesFS embed.FS

// ThemeAssets returns the CSS and JS for a named theme bundle
// (themes/<name>/theme.css and themes/<name>/theme.js). ok is false when no
// such theme directory exists. A theme that is missing either file is still
// valid — the corresponding return string is simply empty.
func ThemeAssets(name string) (css string, js string, ok bool) {
	if name == "" {
		return "", "", false
	}
	dir := "themes/" + name
	if entries, err := fs.ReadDir(themesFS, dir); err != nil || len(entries) == 0 {
		return "", "", false
	}
	if b, err := themesFS.ReadFile(dir + "/theme.css"); err == nil {
		css = string(b)
	}
	if b, err := themesFS.ReadFile(dir + "/theme.js"); err == nil {
		js = string(b)
	}
	return css, js, true
}

// ThemeAssetsFromDir reads a theme bundle from a directory on disk, using the
// same layout as an embedded theme: an optional theme.css and theme.js. It lets
// a project keep its own theme outside this module. At least one of the two
// files must exist.
func ThemeAssetsFromDir(dir string) (css string, js string, err error) {
	found := false
	for _, f := range []struct {
		name string
		dst  *string
	}{{"theme.css", &css}, {"theme.js", &js}} {
		b, err := os.ReadFile(filepath.Join(dir, f.name)) //nolint:gosec // caller-supplied theme directory
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return "", "", fmt.Errorf("read theme file %s: %w", f.name, err)
		}
		*f.dst = string(b)
		found = true
	}
	if !found {
		return "", "", fmt.Errorf("theme directory %q has no theme.css or theme.js", dir)
	}
	return css, js, nil
}

// ThemeNames lists the available embedded theme names.
func ThemeNames() []string {
	names := []string{}
	entries, err := fs.ReadDir(themesFS, "themes")
	if err != nil {
		return names
	}
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}
