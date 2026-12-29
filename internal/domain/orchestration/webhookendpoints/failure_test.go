package webhookendpoints_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

func TestAFailingEndpointAnswersItsRunOfFailures(t *testing.T) {
	r := newRecordingOf(t, fixtures.AcmeID, fixtures.WebhookCodebasicsFailingID)

	failure, failing := webhookendpoints.FailureOf(r.endpoint())

	require.True(t, failing)
	assert.Equal(t, 7, failure.ConsecutiveFailures)
	assert.Equal(t, webhookerror.HTTPStatus, failure.Kind)
	assert.Equal(t, new(503), failure.Status)
	assert.Equal(t, r.now.Add(-26*time.Hour).Unix(), failure.Since.Unix())
	assert.Equal(t, r.now.Add(-2*time.Hour).Unix(), failure.LastFailureAt.Unix())
}

func TestAHealthyEndpointHasNoFailure(t *testing.T) {
	r := newRecording(t)

	_, failing := webhookendpoints.FailureOf(r.endpoint())

	assert.False(t, failing)
}
