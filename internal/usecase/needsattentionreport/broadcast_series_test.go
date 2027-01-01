package needsattentionreport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Which feeds cannot be read, and that one leaves when it reads again, is the series module's to test
// (UnreadableFeeds). Fixture: Almanac's Silent digest.
func TestABroadcastSeriesWhoseFeedCannotBeReadIsANotice(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AlmanacID)

	unreadable, ok := itemAbout(items, needsattentionreport.KindBroadcastSeriesFeedUnreadable, fixtures.SeriesAlmanacUnreadableID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityNotice, unreadable.Severity)
	assert.NotNil(t, unreadable.Since, "the occurrence that met it")
	assert.Equal(t, &needsattentionreport.Subject{
		Type: needsattentionreport.ObjectBroadcastSeries, ID: fixtures.SeriesAlmanacUnreadableID, Name: fixtures.SeriesAlmanacUnreadableName, Channel: channels.Email,
	}, unreadable.Subject)
}
