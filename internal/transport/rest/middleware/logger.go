package middleware

import (
	"github.com/go-chi/chi/v5/middleware"
	"log/slog"
	"net/http"
	"time"
)

// Logger is a middleware that logs the start and end of each request, along
// with some useful data about what was requested, what the response status was,
// and how long it took to return.
func Logger(logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()

			defer func() {
				if ww.Status() >= 500 {
					logger.Error("Request completed with status code 500",
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.Int("status", ww.Status()),
						slog.Duration("latency", time.Since(start)),
						slog.Int("bytes", ww.BytesWritten()),
						slog.String("request_id", middleware.GetReqID(r.Context())),
					)
				} else {
					logger.Info("Request completed",
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.Int("status", ww.Status()),
						slog.Duration("latency", time.Since(start)),
						slog.Int("bytes", ww.BytesWritten()),
						slog.String("request_id", middleware.GetReqID(r.Context())),
					)
				}
			}()

			next.ServeHTTP(ww, r)
		}
		return http.HandlerFunc(fn)
	}
}
