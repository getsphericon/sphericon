package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each filter narrows Acme's messages, of every kind and Channel, to the rows it names, newest first.
// A search by an address keeps the answer to that person's rows.
func TestSiteMessagesListFilters(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// Liam's Transactional email was sent two days before the fixtures' instant and the one of his
	// Automation a day before it.
	between := siteapi.NewOptTimestamp(siteapi.Timestamp(env.FixturesNow().Add(-36 * time.Hour)))
	liam := siteapi.NewOptString("LIAM.PYTHON")
	tracked := siteapi.NewOptString("alice.automation@")

	for _, tc := range []struct {
		name   string
		params siteapi.SiteMessagesListParams
		want   []int64
	}{
		{"search", siteapi.SiteMessagesListParams{Search: liam}, []int64{fixtures.OutboundMessageHandedOverLapsedID, fixtures.OutboundMessageWelcomeID}},
		{"kind", siteapi.SiteMessagesListParams{Search: liam, Kind: []siteapi.MessageKind{siteapi.MessageKindTransactional}}, []int64{fixtures.OutboundMessageWelcomeID}},
		{"kinds", siteapi.SiteMessagesListParams{Search: liam, Kind: []siteapi.MessageKind{siteapi.MessageKindTransactional, siteapi.MessageKindAutomation}}, []int64{fixtures.OutboundMessageHandedOverLapsedID, fixtures.OutboundMessageWelcomeID}},
		{"channel", siteapi.SiteMessagesListParams{Search: siteapi.NewOptString(fixtures.OutboundTexterSmsDestination), Channel: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS}}, []int64{fixtures.OutboundTexterSmsID}},
		{"another channel", siteapi.SiteMessagesListParams{Search: siteapi.NewOptString(fixtures.OutboundTexterSmsDestination), Channel: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}}, []int64{}},
		{"delivery state", siteapi.SiteMessagesListParams{Search: tracked, DeliveryState: []siteapi.MessageDeliveryState{siteapi.MessageDeliveryStateBounced}}, []int64{fixtures.OutboundMessageAutomationTrackedID}},
		{"delivery states", siteapi.SiteMessagesListParams{Search: tracked, DeliveryState: []siteapi.MessageDeliveryState{siteapi.MessageDeliveryStateBounced, siteapi.MessageDeliveryStateSent}}, []int64{fixtures.OutboundMessageAutomationOnOpenID, fixtures.OutboundMessageAutomationTrackedID}},
		{"created after", siteapi.SiteMessagesListParams{Search: liam, CreatedAfter: between}, []int64{fixtures.OutboundMessageHandedOverLapsedID}},
		{"created before", siteapi.SiteMessagesListParams{Search: liam, CreatedBefore: between}, []int64{fixtures.OutboundMessageWelcomeID}},
		{"another Workspace", siteapi.SiteMessagesListParams{Search: siteapi.NewOptString(fixtures.OutboundMessageGlobexDestination)}, []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			res, err := c.SiteMessagesList(t.Context(), tc.params)
			require.NoError(t, err)
			assert.Equal(t,
				lo.Map(tc.want, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) }),
				lo.Map(res.Items, func(item siteapi.SiteMessageResource, _ int) siteapi.EntityID { return item.ID }))
		})
	}
}

// A row says what asked for the message, where it went and why it was skipped or failed.
func TestSiteMessagesListSaysHowAMessageEnded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	list := func(address string) siteapi.SiteMessageResource {
		res, err := c.SiteMessagesList(t.Context(), siteapi.SiteMessagesListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Search:      siteapi.NewOptString(address),
		})
		require.NoError(t, err)
		require.NotEmpty(t, res.Items)
		return res.Items[0]
	}

	skipped := list(fixtures.OutboundMessageSkippedDestination)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.OutboundMessageSkippedID), skipped.ID)
	assert.Equal(t, siteapi.MessageDeliveryStateSkipped, skipped.DeliveryState)
	assert.Equal(t, siteapi.NewNilSkippedReason(siteapi.SkippedReasonSuppressed), skipped.SkippedReason)
	assert.True(t, skipped.Error.Null)

	failed := list("noah.js@")
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.OutboundMessageFailedID), failed.ID)
	assert.Equal(t, siteapi.MessageKindTransactional, failed.Kind)
	assert.Equal(t, siteapi.ChannelStateChannelEmail, failed.Channel)
	assert.Equal(t, siteapi.NewNilString("provider timeout"), failed.Error)
	assert.True(t, failed.SkippedReason.Null)
}
