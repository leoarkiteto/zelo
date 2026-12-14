package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// countingWriter counts WriteHeader calls reaching the underlying writer.
type countingWriter struct {
	http.ResponseWriter
	calls  int
	codes  []int
	flushs int
}

func (c *countingWriter) WriteHeader(code int) {
	c.calls++
	c.codes = append(c.codes, code)
	c.ResponseWriter.WriteHeader(code)
}

func (c *countingWriter) Flush() { c.flushs++ }

// statusCapture is a slog handler recording the "status" attribute.
type statusCapture struct{ status int }

func (s *statusCapture) Enabled(context.Context, slog.Level) bool { return true }
func (s *statusCapture) Handle(_ context.Context, r slog.Record) error {
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "status" {
			s.status = int(a.Value.Int64())
		}
		return true
	})
	return nil
}
func (s *statusCapture) WithAttrs([]slog.Attr) slog.Handler { return s }
func (s *statusCapture) WithGroup(string) slog.Handler      { return s }

func serve(h http.HandlerFunc) (*countingWriter, *statusCapture) {
	cap := &statusCapture{}
	cw := &countingWriter{ResponseWriter: httptest.NewRecorder()}
	Logging(slog.New(cap))(h).ServeHTTP(cw, httptest.NewRequest(http.MethodGet, "/x", nil))
	return cw, cap
}

func TestLoggingDoubleWriteHeaderLogsFirstAndForwardsOnce(t *testing.T) {
	cw, cap := serve(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.WriteHeader(http.StatusInternalServerError)
	})
	if cap.status != http.StatusUnprocessableEntity {
		t.Errorf("logged status = %d, want 422", cap.status)
	}
	if cw.calls != 1 || cw.codes[0] != http.StatusUnprocessableEntity {
		t.Errorf("underlying WriteHeader calls = %v, want [422]", cw.codes)
	}
}

func TestLoggingWriteOnlyLogs200(t *testing.T) {
	cw, cap := serve(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
		w.WriteHeader(http.StatusInternalServerError) // too late, must be dropped
	})
	if cap.status != http.StatusOK {
		t.Errorf("logged status = %d, want 200", cap.status)
	}
	if cw.calls != 0 {
		t.Errorf("late WriteHeader reached underlying writer: %v", cw.codes)
	}
}

func TestLoggingNoWriteLogs200(t *testing.T) {
	_, cap := serve(func(http.ResponseWriter, *http.Request) {})
	if cap.status != http.StatusOK {
		t.Errorf("logged status = %d, want 200", cap.status)
	}
}

func TestStatusWriterHeaderWritten(t *testing.T) {
	hw := func(w http.ResponseWriter) bool {
		r, ok := w.(interface{ HeaderWritten() bool })
		if !ok {
			t.Fatal("statusWriter does not expose HeaderWritten() bool")
		}
		return r.HeaderWritten()
	}
	sw := &statusWriter{ResponseWriter: httptest.NewRecorder()}
	if hw(sw) {
		t.Error("HeaderWritten before any write")
	}
	sw.WriteHeader(http.StatusTeapot)
	if !hw(sw) {
		t.Error("HeaderWritten false after WriteHeader")
	}
	sw2 := &statusWriter{ResponseWriter: httptest.NewRecorder()}
	_, _ = sw2.Write([]byte("x"))
	if !hw(sw2) {
		t.Error("HeaderWritten false after Write")
	}
}

func TestStatusWriterUnwrap(t *testing.T) {
	cw := &countingWriter{ResponseWriter: httptest.NewRecorder()}
	sw := &statusWriter{ResponseWriter: cw}
	u, ok := any(sw).(interface{ Unwrap() http.ResponseWriter })
	if !ok {
		t.Fatal("statusWriter does not expose Unwrap() http.ResponseWriter")
	}
	if u.Unwrap() != http.ResponseWriter(cw) {
		t.Fatal("Unwrap did not return the underlying writer")
	}
	if err := http.NewResponseController(sw).Flush(); err != nil {
		t.Fatalf("Flush via ResponseController: %v", err)
	}
	if cw.flushs != 1 {
		t.Errorf("flush calls = %d, want 1", cw.flushs)
	}
}
