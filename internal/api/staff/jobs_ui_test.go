package staff_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The job queue's UI is served under /ui-staff/jobs to a signed-in Staff member only: no session, a
// forged one or a customer's session cookie is refused before the UI sees the request.
func TestTheJobQueueUIServesOnlyASignedInStaffMember(t *testing.T) {
	cookie := func(name, value string) *http.Cookie {
		return &http.Cookie{Name: name, Value: value, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}
	}
	for _, c := range []struct {
		name   string
		cookie func(session *http.Cookie) *http.Cookie
		status int
		served bool // the request reaches the UI's API, which is behind the guard too
	}{
		{"no session", func(*http.Cookie) *http.Cookie { return nil }, http.StatusUnauthorized, false},
		{"a forged session", func(*http.Cookie) *http.Cookie { return cookie(staffmembers.SessionCookie, "forged") }, http.StatusUnauthorized, false},
		{"a customer's session", func(session *http.Cookie) *http.Cookie { return cookie("JWT", session.Value) }, http.StatusUnauthorized, false},
		{"a Staff member's session", func(session *http.Cookie) *http.Cookie { return session }, http.StatusOK, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			sent := c.cookie(h.signedIn(t, fixtures.StaffEnrolledEmail))

			rec := jobsUI(t, h.env.Server, sent, http.MethodGet, "/ui-staff/jobs/api/jobs")

			assert.Equal(t, c.status, rec.Code)
			served := rec.Body.String() == "jobs ui /ui-staff/jobs/api/jobs"
			assert.Equal(t, c.served, served)
		})
	}
}

