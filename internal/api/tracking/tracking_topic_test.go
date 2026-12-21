package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/topicarchiving"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An email link for a Topic records the Topic opt-out, and the Preference page names the Topic.

func inTopic(t *testing.T, env *testhelper.TestEnv, topicID int64, automationIDs ...int64) {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID)
	for _, id := range automationIDs {
		// test writes: the Update under test: it gives the Automation the Topic the opt-out then leaves
		_, err := testhelper.Module[*automations.Module](env).Update(t.Context(), s, id, automations.UpdateInput{
			Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, id)), Topic: patch.Set(topicID),
		})
		require.NoError(t, err)
	}
}

func TestAOneClickOptOutOfATopicKeepsEnrollmentsActive(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	inTopic(t, env, fixtures.TopicPromotionsID, fixtures.AutomationTagOnEngagementID, fixtures.AutomationOrderSeriesID)
	inTopic(t, env, fixtures.TopicProductUpdatesID, fixtures.AutomationWelcomeSeriesID)
	welcome := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationWelcomeSeriesID), automationrun.ContactID(alice.ID)).AllX(ctx)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Topic(fixtures.TopicPromotionsID), Destination: alice.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: alice.ID,
	}), nil)
	resp := env.Serve(req)

	assert.Equal(t, http.StatusNoContent, resp.Code)
	optedOut, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribes.FromSource(sendingsource.Topic(fixtures.TopicPromotionsID))).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, optedOut, "the Topic is left")
	for _, id := range []int64{fixtures.AutomationRunTagOnEngagementAliceID, fixtures.AutomationRunOrderSeriesAID, fixtures.AutomationRunOrderSeriesBID} {
		assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, id).ProgressState, "the Enrollment %d of the Topic stays active", id)
	}
	for _, run := range welcome {
		assert.Equal(t, run.ProgressState, env.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState, "an Automation of another Topic keeps its Enrollment")
	}
}

// preferenceToken is the Preference page token a link of the Destination and the source redirects to.
func preferenceToken(t *testing.T, env *testhelper.TestEnv, channel channels.Channel, destination string, workspaceID int64, source sendingsource.Source) string {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channel, Source: source, Destination: destination, WorkspaceID: workspaceID,
	}), nil)
	resp := env.Serve(req)
	require.Equal(t, http.StatusSeeOther, resp.Code)
	loc, err := url.Parse(resp.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "/preferences", loc.Path)
	return loc.Query().Get("token")
}

func topicSource(id int64) siteapi.SendingSource {
	return siteapi.SendingSource{
		Kind:    siteapi.SendingSourceKindTopic,
		TopicID: siteapi.NewOptEntityID(siteapi.EntityID(strconv.FormatInt(id, 10))),
	}
}

func automationSource(id int64) siteapi.SendingSource {
	return siteapi.SendingSource{
		Kind:         siteapi.SendingSourceKindAutomation,
		AutomationID: siteapi.NewOptEntityID(siteapi.EntityID(strconv.FormatInt(id, 10))),
	}
}

func topicOf(page *siteapi.SitePreferencePage, id int64) (siteapi.SitePreferenceTopic, bool) {
	for i := range page.Topics {
		if page.Topics[i].Source.Source == topicSource(id) {
			return page.Topics[i], true
		}
	}
	return siteapi.SitePreferenceTopic{}, false
}

func TestThePreferencePageListsEveryKeptTopicNestingItsAutomationsAndSaysNoInternalName(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	inTopic(t, env, fixtures.TopicPromotionsID, fixtures.AutomationTagOnEngagementID)
	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Automation(fixtures.AutomationTagOnEngagementID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	promotions, ok := topicOf(page, fixtures.TopicPromotionsID)
	require.True(t, ok)
	assert.Equal(t, siteapi.NewOptString(fixtures.TopicPromotionsName), promotions.Source.PublicName)
	assert.Equal(t, siteapi.SitePreferenceSourceStateReceiving, promotions.Source.State)
	require.NotEmpty(t, promotions.Automations)
	assert.Equal(t, automationSource(fixtures.AutomationTagOnEngagementID), promotions.Automations[0].Source)
	assert.NotEqual(t, fixtures.AutomationTagOnEngagementName, promotions.Automations[0].PublicName.Value, "the internal name is not published")
	updates, ok := topicOf(page, fixtures.TopicProductUpdatesID)
	require.True(t, ok, "a Topic the person never received from is listed")
	assert.Empty(t, updates.Automations)
	_, ok = topicOf(page, fixtures.TopicArchivedID)
	assert.False(t, ok, "an archived Topic is not listed")
	for _, choice := range page.Sources {
		assert.NotEqual(t, siteapi.SendingSourceKindTopic, choice.Source.Kind, "a Topic is listed under topics, not beside the Broadcasts")
		assert.NotEqual(t, siteapi.SendingSourceKindAutomation, choice.Source.Kind, "an Automation of a Topic is not listed on its own")
	}
}

func TestLeavingATopicFromThePageCoversWhatIsUnderIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	inTopic(t, env, fixtures.TopicPromotionsID, fixtures.AutomationTagOnEngagementID)
	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Automation(fixtures.AutomationTagOnEngagementID))
	visitor := env.SiteAnonymous(t)

	// test writes: the Preference page's opt-out is the operation under test, and the Topic is one the person never received from.
	_, err := visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{
		Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(siteapi.EntityID(strconv.FormatInt(fixtures.TopicPromotionsID, 10))),
	})}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)

	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	promotions, ok := topicOf(page, fixtures.TopicPromotionsID)
	require.True(t, ok)
	assert.Equal(t, siteapi.SitePreferenceSourceStateOptedOut, promotions.Source.State)
	require.NotEmpty(t, promotions.Automations)
	assert.True(t, promotions.Automations[0].Covered)
}

