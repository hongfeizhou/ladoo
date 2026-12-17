package module

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDeclarativeDir(t *testing.T) {
	root := t.TempDir()
	addonDir := filepath.Join(root, "cms_demo")
	if err := os.MkdirAll(addonDir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{
		"manifest": {
			"name": "cms_demo",
			"title": "CMS Demo",
			"version": "1.0.0",
			"tags": ["cms", "web"],
			"depends": ["base"]
		},
		"models": [
			{
				"name": "cms.page",
				"description": "CMS Page",
				"fields": [{"name": "name", "label": "Title", "type": "char", "store": true}]
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(addonDir, "manifest.json"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadDeclarativeDir(root)
	if err != nil {
		t.Fatalf("LoadDeclarativeDir failed: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("expected 1 addon, got %d", len(loaded))
	}
	m := loaded[0].Manifest()
	if m.Name != "cms_demo" || m.Source != "community" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if len(loaded[0].Models()) != 1 || loaded[0].Models()[0].TableName != "cms_page" {
		t.Fatalf("expected auto table name cms_page, got %+v", loaded[0].Models())
	}
}