func TestStaffWithoutJobsReadCannotOpenTheJobQueue(t *testing.T) {
	for _, path := range []string{"/ui-staff/jobs", "/ui-staff/jobs/", "/ui-staff/jobs/api/jobs", "/ui-staff/jobs/api/queues", "/ui-staff/job-queue/jobs", "/ui-staff/job-queue/queues"} {
		t.Run(path, func(t *testing.T) {
			h := newHarness(t)
			session := h.signedIn(t, fixtures.StaffAlsoCustomerEmail)

			rec := jobsUI(t, h.env.Server, session, http.MethodGet, path)

			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
	}
}

func TestStaffJobListRefusesAnInvalidCursor(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffJobsReaderEmail)
	params := staffapi.StaffJobsListParams{Cursor: staffapi.NewOptString("not a cursor")}

	_, err := reader.StaffJobsList(t.Context(), params)

	requireProblem(t, err, http.StatusBadRequest)
}

// jobID is the id of the one queued job of args' kind.
func (h *harness) jobID(t *testing.T, args river.JobArgs) int64 {
	t.Helper()
	rows := h.env.JobRowsOf(t, args.Kind())
	kinds := lo.Map(rows, func(row *rivertype.JobRow, _ int) string { return row.Kind })
	require.Equal(t, []string{args.Kind()}, kinds)
	return rows[0].ID
}

// jobState is the state of the one queued job of args' kind.
func (h *harness) jobState(t *testing.T, args river.JobArgs) rivertype.JobState {
	t.Helper()
	rows := h.env.JobRowsOf(t, args.Kind())
	kinds := lo.Map(rows, func(row *rivertype.JobRow, _ int) string { return row.Kind })
	require.Equal(t, []string{args.Kind()}, kinds)
	return rows[0].State
}

func TestStaffCannotDeleteARunningJob(t *testing.T) {
	h := newHarness(t)
	job := jobs.ReleaseCheckArgs{}
	h.env.EnqueueRunningJob(t, job)
	params := staffapi.StaffJobsDeleteParams{JobID: testhelper.EID[staffapi.EntityID](h.jobID(t, job))}
	operator := h.actor(t, fixtures.StaffEnrolledEmail)

	err := operator.StaffJobsDelete(t.Context(), params)

	requireProblem(t, err, http.StatusConflict)
	jobState := h.jobState(t, job)
	assert.Equal(t, rivertype.JobStateRunning, jobState)
}

func TestTheJobQueueAPIRequiresEachActionGrant(t *testing.T) {
	for _, test := range []struct {
		method, path              string
		reader, retrier, operator int
	}{
		{http.MethodGet, "/ui-staff/jobs/api/jobs", http.StatusOK, http.StatusOK, http.StatusOK},
		{http.MethodGet, "/ui-staff/jobs/api/queues", http.StatusOK, http.StatusOK, http.StatusOK},
		{http.MethodPost, "/ui-staff/jobs/api/jobs/retry", http.StatusForbidden, http.StatusOK, http.StatusOK},
		{http.MethodPost, "/ui-staff/jobs/api/jobs/cancel", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPost, "/ui-staff/jobs/api/jobs/delete", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPut, "/ui-staff/jobs/api/queues/default/pause", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPut, "/ui-staff/jobs/api/queues/default/resume", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPatch, "/ui-staff/jobs/api/queues/default", http.StatusForbidden, http.StatusForbidden, http.StatusOK},
		{http.MethodPost, "/ui-staff/jobs/api/jobs/another-action", http.StatusForbidden, http.StatusForbidden, http.StatusForbidden},
	} {
		for actor, sent := range map[string]struct {
			email  string
			status int
		}{
			"reader":   {fixtures.StaffJobsReaderEmail, test.reader},
			"retrier":  {fixtures.StaffJobsRetrierEmail, test.retrier},
			"operator": {fixtures.StaffEnrolledEmail, test.operator},
		} {
			t.Run(actor+" "+test.method+" "+test.path, func(t *testing.T) {
				h := newHarness(t)
				session := h.signedIn(t, sent.email)

				rec := jobsUI(t, h.env.Server, session, test.method, test.path)

				assert.Equal(t, sent.status, rec.Code)
			})
		}
	}
}

func TestTheStaffJobPageRedirectsToTheConsole(t *testing.T) {
	h := newHarness(t)
	session := h.signedIn(t, fixtures.StaffJobsReaderEmail)

	page := jobsUI(t, h.env.Server, session, http.MethodGet, "/ui-staff/jobs/")

	require.Equal(t, http.StatusSeeOther, page.Code)
	assert.Equal(t, "/console/jobs", page.Header().Get("Location"))
}

func TestTheStaffJobQueueShowsADiscardedJob(t *testing.T) {
	h := newHarness(t)
	job := jobs.ReleaseCheckArgs{}
	h.env.EnqueueDiscardedJob(t, job)
	params := staffapi.StaffJobsGetParams{JobID: testhelper.EID[staffapi.EntityID](h.jobID(t, job))}
	reader := h.actor(t, fixtures.StaffJobsReaderEmail)

	discarded, err := reader.StaffJobsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, job.Kind(), discarded.Kind)
	assert.Equal(t, staffapi.StaffJobStateDiscarded, discarded.State)
}

