package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An email link for a Topic records the Topic opt-out, and the Preference page names the Topic.

// Leaving is a Workspace of rows: Offers, Updates and News are kept Topics, Spring offers and Winter
// offers archived ones; an Automation runs under Offers, Spring offers and News. One Contact has left
// Offers and Spring offers, the other is in the Enrollments of Offers and News and left nothing.

// leavingToken is the token a link of the source carries to the Contact of Leaving.
func leavingToken(t *testing.T, env *testhelper.TestEnv, destination string, source sendingsource.Source) string {
	t.Helper()
	return preferenceToken(t, env, channels.Email, destination, fixtures.LeavingID, source)
}

func TestAOneClickOptOutOfATopicKeepsEnrollmentsActive(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Topic(fixtures.TopicLeavingOffersID), Destination: fixtures.ContactLeavingReadsEmail,
		WorkspaceID: fixtures.LeavingID, ContactID: fixtures.ContactLeavingReadsID,
	}), nil)
	resp := env.Serve(req)

	assert.Equal(t, http.StatusNoContent, resp.Code)
	left := leftTopics(t, env, fixtures.ContactLeavingReadsEmail)
	assert.Equal(t, []int64{fixtures.TopicLeavingOffersID}, left, "the Topic is left")
	runs := env.Unscoped.AutomationRun.Query().Where(automationrun.ContactID(fixtures.ContactLeavingReadsID)).AllX(ctx)
	states := lo.SliceToMap(runs, func(r *ent.AutomationRun) (int64, runstate.ProgressState) { return r.AutomationID, r.ProgressState })
	assert.Equal(t, map[int64]runstate.ProgressState{
		fixtures.AutomationLeavingOffersID: runstate.ProgressStateActive,
		fixtures.AutomationLeavingNewsID:   runstate.ProgressStateActive,
	}, states, "the Enrollments of the Topic and of another one stay active")
}

// leftTopics are the Topics the address of Leaving has left.
func leftTopics(t *testing.T, env *testhelper.TestEnv, destination string) []int64 {
	t.Helper()
	rows := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.LeavingID), unsubscribe.DestinationEQ(destination)).AllX(t.Context())
	return lo.Map(rows, func(r *ent.Unsubscribe, _ int) int64 { return lo.FromPtr(r.TopicID) })
}

// preferenceToken is the token a link of the Destination and the source carries, which the Preference
// page reads (TestFollowingAnUnsubscribeLinkRecordsNothing).
func preferenceToken(t *testing.T, env *testhelper.TestEnv, channel channels.Channel, destination string, workspaceID int64, source sendingsource.Source) string {
	t.Helper()
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channel, Source: source, Destination: destination, WorkspaceID: workspaceID,
	})
	return strings.TrimPrefix(path, paths.UnsubscribeEndpoint.Link("").String())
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
	token := leavingToken(t, env, fixtures.ContactLeavingReadsEmail, sendingsource.Automation(fixtures.AutomationLeavingOffersID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	listed := lo.Map(page.Topics, func(topic siteapi.SitePreferenceTopic, _ int) siteapi.SendingSource { return topic.Source.Source })
	assert.ElementsMatch(t, []siteapi.SendingSource{
		topicSource(fixtures.TopicLeavingOffersID), topicSource(fixtures.TopicLeavingUpdatesID), topicSource(fixtures.TopicLeavingNewsID),
	}, listed, "every kept Topic, one the person never received from too, and no archived one")
	offers, ok := topicOf(page, fixtures.TopicLeavingOffersID)
	require.True(t, ok)
	assert.Equal(t, siteapi.NewOptString(fixtures.TopicLeavingOffersName), offers.Source.PublicName)
	assert.Equal(t, siteapi.SitePreferenceSourceStateReceiving, offers.Source.State)
	require.NotEmpty(t, offers.Automations)
	assert.Equal(t, automationSource(fixtures.AutomationLeavingOffersID), offers.Automations[0].Source)
	assert.NotEqual(t, fixtures.AutomationLeavingOffersName, offers.Automations[0].PublicName.Value, "the internal name is not published")
	updates, ok := topicOf(page, fixtures.TopicLeavingUpdatesID)
	require.True(t, ok)
	assert.Empty(t, updates.Automations)
	sources := lo.Map(page.Sources, func(c siteapi.SitePreferenceSource, _ int) siteapi.SendingSourceKind { return c.Source.Kind })
	assert.NotContains(t, sources, siteapi.SendingSourceKindTopic, "a Topic is listed under topics, not beside the Broadcasts")
	assert.NotContains(t, sources, siteapi.SendingSourceKindAutomation, "an Automation of a Topic is not listed on its own")
}

func TestLeavingATopicFromThePageOptsOutOfTheTopic(t *testing.T) {
	env := testhelper.Setup(t)
	token := leavingToken(t, env, fixtures.ContactLeavingReadsEmail, sendingsource.Automation(fixtures.AutomationLeavingOffersID))
	visitor := env.SiteAnonymous(t)

	// test writes: the Preference page's opt-out is the operation under test, and the Topic is one the link is not of.
	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{
		Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.TopicLeavingOffersID)),
	})}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	left := leftTopics(t, env, fixtures.ContactLeavingReadsEmail)
	assert.Equal(t, []int64{fixtures.TopicLeavingOffersID}, left)
}

