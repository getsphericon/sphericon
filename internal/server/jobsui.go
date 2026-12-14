package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"riverqueue.com/riverui"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	apistaff "github.com/getsphericon/sphericon/internal/api/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// JobsUI serves the embedded River UI with a Staff-safe job summary.
type JobsUI struct {
	handler *riverui.Handler
}

// NewJobsUI builds the job queue's UI (River UI) under paths.StaffJobs, over the job queue's
// pool through an insert-only river client of its own: lists, retry, cancel, delete and queue
// pause. Its pages and assets are embedded in the binary. It must be started (Start) before it
// serves, and NewStaffAPI checks the Staff session and permission on every request.
func NewJobsUI(db *sql.DB) (*JobsUI, error) {
	client, err := river.NewClient(riverdatabasesql.New(db), &river.Config{})
	if err != nil {
		return nil, err
	}
	handler, err := riverui.NewHandler(&riverui.HandlerOpts{
		Endpoints:                riverui.NewEndpoints(client, nil),
		JobListHideArgsByDefault: true,
		Logger:                   slog.Default(),
		Prefix:                   paths.StaffJobs,
	})
	if err != nil {
		return nil, err
	}
	return &JobsUI{handler: handler}, nil
}

// Start starts River UI's background queries.
func (h *JobsUI) Start(ctx context.Context) error { return h.handler.Start(ctx) }

// riverJobSummary is the allowlist for the embedded River UI's job reads. River's arguments,
// errors and metadata can contain Workspace data even when the UI hides them by default.
type riverJobSummary struct {
	ID          int64      `json:"id"`
	Attempt     int        `json:"attempt"`
	AttemptedAt *time.Time `json:"attempted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	FinalizedAt *time.Time `json:"finalized_at"`
	Kind        string     `json:"kind"`
	MaxAttempts int        `json:"max_attempts"`
	Priority    int        `json:"priority"`
	Queue       string     `json:"queue"`
	ScheduledAt time.Time  `json:"scheduled_at"`
	State       string     `json:"state"`
}

func (j riverJobSummary) MarshalJSON() ([]byte, error) {
	type summary riverJobSummary
	// The embedded client expects these fields even when the values are hidden.
	return json.Marshal(struct {
		summary

		Args        string   `json:"args"`
		AttemptedBy []string `json:"attempted_by"`
		Tags        []string `json:"tags"`
		Errors      []string `json:"errors"`
		Metadata    struct{} `json:"metadata"`
	}{summary: summary(j), Args: "{}", AttemptedBy: []string{}, Tags: []string{}, Errors: []string{}})
}

func (h *JobsUI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const jobsPath = paths.StaffJobs + "/api/jobs"
	path := r.URL.Path
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || (path != jobsPath && !strings.HasPrefix(path, jobsPath+"/")) {
		h.handler.ServeHTTP(w, r)
		return
	}

	req := r.Clone(r.Context())
	req.Method = http.MethodGet
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		// Do not disclose upstream error bodies that can include database details.
		problem.WriteDetail(r.Context(), w, rec.Code, "Could not read the job queue.")
		return
	}

	var summary any
	if path == jobsPath {
		summary = new(struct {
			Data []riverJobSummary `json:"data"`
		})
	} else {
		summary = new(riverJobSummary)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), summary); err != nil {
		problem.WriteDetail(r.Context(), w, http.StatusBadGateway, "Could not read the job queue.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodHead {
		return
	}
	if err := json.NewEncoder(w).Encode(summary); err != nil {
		slog.ErrorContext(r.Context(), "write Staff job queue summary", "error", err)
	}
}

func staffJobPage(ui http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, paths.StaffJobs)
		// River UI has no per-permission controls. Staff with partial grants use the
		// console page, which reads the same queue and renders their granted actions.
		if path != "/api" && !strings.HasPrefix(path, "/api/") && !canUseRiverUI(r) {
			http.Redirect(w, r, pagelinks.ConsoleJobs().String(), http.StatusSeeOther)
			return
		}
		ui.ServeHTTP(w, r)
	})
}

func canUseRiverUI(r *http.Request) bool {
	member := auth.StaffMember(r.Context())
	return staffmembers.RequirePermission(member, staffpermission.JobsRetry) == nil &&
		staffmembers.RequirePermission(member, staffpermission.JobsCancel) == nil &&
		staffmembers.RequirePermission(member, staffpermission.JobsDelete) == nil &&
		staffmembers.RequirePermission(member, staffpermission.QueuesWrite) == nil
}

func requireJobsPermission(permission staffpermission.Permission, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if checkJobsPermission(w, r, permission) {
			next.ServeHTTP(w, r)
		}
	})
}

func checkJobsPermission(w http.ResponseWriter, r *http.Request, permission staffpermission.Permission) bool {
	if err := staffmembers.RequirePermission(auth.StaffMember(r.Context()), permission); err != nil {
		problem.ErrorHandler(r.Context(), w, r, err)
		return false
	}
	return true
}

func staffJobsHandler(sessions *staffmembers.Sessions, ui http.Handler) http.Handler {
	mux := http.NewServeMux()

	// River UI owns these routes. Only its known write routes may reach River.
	mux.Handle("POST "+paths.StaffJobs+"/api/jobs/retry", requireJobsPermission(staffpermission.JobsRetry, ui))
	mux.Handle("POST "+paths.StaffJobs+"/api/jobs/cancel", requireJobsPermission(staffpermission.JobsCancel, ui))
	mux.Handle("POST "+paths.StaffJobs+"/api/jobs/delete", requireJobsPermission(staffpermission.JobsDelete, ui))
	mux.Handle("PUT "+paths.StaffJobs+"/api/queues/{name}/pause", requireJobsPermission(staffpermission.QueuesWrite, ui))
	mux.Handle("PUT "+paths.StaffJobs+"/api/queues/{name}/resume", requireJobsPermission(staffpermission.QueuesWrite, ui))
	mux.Handle("PATCH "+paths.StaffJobs+"/api/queues/{name}", requireJobsPermission(staffpermission.QueuesWrite, ui))

	mux.Handle("GET "+paths.StaffJobs, staffJobPage(ui))
	mux.Handle("GET "+paths.StaffJobsRoot, staffJobPage(ui))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		problem.WriteDetail(r.Context(), w, http.StatusForbidden, "this job queue operation is not granted")
	})
	// Mutations can expose job and queue data in their responses, so access to the
	// surface also requires the reading grant.
	guard := apistaff.RequireSession(sessions, requireJobsPermission(staffpermission.JobsRead, mux))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		guard.ServeHTTP(w, r)
	})
}
