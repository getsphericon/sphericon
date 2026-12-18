package needsattentionreport_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// Which Event sources are quiet is the eventsources module's to test (Quiet). Fixtures: Hushed's
// Segment Event source last delivered three days ago.
func TestAQuietEventSourceIsADegradedItemSinceItsLastDelivery(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.HushedID)

	quiet, ok := itemAbout(items, needsattentionreport.KindEventSourceQuiet, fixtures.EventSourceHushedSegmentID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, quiet.Severity)
	assert.Equal(t, &needsattentionreport.Subject{
		Type: needsattentionreport.ObjectEventSource, ID: fixtures.EventSourceHushedSegmentID, Platform: "segment", InputID: fixtures.EventSourceHushedSegmentDefaultID, InputName: fixtures.EventSourceHushedSegmentDefaultName,
	}, quiet.Subject)
	require.NotNil(t, quiet.Since)
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), *quiet.Since, time.Second)
}
