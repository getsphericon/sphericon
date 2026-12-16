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

	"github.com/getsphericon/sphericon/ent/automationrun"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
		assert.Equal(t, automationrun.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, id).ProgressState, "the Enrollment %d of the Topic stays active", id)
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
		TopicId: siteapi.NewOptEntityId(siteapi.EntityId(strconv.FormatInt(id, 10))),
	}
}

func automationSource(id int64) siteapi.SendingSource {
	return siteapi.SendingSource{
		Kind:         siteapi.SendingSourceKindAutomation,
		AutomationId: siteapi.NewOptEntityId(siteapi.EntityId(strconv.FormatInt(id, 10))),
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
	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Topic(fixtures.TopicPromotionsID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewOptSendingSource(topicSource(fixtures.TopicPromotionsID)), page.FirstAction)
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

func TestLeavingATopicFromThePageCoversWhatIsUnderItAndOffersNoReturnOfItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	inTopic(t, env, fixtures.TopicPromotionsID, fixtures.AutomationTagOnEngagementID)
	token := preferenceToken(t, env, channels.Email, alice.Email.String(), fixtures.AcmeID, sendingsource.Automation(fixtures.AutomationTagOnEngagementID))
	visitor := env.SiteAnonymous(t)

	// test writes: the Preference page's opt-out is the operation under test, and the Topic is one the person never received from.
	_, err := visitor.SitePublicPreferencesOptOut(ctx, &siteapi.SitePreferenceOptOutInput{Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{
		Kind: siteapi.SendingSourceKindTopic, TopicId: siteapi.NewOptEntityId(siteapi.EntityId(strconv.FormatInt(fixtures.TopicPromotionsID, 10))),
	})}, siteapi.SitePublicPreferencesOptOutParams{Token: token})
	require.NoError(t, err)

	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	promotions, ok := topicOf(page, fixtures.TopicPromotionsID)
	require.True(t, ok)
	assert.Equal(t, siteapi.SitePreferenceSourceStateOptedOut, promotions.Source.State)
	require.NotEmpty(t, promotions.Automations)
	assert.True(t, promotions.Automations[0].Covered)

	// test writes: the Preference page's return is the operation under test, refused for what a Topic covers.
	_, err = visitor.SitePublicPreferencesReturnToSource(ctx, &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{
		Kind: siteapi.SendingSourceKindAutomation, AutomationId: siteapi.NewOptEntityId(siteapi.EntityId(strconv.FormatInt(fixtures.AutomationTagOnEngagementID, 10))),
	}}, siteapi.SitePublicPreferencesReturnToSourceParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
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