// archivedPromotions gives a draft or paused Automation the Promotions Topic and archives the Topic,
// as a Workspace does after the message went out. It returns the Automation.
func archivedPromotions(t *testing.T, env *testhelper.TestEnv) int64 {
	t.Helper()
	ctx := t.Context()
	idle := env.Unscoped.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.ActivityStateNEQ(definitionstate.ActivityStateActive)).FirstX(ctx)
	inTopic(t, env, fixtures.TopicPromotionsID, idle.ID)
	// test writes: the archive is the set-up the page is read after
	_, err := testhelper.Module[*topicarchiving.UseCase](env).Archive(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TopicPromotionsID)
	require.NoError(t, err)
	return idle.ID
}

func TestThePageOffersTheLinksOwnTopicWhenItWasArchivedSinceAndNoOtherArchivedOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	archivedPromotions(t, env)
	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Topic(fixtures.TopicPromotionsID))
	visitor := env.SiteAnonymous(t)

	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSendingSource(topicSource(fixtures.TopicPromotionsID)), page.FirstAction)
	_, ok := topicOf(page, fixtures.TopicPromotionsID)
	assert.True(t, ok, "the link's own Topic is offered")
	_, ok = topicOf(page, fixtures.TopicArchivedID)
	assert.False(t, ok, "another archived Topic stays unlisted")

	// test writes: the Preference page's opt-out is the operation under test, for the archived Topic of the link.
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	optedOut, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribes.FromSource(sendingsource.Topic(fixtures.TopicPromotionsID))).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, optedOut)
}

func TestAnAutomationOfAnArchivedTopicTheWorkspaceLeftIsCovered(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	idle := archivedPromotions(t, env)
	topicToken := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Topic(fixtures.TopicPromotionsID))
	visitor := env.SiteAnonymous(t)
	// test writes: the Preference page's opt-out is the operation under test, for the Topic that was archived since.
	_, err := visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: topicToken})
	require.NoError(t, err)

	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Automation(idle))
	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	_, ok := topicOf(page, fixtures.TopicPromotionsID)
	assert.False(t, ok, "the archived Topic is not listed")
	covered := lo.Filter(page.Sources, func(c siteapi.SitePreferenceSource, _ int) bool { return c.Source == automationSource(idle) })
	assert.Equal(t, []bool{true}, lo.Map(covered, func(c siteapi.SitePreferenceSource, _ int) bool { return c.Covered }))
}

func TestAWorkspaceWithNoTopicShowsThePageAsBefore(t *testing.T) {
	env := testhelper.Setup(t)
	token := preferenceToken(t, env, channels.Email, fixtures.SuppressionTyrellNoContactDestination, fixtures.TyrellID, sendingsource.Broadcasts())

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	assert.Empty(t, page.Topics)
	assert.Equal(t, []siteapi.SendingSource{
		{Kind: siteapi.SendingSourceKindBroadcasts}, {Kind: siteapi.SendingSourceKindEverything},
	}, lo.Map(page.Sources, func(c siteapi.SitePreferenceSource, _ int) siteapi.SendingSource { return c.Source }))
}

// The one-click of a Broadcast's message sent under a Topic (ADR 0276) leaves the Topic and not
// Broadcasts, and the Broadcast's report counts the unsubscribe, through the endpoint.
func TestAOneClickOfABroadcastMessageUnderATopicIsCountedByTheBroadcastReport(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	broadcastID := int64(fixtures.BroadcastSentUntrackedID)
	before := figures(t, env, broadcastID)
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Topic(fixtures.TopicPromotionsID), Destination: alice.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: alice.ID, BroadcastID: broadcastID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID,
	})

	resp := env.Serve(httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil))
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})

	assert.Equal(t, http.StatusNoContent, resp.Code)
	left, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.DestinationEQ(alice.Email.String()),
		unsubscribes.FromSource(sendingsource.Topic(fixtures.TopicPromotionsID)),
	).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, left, "the Topic is left")
	stayed, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.DestinationEQ(alice.Email.String()),
		unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, stayed, "Broadcasts are not left by it")
	after := figures(t, env, broadcastID)
	assert.Equal(t, before.Unsubscribed+1, after.Unsubscribed, "the Broadcast's report counts it")
}
