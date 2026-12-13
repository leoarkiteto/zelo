package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func setup(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	Configure(d)
	t.Cleanup(func() {
		readFile = os.ReadFile
		Configure("")
	})
	return d
}

func write(t *testing.T, d, name, content string, mt time.Time) {
	t.Helper()
	p := filepath.Join(d, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mt, mt); err != nil {
		t.Fatal(err)
	}
}

func hash12(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:12]
}

func TestURLAppendsContentHash(t *testing.T) {
	d := setup(t)
	write(t, d, "css/output.css", "body{}", time.Now())
	want := "/static/css/output.css?v=" + hash12("body{}")
	if got := URL("/static/css/output.css"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestURLFollowsChangesAndSkipsRereads(t *testing.T) {
	d := setup(t)
	reads := 0
	readFile = func(p string) ([]byte, error) { reads++; return os.ReadFile(p) }
	t0 := time.Now().Add(-time.Hour)
	write(t, d, "js/app.js", "one", t0)

	first := URL("/static/js/app.js")
	URL("/static/js/app.js")
	if reads != 1 {
		t.Fatalf("expected 1 read for unchanged file, got %d", reads)
	}
	write(t, d, "js/app.js", "two!", t0.Add(time.Minute))
	second := URL("/static/js/app.js")
	if second == first || second != "/static/js/app.js?v="+hash12("two!") {
		t.Fatalf("hash did not follow file: %q -> %q", first, second)
	}
	if reads != 2 {
		t.Fatalf("expected 2 reads, got %d", reads)
	}
}

// A same-length rewrite (for example a hex colour swap after `make tailwind`)
// changes only the mtime, so detection must rely on it alone.
func TestURLDetectsSameSizeRewrite(t *testing.T) {
	d := setup(t)
	reads := 0
	readFile = func(p string) ([]byte, error) { reads++; return os.ReadFile(p) }
	t0 := time.Now().Add(-time.Hour)
	write(t, d, "js/app.js", "one", t0)

	first := URL("/static/js/app.js")
	if first != "/static/js/app.js?v="+hash12("one") {
		t.Fatalf("unexpected first URL %q", first)
	}
	write(t, d, "js/app.js", "two", t0.Add(time.Minute))
	got := URL("/static/js/app.js")
	if want := "/static/js/app.js?v=" + hash12("two"); got != want {
		t.Fatalf("same-size rewrite not detected: got %q want %q", got, want)
	}
	if reads != 2 {
		t.Fatalf("expected 2 reads, got %d", reads)
	}
}

// The inverse: an identical mtime with a different size must also be detected.
func TestURLDetectsSizeChangeWithSameMtime(t *testing.T) {
	d := setup(t)
	reads := 0
	readFile = func(p string) ([]byte, error) { reads++; return os.ReadFile(p) }
	t0 := time.Now().Add(-time.Hour)
	write(t, d, "js/app.js", "one", t0)

	URL("/static/js/app.js")
	write(t, d, "js/app.js", "three", t0)
	got := URL("/static/js/app.js")
	if want := "/static/js/app.js?v=" + hash12("three"); got != want {
		t.Fatalf("size change not detected: got %q want %q", got, want)
	}
	if reads != 2 {
		t.Fatalf("expected 2 reads, got %d", reads)
	}
}

func TestURLFallsBackUnchanged(t *testing.T) {
	Configure("")
	if got := URL("/static/a.css"); got != "/static/a.css" {
		t.Fatalf("unconfigured: %q", got)
	}
	d := setup(t)
	write(t, d, "a.css", "x", time.Now())
	for _, p := range []string{"/static/missing.css", "/static/", "/static/../a.css", "/other/a.css", "a.css"} {
		if got := URL(p); got != p {
			t.Fatalf("%q: got %q", p, got)
		}
	}
	// unreadable file
	readFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
	if got := URL("/static/a.css"); got != "/static/a.css" {
		t.Fatalf("unreadable: %q", got)
	}
}

func TestURLConcurrent(t *testing.T) {
	d := setup(t)
	write(t, d, "a.css", "x", time.Now())
	want := "/static/a.css?v=" + hash12("x")
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if got := URL("/static/a.css"); got != want {
					t.Errorf("got %q", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