func TestTheStaffJobQueueListsTheJobsOfAState(t *testing.T) {
	h := newHarness(t)
	job := jobs.ReleaseCheckArgs{}
	h.env.EnqueueDiscardedJob(t, job)
	// a waiting job of another kind, which the filter leaves out
	h.env.EnqueueJob(t, jobs.InstanceActivityEventArgs{})
	discarded := h.jobID(t, job)
	params := staffapi.StaffJobsListParams{State: staffapi.NewOptString("discarded")}
	reader := h.actor(t, fixtures.StaffJobsReaderEmail)

	list, err := reader.StaffJobsList(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(list.Items, func(row staffapi.StaffJob, _ int) string { return row.Kind })
	assert.Equal(t, []string{job.Kind()}, kinds)
	ids := lo.Map(list.Items, func(row staffapi.StaffJob, _ int) int64 { return testhelper.Key(row.ID) })
	assert.Equal(t, []int64{discarded}, ids)
}

func TestTheStaffJobQueueRefusesAnActionWithoutItsGrant(t *testing.T) {
	actions := map[string]struct {
		email string
		send  func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error
	}{
		"a reader retries": {fixtures.StaffJobsReaderEmail, func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			return c.StaffJobsRetry(t.Context(), staffapi.StaffJobsRetryParams{JobID: id})
		}},
		"a reader cancels": {fixtures.StaffJobsReaderEmail, func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			return c.StaffJobsCancel(t.Context(), staffapi.StaffJobsCancelParams{JobID: id})
		}},
		"a retrier pauses a queue": {fixtures.StaffJobsRetrierEmail, func(t *testing.T, c *staffapi.Client, _ staffapi.EntityID) error {
			t.Helper()
			return c.StaffJobsPauseQueue(t.Context(), staffapi.StaffJobsPauseQueueParams{QueueName: "default"})
		}},
		"a retrier deletes": {fixtures.StaffJobsRetrierEmail, func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			return c.StaffJobsDelete(t.Context(), staffapi.StaffJobsDeleteParams{JobID: id})
		}},
	}
	for name, action := range actions {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			job := jobs.ReleaseCheckArgs{}
			h.env.EnqueueDiscardedJob(t, job)
			h.env.AddJobQueue(t, "default")
			id := testhelper.EID[staffapi.EntityID](h.jobID(t, job))
			staff := h.actor(t, action.email)

			err := action.send(t, staff, id)

			requireProblem(t, err, http.StatusForbidden)
			jobState := h.jobState(t, job)
			assert.Equal(t, rivertype.JobStateDiscarded, jobState)
			paused := h.env.JobQueuePaused(t, "default")
			assert.False(t, paused)
		})
	}
}

func TestTheStaffJobQueueLetsARetrierRetry(t *testing.T) {
	h := newHarness(t)
	job := jobs.ReleaseCheckArgs{}
	h.env.EnqueueDiscardedJob(t, job)
	params := staffapi.StaffJobsRetryParams{JobID: testhelper.EID[staffapi.EntityID](h.jobID(t, job))}
	retrier := h.actor(t, fixtures.StaffJobsRetrierEmail)

	err := retrier.StaffJobsRetry(t.Context(), params)

	require.NoError(t, err)
	jobState := h.jobState(t, job)
	assert.Equal(t, rivertype.JobStateAvailable, jobState)
}

func TestTheStaffJobQueueDoesNotExposeWorkspacePayloads(t *testing.T) {
	h := newHarness(t)
	workspace := jobkind.Workspace{WorkspaceID: fixtures.AcmeID}
	job := webhookendpoints.DeliverArgs{
		Workspace:  workspace,
		DeliveryID: "private-delivery-id",
	}
	h.env.EnqueueJob(t, job)
	rows := h.env.JobRowsOf(t, job.Kind())
	require.NotEmpty(t, rows)
	id := testhelper.ID(rows[0].ID)

	reader := h.signedIn(t, fixtures.StaffJobsReaderEmail)
	pages := map[string]string{
		"the list": "/ui-staff/job-queue/jobs",
		"one job":  applink.At(paths.Staff, "job-queue", "jobs", id).String(),
	}
	for name, path := range pages {
		t.Run(name, func(t *testing.T) {
			page := jobsUI(t, h.env.Server, reader, http.MethodGet, path)

			require.Equal(t, http.StatusOK, page.Code, page.Body.String())
			assert.Contains(t, page.Body.String(), job.Kind())
			assert.NotContains(t, page.Body.String(), "private-delivery-id")
			assert.NotContains(t, page.Body.String(), "arguments")
			assert.NotContains(t, page.Body.String(), "errors")
		})
	}
}

// jobsUIRequest is a request the generated client does not send: a page of the job queue's UI or a
// route no contract names.
func jobsUIRequest(t *testing.T, cookie *http.Cookie, method, path string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return req
}

func jobsUI(t *testing.T, server http.Handler, cookie *http.Cookie, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	return testhelper.ServeHandler(server, jobsUIRequest(t, cookie, method, path))
}
