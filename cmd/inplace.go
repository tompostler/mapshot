package cmd

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

// Names used by in-place renders; see docs/inplace-render.md.
const (
	// stagingDir is where Factorio writes the render.
	stagingDir = "d-staging"
	// inplaceDir is the directory being updated from the staging one.
	inplaceDir = "d-latest"
	// tileHashesFile gives the viewer the content hash of each tile.
	tileHashesFile = "tiles.json"

	// mergeWorkers is how many tiles are merged at once.
	// Opening files that were just written is slow on Windows, as each gets scanned by the antivirus.
	mergeWorkers = 16
)

type mergeStats struct {
	unchanged, written, removed int
}

// tileKey extracts "<x>_<y>" from a tile filename.
func tileKey(name string) (string, bool) {
	key, isTile := strings.CutPrefix(name, "tile_")
	key, isJPG := strings.CutSuffix(key, ".jpg")
	return key, isTile && isJPG
}

// mergedTile is the outcome of merging a single tile.
type mergedTile struct {
	key, hash string
	unchanged bool
}

// mergeTile replaces dstFile with srcFile if their contents differ.
func mergeTile(srcFile, dstFile string) (hash string, unchanged bool, err error) {
	content, err := os.ReadFile(srcFile)
	if err != nil {
		return "", false, err
	}
	sum := sha256.Sum256(content)
	hash = hex.EncodeToString(sum[:4])
	if old, err := os.ReadFile(dstFile); err == nil && bytes.Equal(old, content) {
		return hash, true, nil
	}
	return hash, false, os.Rename(srcFile, dstFile)
}

// mergeInPlace makes dst match the render in staging, then removes staging.
// Files of unchanged tiles are not touched, so that tools comparing modification times skip them.
func mergeInPlace(staging, dst string) (mergeStats, error) {
	var stats mergeStats

	// List all tiles upfront, to know how many there are.
	layerTiles := map[string][]os.DirEntry{}
	total := 0
	layers, err := os.ReadDir(staging)
	if err != nil {
		return stats, err
	}
	for _, layer := range layers {
		if !layer.IsDir() {
			continue
		}
		tiles, err := os.ReadDir(filepath.Join(staging, layer.Name()))
		if err != nil {
			return stats, err
		}
		layerTiles[layer.Name()] = tiles
		total += len(tiles)
	}

	fmt.Printf("Comparing %d tiles with the previous render...\n", total)
	var compared atomic.Int64
	defer reportProgress(func() {
		fmt.Printf("Compared %d of %d tiles\n", compared.Load(), total)
	})()

	// Content hashes, by layer directory and then by tile key.
	hashes := map[string]map[string]string{}
	for layer, tiles := range layerTiles {
		if err := os.MkdirAll(filepath.Join(dst, layer), 0755); err != nil {
			return stats, err
		}

		// Each worker only writes to its own entry.
		merged := make([]mergedTile, len(tiles))
		var grp errgroup.Group
		grp.SetLimit(mergeWorkers)
		for i, tile := range tiles {
			key, ok := tileKey(tile.Name())
			if !ok {
				continue
			}
			grp.Go(func() error {
				hash, unchanged, err := mergeTile(filepath.Join(staging, layer, tile.Name()), filepath.Join(dst, layer, tile.Name()))
				compared.Add(1)
				merged[i] = mergedTile{key: key, hash: hash, unchanged: unchanged}
				return err
			})
		}
		if err := grp.Wait(); err != nil {
			return stats, err
		}

		layerHashes := map[string]string{}
		for _, tile := range merged {
			if tile.key == "" {
				continue
			}
			layerHashes[tile.key] = tile.hash
			if tile.unchanged {
				stats.unchanged++
			} else {
				stats.written++
			}
		}
		if len(layerHashes) > 0 {
			hashes[layer] = layerHashes
		}
	}
	if len(hashes) == 0 {
		// Do not wipe the previous render because this one failed.
		return stats, errors.New("the render has no tiles")
	}

	raw, err := json.Marshal(hashes)
	if err != nil {
		return stats, err
	}
	if err := os.WriteFile(filepath.Join(dst, tileHashesFile), raw, 0644); err != nil {
		return stats, err
	}
	if err := os.Rename(filepath.Join(staging, "mapshot.json"), filepath.Join(dst, "mapshot.json")); err != nil {
		return stats, err
	}

	if stats.removed, err = removeStaleTiles(dst, hashes); err != nil {
		return stats, err
	}
	if err := os.RemoveAll(staging); err != nil {
		return stats, fmt.Errorf("unable to remove staging directory: %w", err)
	}
	return stats, nil
}

// removeStaleTiles removes the tiles which are not listed in hashes.
func removeStaleTiles(dst string, hashes map[string]map[string]string) (int, error) {
	removed := 0
	layers, err := os.ReadDir(dst)
	if err != nil {
		return removed, err
	}
	for _, layer := range layers {
		if !layer.IsDir() {
			continue
		}
		layerDir := filepath.Join(dst, layer.Name())
		tiles, err := os.ReadDir(layerDir)
		if err != nil {
			return removed, err
		}
		for _, tile := range tiles {
			key, ok := tileKey(tile.Name())
			if !ok || hashes[layer.Name()][key] != "" {
				continue
			}
			if err := os.Remove(filepath.Join(layerDir, tile.Name())); err != nil {
				return removed, err
			}
			removed++
		}
		if hashes[layer.Name()] == nil {
			// Fails if anything else is in there, in which case it is not ours to remove.
			_ = os.Remove(layerDir)
		}
	}
	return removed, nil
}
