package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// What every Channel shares of a Broadcast stays on /broadcasts (ADR 0210): the list and its read
// answer a summary that names the Channel, and Schedule, Send now, Cancel, the review and archiving
// work on a Broadcast of every Channel alike.

// channelDrafts is one draft of Acme on each Channel, ready to go out. The tests go over the contract's
// Channels, so one with no draft here fails them.
var channelDrafts = map[siteapi.BroadcastChannel]int64{
	siteapi.BroadcastChannelEmail:    fixtures.BroadcastDraftID,
	siteapi.BroadcastChannelTelegram: fixtures.BroadcastTelegramDraftID,
	siteapi.BroadcastChannelSMS:      fixtures.BroadcastSmsDraftID,
	siteapi.BroadcastChannelWhatsapp: fixtures.BroadcastWhatsAppDraftID,
}

// setupChannels is an env whose Acme can send on every Channel: the fixtures hold an Integration of
// each but WhatsApp, whose account is connected to the fake Meta with the template the WhatsApp draft
// names.
func setupChannels(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	env := testhelper.Setup(t)
	env.Meta.SetTemplates("2000000001", whatsapp.Template{
		Name: "spring_sale", Language: "en_US", Category: whatsapp.CategoryMarketing, Status: whatsapp.StatusApproved,
		ParameterFormat: whatsapp.ParameterFormatPositional,
		Components:      []whatsapp.Component{{Type: whatsapp.ComponentBody, Text: "Hi {{1}}, the sale is on."}},
	})
	// test writes: the WhatsApp Integration the draft goes out through, which no fixture holds
	_, err := testhelper.Module[*integrations.Module](env).CreateAccount(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		connections.CreateInput{Name: "Meta app", ProviderID: testhelper.MetaProviderID, Authorization: env.Meta.Account(testhelper.MetaToken)},
		&integrations.CreateInput{Name: "First sender", Config: integrations.ConfigInput{Generic: &integrations.GenericConfig{
			ProviderID: testhelper.MetaProviderID, Channel: channels.WhatsApp, Values: testhelper.MetaSender("1111111111"),
		}}})
	require.NoError(t, err)
	return env
}

func TestSiteBroadcastsGetNamesTheChannel(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			params := siteapi.SiteBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}

			broadcast, err := john.SiteBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, channel, broadcast.Channel)
			assert.Equal(t, siteapi.BroadcastSendStateDraft, broadcast.SendState)
		})
	}
}

func TestSiteBroadcastsReviewWorksOnEveryChannel(t *testing.T) {
	env := setupChannels(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}

			review, err := john.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.Revision(1), review.Revision)
			assert.Empty(t, review.Refusals)
		})
	}
}

// Schedule answers how many Recipients the Broadcast has at that moment (ADR 0149).
func TestSiteBroadcastsScheduleWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := setupChannels(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(24 * time.Hour))}

			scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
			assert.True(t, scheduled.Recipients.Set)
		})
	}
}

func TestSiteBroadcastsSendWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := setupChannels(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}
			form := &siteapi.RevisionInput{Revision: 1}

			sent, err := john.SiteBroadcastsSend(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)
		})
	}
}

// Cancel answers how many Recipients were left unsent (ADR 0150).
func TestSiteBroadcastsCancelWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := setupChannels(t)
			// test writes: Acme has a sending Broadcast of email alone, so the Channel's draft is sent first
			_, err := testhelper.Module[*broadcasts.Module](env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), channelDrafts[channel], 1)
			require.NoError(t, err)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsCancelParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}

			cancelled, err := john.SiteBroadcastsCancel(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateCancelled, cancelled.SendState)
			assert.True(t, cancelled.Unsent.Set)
		})
	}
}

func TestSiteBroadcastsArchiveWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}

			archived, err := john.SiteBroadcastsArchive(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, archived.ArchivedAt.Null)
		})
	}
}

// An unarchived Broadcast keeps the state it was archived in.
func TestSiteBroadcastsUnarchiveWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := testhelper.Setup(t)
			// test writes: the fixtures hold no archived draft of each Channel
			_, err := testhelper.Module[*broadcasts.Module](env).Archive(t.Context(), env.DB.Scoped(fixtures.AcmeID), channelDrafts[channel])
			require.NoError(t, err)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(channelDrafts[channel])}

			restored, err := john.SiteBroadcastsUnarchive(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, restored.ArchivedAt.Null)
			assert.Equal(t, siteapi.BroadcastSendStateDraft, restored.SendState)
		})
	}
}
