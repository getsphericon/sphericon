package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A Topic's opt-out (ADR 0276) ends the Contact's active Enrollments in every Automation of the
// Topic, in the opt-out's transaction, and the confirmation page says the Topic's name.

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

func TestAOneClickOptOutOfATopicExitsTheEnrollmentsOfAllItsAutomations(t *testing.T) {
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
		assert.Equal(t, automationrun.ProgressStateExited, env.Unscoped.AutomationRun.GetX(ctx, id).ProgressState, "the Enrollment %d of the Topic is exited", id)
	}
	for _, run := range welcome {
		assert.Equal(t, run.ProgressState, env.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState, "an Automation of another Topic keeps its Enrollment")
	}
}

func TestTheConfirmationPageOfATopicLinkSaysItsNameAndTheLinkOfNoTopicDoesNot(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	pageOf := func(source sendingsource.Source) url.Values {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
			Channel: channels.Email, Source: source, Destination: alice.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: alice.ID,
		}), nil)
		resp := env.Serve(req)
		require.Equal(t, http.StatusSeeOther, resp.Code)
		loc, err := url.Parse(resp.Header().Get("Location"))
		require.NoError(t, err)
		return loc.Query()
	}

	topic := pageOf(sendingsource.Topic(fixtures.TopicPromotionsID))
	assert.Equal(t, fixtures.TopicPromotionsName, topic.Get("topic"))
	assert.NotEmpty(t, topic.Get("all"), "everything stays one click further")
	assert.Empty(t, pageOf(sendingsource.Automation(fixtures.AutomationTagOnEngagementID)).Get("topic"))
}
