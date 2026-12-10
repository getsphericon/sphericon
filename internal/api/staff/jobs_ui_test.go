package staff_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The job queue's UI is served under /staff/jobs to a signed-in Staff member only: no session, a
// forged one or a customer's session cookie is refused before the UI sees the request.
func TestTheJobQueueUIServesOnlyASignedInStaffMember(t *testing.T) {
	h := newHarness(t)
	session := h.env.StaffSignIn(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword,
		func() string { return h.code(t, fixtures.StaffEnrolledTotpSecret) })

	for _, c := range []struct {
		name   string
		cookie *http.Cookie
		status int
	}{
		{"no session", nil, http.StatusUnauthorized},
		{"a forged session", &http.Cookie{Name: staffmembers.SessionCookie, Value: "forged", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}, http.StatusUnauthorized},
		{"a customer's session", &http.Cookie{Name: "JWT", Value: session.Value, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}, http.StatusUnauthorized},
		{"a Staff member's session", session, http.StatusOK},
	} {
		rec := jobsUI(t, h.env.Server, c.cookie, http.MethodGet, "/staff/jobs/api/jobs")
		assert.Equal(t, c.status, rec.Code, c.name)
	}
	api := jobsUI(t, h.env.Server, session, http.MethodGet, "/staff/jobs/api/jobs")
	assert.Equal(t, "jobs ui /staff/jobs/api/jobs", api.Body.String(), "the UI's API is behind the guard too")
}

func TestStaffWithoutJobsReadCannotOpenTheJobQueue(t *testing.T) {
	h := newHarness(t)
	session := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)

	for _, path := range []string{"/staff/jobs", "/staff/jobs/", "/staff/jobs/api/jobs", "/staff/jobs/api/queues", "/staff/job-queue/jobs", "/staff/job-queue/queues"} {
		res := jobsUI(t, h.env.Server, session, http.MethodGet, path)
		assert.Equal(t, http.StatusForbidden, res.Code, path)
	}
}

func TestStaffWithJobsReadCanListJobsInTheConsole(t *testing.T) {
	h := newHarness(t)
	reader := h.session(t, fixtures.StaffJobsReaderEmail, fixtures.StaffJobsReaderPassword, fixtures.StaffJobsReaderTotpSecret)
	response := jobsUI(t, h.env.Server, reader, http.MethodGet, "/staff/job-queue/jobs")
	assert.Equal(t, http.StatusOK, response.Code, response.Body.String())
}

func TestStaffJobListRefusesAnInvalidCursor(t *testing.T) {
	h := newHarness(t)
	session := h.session(t, fixtures.StaffJobsReaderEmail, fixtures.StaffJobsReaderPassword, fixtures.StaffJobsReaderTotpSecret)
	reader := h.env.StaffWithToken(t, session.Value)
	_, err := reader.StaffJobsList(t.Context(), staffapi.StaffJobsListParams{Cursor: staffapi.NewOptString("not a cursor")})
	requireProblem(t, err, http.StatusBadRequest)
}

func TestStaffCannotDeleteARunningJob(t *testing.T) {
	h := newHarness(t)
	session := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	operator := h.env.StaffWithToken(t, session.Value)
	h.env.EnqueueRunningJob(t, jobs.ReleaseCheckArgs{})
	list, err := operator.StaffJobsList(t.Context(), staffapi.StaffJobsListParams{State: staffapi.NewOptString("running")})
	require.NoError(t, err)
	index := slices.IndexFunc(list.Items, func(row staffapi.StaffJob) bool { return row.Kind == (jobs.ReleaseCheckArgs{}).Kind() })
	require.NotEqual(t, -1, index)
	id := list.Items[index].ID
	requireProblem(t, operator.StaffJobsDelete(t.Context(), staffapi.StaffJobsDeleteParams{ID: id}), http.StatusConflict)
}

func TestTheJobQueueAPIRequiresEachActionGrant(t *testing.T) {
	h := newHarness(t)
	reader := h.session(t, fixtures.StaffJobsReaderEmail, fixtures.StaffJobsReaderPassword, fixtures.StaffJobsReaderTotpSecret)
	retrier := h.session(t, fixtures.StaffJobsRetrierEmail, fixtures.StaffJobsRetrierPassword, fixtures.StaffJobsRetrierTotpSecret)
	operator := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)

	for _, test := range []struct {
		method, path              string
		reader, retrier, operator int
	}{
		{http.MethodGet, "/staff/jobs/api/jobs", http.StatusOK, http.StatusOK, http.StatusOK},
		{http.MethodGet, "/staff/jobs/api/queues", http.StatusOK, http.StatusOK, http.StatusOK},
		{http.MethodPost, "/staff/jobs/api/jobs/retry", http.StatusForbidden, http.StatusOK, http.StatusOK},
		{http.MethodPost, "/staff/jobs/api/jobs/cancel", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPost, "/staff/jobs/api/jobs/delete", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPut, "/staff/jobs/api/queues/default/pause", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPut, "/staff/jobs/api/queues/default/resume", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPatch, "/staff/jobs/api/queues/default", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPost, "/staff/jobs/api/jobs/another-action", http.StatusForbidden, http.StatusForbidden, http.StatusForbidden},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			readerResponse := jobsUI(t, h.env.Server, reader, test.method, test.path)
			retrierResponse := jobsUI(t, h.env.Server, retrier, test.method, test.path)
			operatorResponse := jobsUI(t, h.env.Server, operator, test.method, test.path)
			assert.Equal(t, test.reader, readerResponse.Code, "reader")
			assert.Equal(t, test.retrier, retrierResponse.Code, "retrier")
			assert.Equal(t, test.operator, operatorResponse.Code, "operator")
		})
	}
}

