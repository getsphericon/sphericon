package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func serve(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	return testhelper.ServeHandler(h, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
}
