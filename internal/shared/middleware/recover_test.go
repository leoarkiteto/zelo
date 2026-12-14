package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// panicCapture is a slog handler recording whether a panic was logged.
type panicCapture struct{ panics int }

func (p *panicCapture) Enabled(context.Context, slog.Level) bool { return true }
func (p *panicCapture) Handle(_ context.Context, r slog.Record) error {
	if r.Message == "panic recovered" {
		p.panics++
	}
	return nil
}
func (p *panicCapture) WithAttrs([]slog.Attr) slog.Handler { return p }
func (p *panicCapture) WithGroup(string) slog.Handler      { return p }

// serveRecovered runs h behind Logging(Recover(h)), the order cmd/web uses.
func serveRecovered(h http.HandlerFunc) (*countingWriter, *httptest.ResponseRecorder, *panicCapture) {
	logs := &panicCapture{}
	logger := slog.New(logs)
	rec := httptest.NewRecorder()
	cw := &countingWriter{ResponseWriter: rec}
	Logging(logger)(Recover(logger)(h)).ServeHTTP(cw, httptest.NewRequest(http.MethodGet, "/x", nil))
	return cw, rec, logs
}

func TestRecoverAfterWriteDoesNotWriteAgain(t *testing.T) {
	cw, rec, logs := serveRecovered(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("partial page"))
		panic("boom")
	})
	if cw.calls != 1 || cw.codes[0] != http.StatusOK {
		t.Errorf("underlying WriteHeader calls = %v, want [200]", cw.codes)
	}
	if body := rec.Body.String(); body != "partial page" {
		t.Errorf("body = %q, want the partial page with nothing appended", body)
	}
	if logs.panics != 1 {
		t.Errorf("panic logged %d times, want 1", logs.panics)
	}
}

func TestRecoverBeforeWriteSends500(t *testing.T) {
	cw, rec, logs := serveRecovered(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	if cw.calls != 1 || cw.codes[0] != http.StatusInternalServerError {
		t.Errorf("underlying WriteHeader calls = %v, want [500]", cw.codes)
	}
	if !strings.Contains(rec.Body.String(), "Internal Server Error") {
		t.Errorf("body = %q, want Internal Server Error", rec.Body.String())
	}
	if logs.panics != 1 {
		t.Errorf("panic logged %d times, want 1", logs.panics)
	}
}
