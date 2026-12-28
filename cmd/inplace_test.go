package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func readHashes(t *testing.T, dir string) map[string]map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, tileHashesFile))
	if err != nil {
		t.Fatal(err)
	}
	var hashes map[string]map[string]string
	if err := json.Unmarshal(raw, &hashes); err != nil {
		t.Fatal(err)
	}
	return hashes
}

func TestMergeInPlace(t *testing.T) {
	staging := filepath.Join(t.TempDir(), stagingDir)
	dst := filepath.Join(filepath.Dir(staging), inplaceDir)

	writeFiles(t, staging, map[string]string{
		"mapshot.json":           "first",
		"s1zoom_0/tile_0_0.jpg":  "same",
		"s1zoom_0/tile_-1_0.jpg": "before",
		"s1zoom_0/tile_5_5.jpg":  "gone",
		"s2zoom_0/tile_0_0.jpg":  "gone surface",
	})
	if _, err := mergeInPlace(staging, dst); err != nil {
		t.Fatal(err)
	}
	first := readHashes(t, dst)
	same := filepath.Join(dst, "s1zoom_0", "tile_0_0.jpg")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(same, old, old); err != nil {
		t.Fatal(err)
	}

	writeFiles(t, staging, map[string]string{
		"mapshot.json":           "second",
		"s1zoom_0/tile_0_0.jpg":  "same",
		"s1zoom_0/tile_-1_0.jpg": "after",
	})
	stats, err := mergeInPlace(staging, dst)
	if err != nil {
		t.Fatal(err)
	}
	if want := (mergeStats{unchanged: 1, written: 1, removed: 2}); stats != want {
		t.Errorf("got %+v, want %+v", stats, want)
	}

	if info, err := os.Stat(same); err != nil || !info.ModTime().Equal(old) {
		t.Errorf("unchanged tile was touched: %v, %v", info, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dst, "s1zoom_0", "tile_-1_0.jpg")); string(got) != "after" {
		t.Errorf("changed tile has content %q", got)
	}
	second := readHashes(t, dst)
	if first["s1zoom_0"]["0_0"] != second["s1zoom_0"]["0_0"] {
		t.Error("hash of the unchanged tile changed")
	}
	if first["s1zoom_0"]["-1_0"] == second["s1zoom_0"]["-1_0"] {
		t.Error("hash of the changed tile did not change")
	}
}

func TestMergeInPlaceKeepsPreviousRenderIfEmpty(t *testing.T) {
	staging := filepath.Join(t.TempDir(), stagingDir)
	dst := filepath.Join(filepath.Dir(staging), inplaceDir)
	writeFiles(t, staging, map[string]string{"mapshot.json": "empty"})
	writeFiles(t, dst, map[string]string{"s1zoom_0/tile_0_0.jpg": "previous"})

	if _, err := mergeInPlace(staging, dst); err == nil {
		t.Error("expected an error")
	}
	if _, err := os.Stat(filepath.Join(dst, "s1zoom_0", "tile_0_0.jpg")); err != nil {
		t.Error(err)
	}
}