func TestThePageShowsALeftTopicCoveringWhatIsUnderIt(t *testing.T) {
	env := testhelper.Setup(t)
	token := leavingToken(t, env, fixtures.ContactLeavingLeftEmail, sendingsource.Automation(fixtures.AutomationLeavingOffersID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	offers, ok := topicOf(page, fixtures.TopicLeavingOffersID)
	require.True(t, ok)
	assert.Equal(t, siteapi.SitePreferenceSourceStateOptedOut, offers.Source.State)
	require.NotEmpty(t, offers.Automations)
	assert.True(t, offers.Automations[0].Covered)
}

func TestThePageOffersTheLinksOwnTopicWhenItWasArchivedSinceAndNoOtherArchivedOne(t *testing.T) {
	env := testhelper.Setup(t)
	token := leavingToken(t, env, fixtures.ContactLeavingReadsEmail, sendingsource.Topic(fixtures.TopicLeavingSpringID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSendingSource(topicSource(fixtures.TopicLeavingSpringID)), page.FirstAction)
	_, ok := topicOf(page, fixtures.TopicLeavingSpringID)
	assert.True(t, ok, "the link's own Topic is offered")
	_, ok = topicOf(page, fixtures.TopicLeavingWinterID)
	assert.False(t, ok, "another archived Topic stays unlisted")
}

func TestTheFirstActionLeavesTheArchivedTopicOfTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	token := leavingToken(t, env, fixtures.ContactLeavingReadsEmail, sendingsource.Topic(fixtures.TopicLeavingSpringID))
	visitor := env.SiteAnonymous(t)

	// test writes: the Preference page's opt-out is the operation under test, for the archived Topic of the link.
	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	left := leftTopics(t, env, fixtures.ContactLeavingReadsEmail)
	assert.Equal(t, []int64{fixtures.TopicLeavingSpringID}, left)
}

func TestAnAutomationOfAnArchivedTopicTheWorkspaceLeftIsCovered(t *testing.T) {
	env := testhelper.Setup(t)
	token := leavingToken(t, env, fixtures.ContactLeavingLeftEmail, sendingsource.Automation(fixtures.AutomationLeavingSpringID))

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	_, ok := topicOf(page, fixtures.TopicLeavingSpringID)
	assert.False(t, ok, "the archived Topic is not listed")
	covered := lo.Filter(page.Sources, func(c siteapi.SitePreferenceSource, _ int) bool {
		return c.Source == automationSource(fixtures.AutomationLeavingSpringID)
	})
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
