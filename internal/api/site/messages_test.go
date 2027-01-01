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
// A search by an address keeps the answer to that person's rows. Liam's Transactional email was sent two
// days before the fixtures' instant and the one of his Automation a day before it.
func TestSiteMessagesListFilters(t *testing.T) {
	between := siteapi.NewOptTimestamp(siteapi.Timestamp(testhelper.Setup(t).FixturesNow().Add(-36 * time.Hour)))
	liam := siteapi.NewOptString("LIAM.PYTHON")
	tracked := siteapi.NewOptString("alice.automation@")
	texter := siteapi.NewOptString(fixtures.OutboundTexterSmsDestination)
	for name, tc := range map[string]struct {
		params siteapi.SiteMessagesListParams
		want   []int64
	}{
		"search": {
			siteapi.SiteMessagesListParams{Search: liam},
			[]int64{fixtures.OutboundMessageHandedOverLapsedID, fixtures.OutboundMessageWelcomeID},
		},
		"kind": {
			siteapi.SiteMessagesListParams{Search: liam, Kind: []siteapi.MessageKind{siteapi.MessageKindTransactional}},
			[]int64{fixtures.OutboundMessageWelcomeID},
		},
		"kinds": {
			siteapi.SiteMessagesListParams{Search: liam, Kind: []siteapi.MessageKind{siteapi.MessageKindTransactional, siteapi.MessageKindAutomation}},
			[]int64{fixtures.OutboundMessageHandedOverLapsedID, fixtures.OutboundMessageWelcomeID},
		},
		"channel": {
			siteapi.SiteMessagesListParams{Search: texter, Channel: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS}},
			[]int64{fixtures.OutboundTexterSmsID},
		},
		"another channel": {
			siteapi.SiteMessagesListParams{Search: texter, Channel: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}},
			[]int64{},
		},
		"delivery state": {
			siteapi.SiteMessagesListParams{Search: tracked, DeliveryState: []siteapi.MessageDeliveryState{siteapi.MessageDeliveryStateBounced}},
			[]int64{fixtures.OutboundMessageAutomationTrackedID},
		},
		"delivery states": {
			siteapi.SiteMessagesListParams{Search: tracked, DeliveryState: []siteapi.MessageDeliveryState{siteapi.MessageDeliveryStateBounced, siteapi.MessageDeliveryStateSent}},
			[]int64{fixtures.OutboundMessageAutomationOnOpenID, fixtures.OutboundMessageAutomationTrackedID},
		},
		"created after": {
			siteapi.SiteMessagesListParams{Search: liam, CreatedAfter: between},
			[]int64{fixtures.OutboundMessageHandedOverLapsedID},
		},
		"created before": {
			siteapi.SiteMessagesListParams{Search: liam, CreatedBefore: between},
			[]int64{fixtures.OutboundMessageWelcomeID},
		},
		"another Workspace": {
			siteapi.SiteMessagesListParams{Search: siteapi.NewOptString(fixtures.OutboundMessageGlobexDestination)},
			[]int64{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := tc.params
			params.WorkspaceID = eid(fixtures.AcmeID)

			messages, err := john.SiteMessagesList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(messages.Items, func(item siteapi.SiteMessageResource, _ int) int64 { return testhelper.Key(item.ID) })
			assert.Equal(t, tc.want, ids)
		})
	}
}

// A row says what asked for the message, where it went and why it was skipped or failed.
func TestSiteMessagesListSaysHowAMessageEnded(t *testing.T) {
	for name, tc := range map[string]struct {
		address       string
		id            int64
		kind          siteapi.MessageKind
		deliveryState siteapi.MessageDeliveryState
		skippedReason siteapi.NilSkippedReason
		failure       siteapi.NilString
	}{
		"skipped": {
			fixtures.OutboundMessageSkippedDestination, fixtures.OutboundMessageSkippedID, siteapi.MessageKindTransactional,
			siteapi.MessageDeliveryStateSkipped, siteapi.NewNilSkippedReason(siteapi.SkippedReasonSuppressed), siteapi.NilString{Null: true},
		},
		"failed": {
			"noah.js@", fixtures.OutboundMessageFailedID, siteapi.MessageKindTransactional,
			siteapi.MessageDeliveryStateFailed, siteapi.NilSkippedReason{Null: true}, siteapi.NewNilString("provider timeout"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.AcmeID), Search: siteapi.NewOptString(tc.address)}

			messages, err := john.SiteMessagesList(t.Context(), params)

			require.NoError(t, err)
			message, found := lo.Find(messages.Items, func(item siteapi.SiteMessageResource) bool { return item.ID == eid(tc.id) })
			require.True(t, found)
			assert.Equal(t, tc.kind, message.Kind)
			assert.Equal(t, siteapi.ChannelStateChannelEmail, message.Channel)
			assert.Equal(t, tc.deliveryState, message.DeliveryState)
			assert.Equal(t, tc.skippedReason, message.SkippedReason)
			assert.Equal(t, tc.failure, message.Error)
		})
	}
}
