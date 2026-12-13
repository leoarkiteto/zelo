// Package assets returns cache-busted URLs for files served under /static/.
//
// URL appends "?v=<hash>", where hash is the first 12 hex characters of the
// SHA-256 of the file content. The file is stat'ed on every call so that a
// rebuild while the server runs (for example `make tailwind` during
// `make dev`) is picked up without a restart; the content is only re-read
// and re-hashed when the modification time or size changes.
package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const prefix = "/static/"

type entry struct {
	modTime time.Time
	size    int64
	hash    string
}

var (
	mu    sync.Mutex
	dir   string
	cache = map[string]entry{}

	// readFile is a seam so tests can count reads.
	readFile = os.ReadFile
)

// Configure sets the directory that /static/ maps to and resets the cache.
// An empty dir disables hashing.
func Configure(d string) {
	mu.Lock()
	defer mu.Unlock()
	dir = d
	cache = map[string]entry{}
}

// URL returns path with a ?v=<hash> query. It returns path unchanged when the
// helper is not configured, the path is not under /static/ or contains "..",
// or the file is missing or unreadable.
func URL(path string) string {
	if !strings.HasPrefix(path, prefix) || strings.Contains(path, "..") {
		return path
	}
	mu.Lock()
	defer mu.Unlock()
	if dir == "" {
		return path
	}
	file := filepath.Join(dir, strings.TrimPrefix(path, prefix))
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() {
		return path
	}
	if e, ok := cache[path]; ok && e.size == info.Size() && e.modTime.Equal(info.ModTime()) {
		return path + "?v=" + e.hash
	}
	data, err := readFile(file)
	if err != nil {
		return path
	}
	sum := sha256.Sum256(data)
	e := entry{modTime: info.ModTime(), size: info.Size(), hash: hex.EncodeToString(sum[:])[:12]}
	cache[path] = e
	return path + "?v=" + e.hash
}
