package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTrackingRecordsItsFactBeforeTheReportProjection(t *testing.T) {
	at := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	tr := env.Tracker
	token, err := tr.Token(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID))
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.OpenEndpoint.Link(token).String(), nil)
	w := env.Serve(req)
	assert.Equal(t, http.StatusOK, w.Code)
	before := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	assert.Nil(t, before.OpenedAt)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	after := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	require.NotNil(t, after.OpenedAt)
	assert.True(t, at.Equal(*after.OpenedAt))
}
