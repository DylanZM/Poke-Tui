package tui

import (
	"os"
	"path/filepath"
	"testing"
)

func projectRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if !hasColorscripts(root) {
		t.Skip("colorscripts not found next to repo root")
	}
	return root
}

func TestFilterSpeciesFindsPokemon(t *testing.T) {
	root := projectRoot(t)
	all := []listItem{
		{ID: 1, Name: "bulbasaur"},
		{ID: 10000, Name: "gmax-cinderace"},
	}
	species := map[string]bool{"bulbasaur": true}
	got := filterSpecies(all, species, root)
	if len(got) != 1 || got[0].Name != "bulbasaur" {
		t.Fatalf("expected [bulbasaur], got %v", got)
	}
}

func TestLoadSpriteRegularAndShinyFallback(t *testing.T) {
	root := projectRoot(t)
	if s, err := loadSpriteFromDisk("bulbasaur", false, root); err != nil || s == "" {
		t.Fatalf("regular sprite load failed: err=%v len=%d", err, len(s))
	}
	if s, err := loadSpriteFromDisk("bulbasaur", true, root); err != nil || s == "" {
		t.Fatalf("shiny sprite load failed: err=%v len=%d", err, len(s))
	}

	tmp := t.TempDir()
	reg := filepath.Join(tmp, "colorscripts", "small", "regular")
	if err := os.MkdirAll(reg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reg, "fakemon"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := loadSpriteFromDisk("fakemon", true, tmp)
	if err != nil || s != "x" {
		t.Fatalf("shiny->regular fallback failed: err=%v s=%q", err, s)
	}
}

func TestResolveDataDirPrefersColorscripts(t *testing.T) {
	root := projectRoot(t)
	t.Setenv("POKETUI_DATA", "")

	bad := filepath.Join(t.TempDir(), "nope")
	t.Setenv("POKETUI_DATA", bad)
	if d := resolveDataDir(); d == bad {
		t.Fatalf("resolveDataDir returned invalid POKETUI_DATA dir %q", d)
	}

	valid := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(filepath.Join(valid, "colorscripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POKETUI_DATA", valid)
	if d := resolveDataDir(); d != valid {
		t.Fatalf("expected %q, got %q", valid, d)
	}
	_ = root
}