func TestTheStaffJobQueueExposesRetryOnlyToStaffWhoCanUseIt(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	job := jobs.ReleaseCheckArgs{}
	h.env.EnqueueDiscardedJob(t, job)
	readerSession := h.session(t, fixtures.StaffJobsReaderEmail, fixtures.StaffJobsReaderPassword, fixtures.StaffJobsReaderTotpSecret)
	retrierSession := h.session(t, fixtures.StaffJobsRetrierEmail, fixtures.StaffJobsRetrierPassword, fixtures.StaffJobsRetrierTotpSecret)
	reader := h.env.StaffWithToken(t, readerSession.Value)
	retrier := h.env.StaffWithToken(t, retrierSession.Value)

	page := jobsUI(t, h.env.Server, readerSession, http.MethodGet, "/staff/jobs/")
	require.Equal(t, http.StatusSeeOther, page.Code)
	assert.Equal(t, "/console/jobs", page.Header().Get("Location"))

	list, err := reader.StaffJobsList(t.Context(), staffapi.StaffJobsListParams{State: staffapi.NewOptString("discarded")})
	require.NoError(t, err)
	index := slices.IndexFunc(list.Items, func(row staffapi.StaffJob) bool { return row.Kind == job.Kind() })
	require.NotEqual(t, -1, index, "the job queue lists the discarded job")
	id := list.Items[index].ID

	readerRetry := reader.StaffJobsRetry(t.Context(), staffapi.StaffJobsRetryParams{ID: id})
	requireProblem(t, readerRetry, http.StatusForbidden)
	readerCancel := reader.StaffJobsCancel(t.Context(), staffapi.StaffJobsCancelParams{ID: id})
	requireProblem(t, readerCancel, http.StatusForbidden)
	retrierPause := retrier.StaffJobsPauseQueue(t.Context(), staffapi.StaffJobsPauseQueueParams{Name: "default"})
	requireProblem(t, retrierPause, http.StatusForbidden)
	retrierDelete := retrier.StaffJobsDelete(t.Context(), staffapi.StaffJobsDeleteParams{ID: id})
	requireProblem(t, retrierDelete, http.StatusForbidden)
	discarded, err := reader.StaffJobsGet(t.Context(), staffapi.StaffJobsGetParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffJobStateDiscarded, discarded.State)

	err = retrier.StaffJobsRetry(t.Context(), staffapi.StaffJobsRetryParams{ID: id})
	require.NoError(t, err)
	retried, err := reader.StaffJobsGet(t.Context(), staffapi.StaffJobsGetParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffJobStateAvailable, retried.State)
}

func TestTheStaffJobQueueDoesNotExposeWorkspacePayloads(t *testing.T) {
	h := newHarness(t)
	reader := h.session(t, fixtures.StaffJobsReaderEmail, fixtures.StaffJobsReaderPassword, fixtures.StaffJobsReaderTotpSecret)
	workspace := jobkind.Workspace{WorkspaceID: fixtures.AcmeID}
	job := jobs.DeliverWebhookArgs{
		Workspace: workspace,
		Body:      []byte(`{"email":"private-contact@example.test"}`),
	}
	h.env.EnqueueJob(t, job)
	rows := h.env.JobRowsOf(t, job.Kind())
	require.NotEmpty(t, rows)
	id := testhelper.ID(rows[0].ID)

	list := jobsUI(t, h.env.Server, reader, http.MethodGet, "/staff/job-queue/jobs")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), job.Kind())
	assert.NotContains(t, list.Body.String(), "private-contact@example.test")

	detail := jobsUI(t, h.env.Server, reader, http.MethodGet, "/staff/job-queue/jobs/"+id)
	require.Equal(t, http.StatusOK, detail.Code, detail.Body.String())
	assert.Contains(t, detail.Body.String(), job.Kind())
	assert.NotContains(t, detail.Body.String(), "private-contact@example.test")
	assert.NotContains(t, detail.Body.String(), "arguments")
	assert.NotContains(t, detail.Body.String(), "errors")
}

func jobsUI(t *testing.T, server http.Handler, cookie *http.Cookie, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	return rec
}
