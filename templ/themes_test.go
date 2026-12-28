package templ

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestThemeAssets_Stage(t *testing.T) {
	if !slices.Contains(ThemeNames(), "stage") {
		t.Fatalf("ThemeNames() = %v, want it to include stage", ThemeNames())
	}
	css, js, ok := ThemeAssets("stage")
	if !ok {
		t.Fatal("ThemeAssets(stage) not found")
	}
	if !strings.Contains(css, "--scale") || !strings.Contains(js, "--scale") {
		t.Error("stage theme should set and consume --scale")
	}
}

func TestThemeAssets_Unknown(t *testing.T) {
	for _, name := range []string{"", "does-not-exist"} {
		if _, _, ok := ThemeAssets(name); ok {
			t.Errorf("ThemeAssets(%q) ok = true, want false", name)
		}
	}
}

func TestThemeAssetsFromDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "theme.css"), []byte(".x{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	css, js, err := ThemeAssetsFromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if css != ".x{}" || js != "" {
		t.Errorf("got css=%q js=%q, want css=.x{} and empty js", css, js)
	}
}

func TestThemeAssetsFromDir_Empty(t *testing.T) {
	if _, _, err := ThemeAssetsFromDir(t.TempDir()); err == nil {
		t.Error("expected error for a directory with no theme files")
	}
}
