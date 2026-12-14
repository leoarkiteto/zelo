package middleware

import (
	"log/slog"
	"net/http"
)

// headerWrittenReporter is implemented by the Logging middleware's response
// writer (statusWriter). Recover runs inside Logging, so it receives one.
type headerWrittenReporter interface{ HeaderWritten() bool }

// Recover converts panics into 500 responses and logs the stack trace. When the
// handler had already started the response, the 500 is not sent: the status
// line is gone and http.Error would only append "Internal Server Error" to a
// partial body, so the panic is just logged.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", "panic", rec, "path", r.URL.Path)
					if hw, ok := w.(headerWrittenReporter); ok && hw.HeaderWritten() {
						return
					}
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
