package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// What every Channel shares of a Broadcast stays on /broadcasts (ADR 0210): the list and its read
// answer a summary that names the Channel, and Schedule, Send now, Cancel, the review and archiving
// work on a Broadcast of every Channel alike.

// The Broadcasts of Staged on each Channel: a draft ready to go out, a sending one and an archived
// draft. The tests go over the contract's Channels, so one with none here fails them.
var channelDrafts = map[siteapi.BroadcastChannel]int64{
	siteapi.BroadcastChannelEmail:    fixtures.BroadcastStagedDraftID,
	siteapi.BroadcastChannelTelegram: fixtures.BroadcastStagedTelegramDraftID,
	siteapi.BroadcastChannelSMS:      fixtures.BroadcastStagedSmsDraftID,
	siteapi.BroadcastChannelWhatsapp: fixtures.BroadcastStagedWhatsAppDraftID,
}

var channelSending = map[siteapi.BroadcastChannel]int64{
	siteapi.BroadcastChannelEmail:    fixtures.BroadcastStagedEmailSendingID,
	siteapi.BroadcastChannelTelegram: fixtures.BroadcastStagedTelegramSendingID,
	siteapi.BroadcastChannelSMS:      fixtures.BroadcastStagedSmsSendingID,
	siteapi.BroadcastChannelWhatsapp: fixtures.BroadcastStagedWhatsAppSendingID,
}

var channelArchived = map[siteapi.BroadcastChannel]int64{
	siteapi.BroadcastChannelEmail:    fixtures.BroadcastStagedDraftArchivedID,
	siteapi.BroadcastChannelTelegram: fixtures.BroadcastStagedTelegramDraftArchivedID,
	siteapi.BroadcastChannelSMS:      fixtures.BroadcastStagedSmsDraftArchivedID,
	siteapi.BroadcastChannelWhatsapp: fixtures.BroadcastStagedWhatsAppDraftArchivedID,
}

// setupChannels is an env whose fake Meta serves the account of Staged's WhatsApp sender and holds the
// template its WhatsApp draft names.
func setupChannels(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	env := testhelper.Setup(t)
	// The fake serves from its first Account.
	env.Meta.Account(testhelper.MetaToken)
	env.Meta.SetTemplates("3400000001", whatsapp.Template{
		Name: "spring_sale", Language: "en_US", Category: whatsapp.CategoryMarketing, Status: whatsapp.StatusApproved,
		ParameterFormat: whatsapp.ParameterFormatPositional,
		Components:      []whatsapp.Component{{Type: whatsapp.ComponentBody, Text: "Hi {{1}}, the sale is on."}},
	})
	return env
}

func TestSiteBroadcastsGetNamesTheChannel(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			params := siteapi.SiteBroadcastsGetParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelDrafts[channel])}

			broadcast, err := owner.SiteBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, channel, broadcast.Channel)
			assert.Equal(t, siteapi.BroadcastSendStateDraft, broadcast.SendState)
		})
	}
}

func TestSiteBroadcastsReviewWorksOnEveryChannel(t *testing.T) {
	env := setupChannels(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelDrafts[channel])}

			review, err := owner.SiteBroadcastsReview(t.Context(), params)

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
			owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelDrafts[channel])}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(24 * time.Hour))}

			scheduled, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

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
			owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelDrafts[channel])}
			form := &siteapi.RevisionInput{Revision: 1}

			sent, err := owner.SiteBroadcastsSend(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)
		})
	}
}

// Cancel answers how many Recipients were left unsent (ADR 0150).
func TestSiteBroadcastsCancelWorksOnEveryChannel(t *testing.T) {
	for _, channel := range siteapi.BroadcastChannel("").AllValues() {
		t.Run(string(channel), func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
			params := siteapi.SiteBroadcastsCancelParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelSending[channel])}

			cancelled, err := owner.SiteBroadcastsCancel(t.Context(), params)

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
			owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
			params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelDrafts[channel])}

			archived, err := owner.SiteBroadcastsArchive(t.Context(), params)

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
			owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
			params := siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(channelArchived[channel])}

			restored, err := owner.SiteBroadcastsUnarchive(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, restored.ArchivedAt.Null)
			assert.Equal(t, siteapi.BroadcastSendStateDraft, restored.SendState)
		})
	}
}
