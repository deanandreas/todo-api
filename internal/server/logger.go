package server

import (
	"log/slog"
	"net/http"
	"time"
)

type request struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (rw *request) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.statusCode = code
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *request) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

func (s *Server) LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		interceptor := &request{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(interceptor, r)

		duration := time.Since(start)

		// Using structured logging
		slog.Info("completed request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", interceptor.statusCode,
			"duration", duration,
		)
	})
}
