package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/hook"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestInstanceActivityRecordsAutomationCreatedWithAnUnpublishedDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	draft, err := john.SiteAutomationsCreate(t.Context(), fakeNewAutomationForm(gofakeit.New(1)), params)

	require.NoError(t, err)
	assert.True(t, draft.Live.IsNull())
	stored, err := env.Unscoped.Automation.Get(t.Context(), testhelper.Key(draft.ID))
	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.automation_created", UserID: fixtures.OwnerJohnID, SubjectID: userSubjectID(fixtures.OwnerJohnID), At: stored.CreatedAt.UTC(),
		Properties: map[string]any{"sourceWorkspaceId": string(eid(fixtures.AcmeID)), "automationId": string(draft.ID), "sourceOrganizationId": string(eid(fixtures.AcmeOrganizationID))},
	}}, recorded)
}

// An Automation whose draft fails to be written is not created, and no fact says it was.
func TestInstanceActivityRecordsNoAutomationWhoseCreationFailed(t *testing.T) {
	env := testhelper.Setup(t)
	env.DB.Use(hook.If(hook.FixedError(errors.New("failed to write the initial draft")), func(_ context.Context, m ent.Mutation) bool {
		return m.Type() == ent.TypeAutomationVersion && m.Op().Is(ent.OpCreate)
	}))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	form := fakeNewAutomationForm(gofakeit.New(1))

	_, err := john.SiteAutomationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	created, err := env.Unscoped.Automation.Query().
		Where(automation.WorkspaceID(fixtures.AcmeID), automation.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
	recorded := recordedActivity(t, env)
	assert.Empty(t, recorded)
}

// Each publish that changes what runs is a fact, and says whether the Automation ran before it.
func TestInstanceActivityRecordsEachSuccessfulAutomationPublish(t *testing.T) {
	for name, tc := range map[string]struct {
		automationID int64
		wasActive    bool
	}{
		"of its first version":                 {fixtures.AutomationWinBackID, false},
		"of a deactivated one, unchanged":      {fixtures.AutomationNotifySlackID, false},
		"of the next version of one that runs": {fixtures.AutomationWelcomeSeriesID, true},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := activityEnv(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(tc.automationID)}

			published, err := john.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.AutomationActivityStateActive, published.ActivityState)
			recorded := recordedActivity(t, env)
			assert.Equal(t, []activityFact{{
				Action: "instance_activity.automation_published", UserID: fixtures.OwnerJohnID, SubjectID: userSubjectID(fixtures.OwnerJohnID), At: clock.Now(),
				Properties: map[string]any{"sourceWorkspaceId": string(eid(fixtures.AcmeID)), "automationId": string(eid(tc.automationID)), "wasActive": tc.wasActive, "sourceOrganizationId": string(eid(fixtures.AcmeOrganizationID))},
			}}, recorded)
		})
	}
}

func TestInstanceActivityRecordsNoPublishThatChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationCourseCompletionID)}

	unchanged, err := john.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(1), unchanged.Revision)
	recorded := recordedActivity(t, env)
	assert.Empty(t, recorded)
}
