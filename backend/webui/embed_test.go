package webui

import (
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedDistContainsIndexAndAssets(t *testing.T) {
	distFS, err := DistFS()
	if err != nil {
		t.Fatalf("DistFS failed: %v", err)
	}

	indexBytes, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		t.Fatalf("failed to read embedded index.html: %v", err)
	}
	if !strings.Contains(string(indexBytes), "<div id=\"root\">") {
		t.Fatalf("embedded index.html does not look like the built React SPA")
	}

	entries, err := fs.ReadDir(distFS, "assets")
	if err != nil {
		t.Fatalf("failed to read embedded assets dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("expected non-empty embedded assets directory")
	}
}
