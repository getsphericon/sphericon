package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/server"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The job queue's UI serves its embedded pages and its API from the binary.
func TestTheJobQueueUIServesItsPagesAndHidesArguments(t *testing.T) {
	ui, err := server.NewJobsUI(testhelper.Setup(t).SQLDB)
	require.NoError(t, err)
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	require.NoError(t, ui.Start(ctx))

	page := serve(t, ui, "/staff/jobs/")
	assert.Equal(t, http.StatusOK, page.Code)
	assert.Contains(t, page.Header().Get("Content-Type"), "text/html")

	features := serve(t, ui, "/staff/jobs/api/features")
	require.Equal(t, http.StatusOK, features.Code)
	var body struct {
		HideArgs bool `json:"job_list_hide_args_by_default"`
	}
	require.NoError(t, json.Unmarshal(features.Body.Bytes(), &body))
	assert.True(t, body.HideArgs)
}

func TestTheEmbeddedJobQueueDoesNotExposeWorkspacePayloads(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	workspace := jobkind.Workspace{WorkspaceID: fixtures.AcmeID}
	job := jobs.DeliverWebhookArgs{
		Workspace: workspace,
		Body:      []byte(`{"email":"private-contact@example.test"}`),
	}
	env.EnqueueJob(t, job)
	rows := env.JobRowsOf(t, job.Kind())
	require.NotEmpty(t, rows)
	id := testhelper.ID(rows[0].ID)

	ui, err := server.NewJobsUI(env.SQLDB)
	require.NoError(t, err)
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	require.NoError(t, ui.Start(ctx))

	list := serve(t, ui, "/staff/jobs/api/jobs?state=available&ids="+id)
	detail := serve(t, ui, "/staff/jobs/api/jobs/"+id)
	for _, response := range []*httptest.ResponseRecorder{list, detail} {
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.Contains(t, response.Body.String(), job.Kind())
		assert.Contains(t, response.Body.String(), `"args":"{}"`)
		assert.NotContains(t, response.Body.String(), "private-contact@example.test")
	}
}

// The proxy decodes River UI's job reads into an allowlist: a River UI upgrade that renames a
// field it keeps must fail here, and an argument, error or metadata value must never reach Staff.
func TestTheJobQueueProxyKeepsTheAllowlistedFieldsAndNothingElse(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	workspace := jobkind.Workspace{WorkspaceID: fixtures.AcmeID}
	job := jobs.DeliverWebhookArgs{
		Workspace: workspace,
		Body:      []byte(`{"email":"private-contact@example.test"}`),
	}
	env.EnqueueJob(t, job)
	rows := env.JobRowsOf(t, job.Kind())
	require.NotEmpty(t, rows)
	id := testhelper.ID(rows[0].ID)
	env.RecordJobFailure(t, rows[0].ID, "leaked-marker")

	ui, err := server.NewJobsUI(env.SQLDB)
	require.NoError(t, err)
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	require.NoError(t, ui.Start(ctx))

	list := serve(t, ui, "/staff/jobs/api/jobs?state=available&ids="+id)
	detail := serve(t, ui, "/staff/jobs/api/jobs/"+id)
	for name, response := range map[string]*httptest.ResponseRecorder{"list": list, "detail": detail} {
		require.Equal(t, http.StatusOK, response.Code, name+": "+response.Body.String())
		for _, leaked := range []string{
			"private-contact@example.test", "leaked-marker",
		} {
			assert.NotContains(t, response.Body.String(), leaked, name)
		}
	}

	var listed struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(list.Body.Bytes(), &listed))
	at := slices.IndexFunc(listed.Data, func(entry map[string]any) bool { return entry["id"] == float64(rows[0].ID) })
	require.NotEqual(t, -1, at, "the list holds the job")
	listedJob := listed.Data[at]
	var one map[string]any
	require.NoError(t, json.Unmarshal(detail.Body.Bytes(), &one))
	for name, got := range map[string]map[string]any{"list": listedJob, "detail": one} {
		// The allowlisted fields decode with River's values, not their zero values.
		assert.EqualValues(t, rows[0].ID, got["id"], name)
		assert.Equal(t, job.Kind(), got["kind"], name)
		assert.Equal(t, "available", got["state"], name)
		assert.NotEmpty(t, got["queue"], name)
		assert.NotEmpty(t, got["created_at"], name)
		assert.NotEqual(t, "0001-01-01T00:00:00Z", got["scheduled_at"], name)
		assert.NotZero(t, got["max_attempts"], name)
		// The fields River UI's client expects are present and empty.
		assert.Equal(t, "{}", got["args"], name)
		assert.Equal(t, []any{}, got["errors"], name)
		assert.Equal(t, map[string]any{}, got["metadata"], name)
		assert.Equal(t, []any{}, got["tags"], name)
		assert.Equal(t, []any{}, got["attempted_by"], name)
	}
}

func serve(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	return testhelper.ServeHandler(h, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
}
