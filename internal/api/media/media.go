// Package media is the image route (ADR 0078), a driver beside the API surfaces (ADR 0111): it
// serves the pictures of the Workspaces' image libraries at `GET /media/{key}`, public and without a
// session, as a mail client loads them. A key is immutable, so the answer is cached for good; the
// stored type is sent with nosniff, so a file is only ever read as the picture it was stored as.
package media

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// New is the handler of `GET /media/{key}` (HEAD included). On a Workspace's own Tracking host
// (auth.HostWorkspace) it serves that Workspace's pictures only.
func New(library *images.Module, workspaceScopes *workspaces.Module) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(paths.MediaEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var (
			file images.File
			err  error
		)
		if host := auth.HostWorkspace(r.Context()); host != 0 {
			file, err = library.OpenOwn(r.Context(), workspaceScopes.LinkScope(host), key)
		} else {
			file, err = library.Open(r.Context(), key)
		}
		if errors.Is(err, images.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "serve image", "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		defer cleanup.Close(file.Body, "image")
		h := w.Header()
		h.Set("Content-Type", file.Type)
		h.Set("Content-Length", strconv.FormatInt(file.Size, 10))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
		if r.Method == http.MethodHead {
			return
		}
		_, err = io.Copy(w, file.Body)
		if err != nil {
			slog.WarnContext(r.Context(), "serve image", "err", err)
		}
	})
	return mux
}
