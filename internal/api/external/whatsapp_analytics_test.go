package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// WhatsApp's figures of messages sent and reported through Meta (ADR 0211, ADR 0286).

// chatlineInMarch is Chatline a few days after its messages went out, inside the reports' default window.
func chatlineInMarch(t *testing.T) whatsAppEnv {
	t.Helper()
	return chatline(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC) }))
}

// A read Meta reports is recorded on the message, and is no open. The reports below count the fixtures'
// messages that were read and never reported delivered as delivered too.
func TestAWhatsAppReadIsRecordedAndIsNoOpen(t *testing.T) {
	env := chatline(t)

	code := env.post(t, statusWebhook("wamid.chat-1", "read", nil))

	require.Equal(t, http.StatusOK, code)
	message := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.ProviderMessageID("wamid.chat-1")).OnlyX(t.Context())
	opens := env.StoredEvents(t, "email.opened")
	assert.NotNil(t, message.ReadAt)
	assert.Nil(t, message.UndeliveredAt)
	assert.Empty(t, opens)
}

func TestAWhatsAppBroadcastReportCountsReadsAndUndelivered(t *testing.T) {
	env := chatline(t)

	report, err := env.c.WhatsappBroadcastsReport(t.Context(), externalapi.WhatsappBroadcastsReportParams{
		BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastChatlineSentID),
	})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(1), report.DeliveredCount)
	assert.Equal(t, externalapi.NewNilInt32(1), report.ReadCount)
	assert.Equal(t, externalapi.NewNilInt32(1), report.UndeliveredCount)
}

func TestTheWhatsAppReportCountsReadsAndUndelivered(t *testing.T) {
	env := chatlineInMarch(t)

	report, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteAnalyticsWhatsAppReport(t.Context(), siteapi.SiteAnalyticsWhatsAppReportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID),
	})

	require.NoError(t, err)
	got := report.Current
	assert.Equal(t, []int32{10, 3, 2, 2}, []int32{got.Sent, got.Delivered, got.Read, got.Undelivered})
}

func TestTheAnalyticsOverviewCountsWhatsAppSends(t *testing.T) {
	env := chatlineInMarch(t)

	overview, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID),
	})

	require.NoError(t, err)
	sent := lo.FilterMap(overview.Channels, func(r siteapi.SiteAnalyticsOverviewChannel, _ int) (int32, bool) {
		return r.Current.Sent, r.Channel == siteapi.SiteAnalyticsChannelWhatsapp
	})
	assert.Equal(t, []int32{10}, sent)
}

func TestSubscribedPeopleCountTheConfirmedNumbers(t *testing.T) {
	env := chatlineInMarch(t)

	people, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteAnalyticsSubscribedPeople(t.Context(), siteapi.SiteAnalyticsSubscribedPeopleParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID),
	})

	require.NoError(t, err)
	subscribed := lo.FilterMap(people.Channels, func(r siteapi.SiteAnalyticsChannelSubscribers, _ int) (int32, bool) {
		return r.Current, r.Channel == siteapi.SiteAnalyticsChannelWhatsapp
	})
	assert.Equal(t, []int32{3}, subscribed)
}

// An Automation step's figures hold the messages read and those Meta did not deliver.
func TestAnAutomationWhatsAppStepReportsReadsAndUndelivered(t *testing.T) {
	for name, tc := range map[string]struct {
		automation int64
		want       externalapi.AutomationWhatsAppFigures
	}{
		"read": {fixtures.AutomationChatlineLinkID, externalapi.AutomationWhatsAppFigures{
			Channel: externalapi.AutomationWhatsAppFiguresChannelWhatsapp, Delivered: 1, Read: 1,
		}},
		"undelivered": {fixtures.AutomationChatlineBouncedID, externalapi.AutomationWhatsAppFigures{
			Channel: externalapi.AutomationWhatsAppFiguresChannelWhatsapp, Undelivered: 1,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineInMarch(t)

			report, err := env.c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: chatAutomationID(tc.automation)})

			require.NoError(t, err)
			require.NotEmpty(t, report.Steps)
			got, ok := report.Steps[0].Figures.OneOf.GetAutomationWhatsAppFigures()
			require.True(t, ok)
			assert.Equal(t, tc.want, got)
			channels := lo.FilterMap(report.Channels, func(f externalapi.AutomationChannelFigures, _ int) (externalapi.AutomationWhatsAppFigures, bool) {
				return f.OneOf.GetAutomationWhatsAppFigures()
			})
			assert.Equal(t, []externalapi.AutomationWhatsAppFigures{tc.want}, channels)
		})
	}
}
