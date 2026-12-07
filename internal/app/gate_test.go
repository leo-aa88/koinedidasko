package app_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/app"
	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/content"
)

func TestUnreviewedContentIsRefusedInProduction(t *testing.T) {
	b, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	if b.Manifest.ReleaseStatus == "released" {
		t.Skip("the embedded bundle is released")
	}
	if err := app.CheckContent(b, appconfig.Config{Production: true}); err == nil || !strings.Contains(err.Error(), "editorial review") {
		t.Fatalf("a candidate bundle must not start in production: %v", err)
	}
	if err := app.CheckContent(b, appconfig.Config{Production: true, Staging: true}); err != nil {
		t.Fatalf("explicit staging should be allowed: %v", err)
	}
	if err := app.CheckContent(b, appconfig.Config{}); err != nil {
		t.Fatalf("development should be allowed: %v", err)
	}
	if err := app.CheckContent(b, appconfig.Config{ExpectedContentHash: "deadbeef"}); err == nil {
		t.Fatal("a content hash mismatch must be refused")
	}
	if err := app.CheckContent(b, appconfig.Config{ExpectedContentHash: b.Manifest.Hash}); err != nil {
		t.Fatal(err)
	}
}

func TestTamperedBundleDoesNotLoad(t *testing.T) {
	src := contentfs.Bundle()
	mem := fstest.MapFS{}
	_ = fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			raw, _ := fs.ReadFile(src, path)
			mem[path] = &fstest.MapFile{Data: raw}
		}
		return nil
	})
	if _, err := content.Load(mem); err != nil {
		t.Fatalf("an exact copy should load: %v", err)
	}
	orig := mem["lexemes.json"].Data
	mem["lexemes.json"] = &fstest.MapFile{Data: []byte(strings.Replace(string(orig), `"count": 241`, `"count": 999`, 1))}
	if _, err := content.Load(mem); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("an edited count must be detected: %v", err)
	}
	mem["lexemes.json"] = &fstest.MapFile{Data: []byte(strings.Replace(string(orig), `"glosses"`, `"glosses_x"`, 1))}
	if _, err := content.Load(mem); err == nil {
		t.Fatal("an unknown field must be rejected by strict decoding")
	}
}
