package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// maxClientRequestID is the most of a client's X-Request-ID a log line holds.
const maxClientRequestID = 128

// accessLog writes one line per finished request: method, path (logging.RedactedPath, so a credential in
// it is redacted), status, response bytes and duration, under the request id, and the client's own
// X-Request-ID, cut to maxClientRequestID bytes, when it sent one. The query string, other headers,
// body and client address are not logged. It sits outside the timeout and the limiter,
// so a 429, a 413 and a 504 are recorded with the status the client got.
//
// A 5xx is an error, unless the client hung up before the answer: its request's context is canceled
// then (a request that ran out of time has passed its deadline instead). A 4xx is the answer the
// request called for (a wrong password, a visitor who is not signed in), so it is logged at the
// level of a success: info, or debug on a public endpoint that a page or a mailbox calls constantly
// (the open pixel, the tracker, collect). The probes are not logged at all.
func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if SurfaceOf(r.URL.Path) == SurfaceProbe {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		attrs := []any{
			"method", r.Method,
			"path", logging.RedactedPath(r.URL.Path),
			"status", status,
			"bytes", ww.BytesWritten(),
			"duration_ms", time.Since(start).Milliseconds(),
		}
		if client := r.Header.Get("X-Request-ID"); client != "" {
			attrs = append(attrs, "client_request_id", client[:min(len(client), maxClientRequestID)])
		}
		slog.Log(r.Context(), accessLevel(r.Context(), r.URL.Path, status), "request", attrs...)
	})
}

func accessLevel(ctx context.Context, path string, status int) slog.Level {
	hungUp := errors.Is(ctx.Err(), context.Canceled)
	if status >= http.StatusInternalServerError && !hungUp {
		return slog.LevelError
	}
	switch SurfaceOf(path) {
	case SurfaceForms, SurfaceTracker, SurfaceCollect:
		return slog.LevelDebug
	case SurfaceLinks:
		// Of the links, only the open pixel is called constantly.
		if strings.HasPrefix(path, paths.LinkOpen) {
			return slog.LevelDebug
		}
	case SurfaceSite, SurfaceStaff, SurfaceExternal, SurfaceService, SurfaceHooks, SurfaceSources, SurfaceMCP,
		SurfaceOAuth, SurfaceMedia, SurfaceProbe, SurfaceTLSAsk, SurfaceApp:
		// The level of a success, below; accessLog writes no line for a probe.
	}
	return slog.LevelInfo
}
