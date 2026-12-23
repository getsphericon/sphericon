package analyticsstore

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
)

// Handler is the store's internal HTTP API behind the shared token: a Workspace's state and its
// tests answered as sorted Contact ids with the watermark; /healthz needs none.
func (s *Store) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET "+analyticsclient.SetsPath+"{id}", s.authorized(s.workspace))
	mux.HandleFunc("POST "+analyticsclient.SetsPath+"{id}"+analyticsclient.SetsSuffix, s.authorized(s.sets))
	return mux
}

func (s *Store) authorized(next http.HandlerFunc) http.HandlerFunc {
	want := []byte("Bearer " + s.cfg.Token)
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func refuse(w http.ResponseWriter, code int, state analyticsclient.State) {
	writeJSON(w, code, map[string]string{"state": string(state)})
}

// workspaceID is the Workspace the route names; a route that names none is answered here.
func workspaceID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	ws, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad Workspace id", http.StatusBadRequest)
		return 0, false
	}
	return ws, true
}

func (s *Store) workspace(w http.ResponseWriter, r *http.Request) {
	ws, ok := workspaceID(w, r)
	if !ok {
		return
	}
	m, loaded, ready := s.state(ws)
	body := map[string]any{"state": analyticsclient.Loading}
	switch {
	case !ready:
		body["state"] = analyticsclient.Standby
	case loaded:
		body = map[string]any{"state": "loaded", "horizon": m.Horizon, "readAt": m.ReadAt.UTC().Format(time.RFC3339Nano)}
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Store) sets(w http.ResponseWriter, r *http.Request) {
	ws, ok := workspaceID(w, r)
	if !ok {
		return
	}
	var tests []condition.SetTest
	if err := json.NewDecoder(r.Body).Decode(&tests); err != nil {
		http.Error(w, "bad tests", http.StatusBadRequest)
		return
	}
	m, loaded, ready := s.state(ws)
	switch {
	case !ready:
		refuse(w, http.StatusServiceUnavailable, analyticsclient.Standby)
		return
	case !loaded:
		refuse(w, http.StatusConflict, analyticsclient.Loading)
		return
	}
	lease, err := s.files.read(r.Context(), ws)
	if err != nil {
		if errors.Is(err, errNotReady) {
			// The file cannot be read as it is: the writer rebuilds it, and Postgres answers meanwhile.
			refuse(w, http.StatusConflict, analyticsclient.Loading)
			return
		}
		slog.ErrorContext(r.Context(), "analytics store: lease the file", "workspace", ws, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer lease.release()
	contacts := sync.OnceValues(func() ([]int64, error) { return s.contacts(r.Context(), ws) })
	sets := make([][]int64, len(tests))
	for i, t := range tests {
		if sets[i], err = s.answer(r.Context(), ws, t, contacts); err != nil {
			if errors.Is(err, errUnsupported) {
				refuse(w, http.StatusUnprocessableEntity, analyticsclient.Unsupported)
				return
			}
			slog.ErrorContext(r.Context(), "analytics store: answer a test", "workspace", ws, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	body, err := analyticsclient.EncodeAnswer(analyticsclient.Answer{Sets: sets, Horizon: m.Horizon, ReadAt: m.ReadAt})
	if err != nil {
		slog.ErrorContext(r.Context(), "analytics store: encode the answer", "workspace", ws, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", analyticsclient.AnswerType)
	_, _ = w.Write(body)
}
