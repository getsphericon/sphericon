package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The targets of a Step that enrolls in another Automation are searched by name, ignoring case, and
// paged. The Step's own Automation is none of them; a Rule has no source Automation, so there it is.
func TestSiteEnrollmentTargetsSearchPages(t *testing.T) {
	source := siteapi.NewOptEntityID(eid(fixtures.EnrollmentTargetSourceID))
	for name, tc := range map[string]struct {
		source siteapi.OptEntityID
		page   int32
		want   siteapi.EnrollmentTarget
		total  int32
	}{
		"first page":               {source, 1, siteapi.EnrollmentTarget{ID: eid(fixtures.EnrollmentTargetDraftDateID), Name: fixtures.EnrollmentTargetDraftDateName}, 2},
		"last page":                {source, 2, siteapi.EnrollmentTarget{ID: eid(fixtures.EnrollmentTargetLiveEventID), Name: fixtures.EnrollmentTargetLiveEventName}, 2},
		"last page with no source": {siteapi.OptEntityID{}, 3, siteapi.EnrollmentTarget{ID: eid(fixtures.EnrollmentTargetSourceID), Name: fixtures.EnrollmentTargetSourceName}, 3},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationEnrollmentTargetsListParams{
				WorkspaceID: eid(fixtures.EnrollmentTargetWorkspaceID), SourceAutomationID: tc.source,
				Search: siteapi.NewOptString("TARGET"), PageSize: siteapi.NewOptInt32(1), Page: siteapi.NewOptInt32(tc.page),
			}

			targets, err := dan.SiteAutomationEnrollmentTargetsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.EnrollmentTarget{tc.want}, targets.Items)
			assert.Equal(t, tc.total, targets.TotalItems)
			assert.Equal(t, tc.total, targets.TotalPages)
		})
	}
}

// A saved reference resolves to its name, with the reason it can enroll nobody when it has one.
func TestSiteEnrollmentTargetsResolveSavedReference(t *testing.T) {
	for name, tc := range map[string]struct {
		id, workspaceID int64
		named           string
		reason          siteapi.NilEnrollmentTargetUnavailableReason
	}{
		"draft date": {fixtures.EnrollmentTargetDraftDateID, fixtures.EnrollmentTargetWorkspaceID, fixtures.EnrollmentTargetDraftDateName, siteapi.NilEnrollmentTargetUnavailableReason{Null: true}},
		"live event": {fixtures.EnrollmentTargetLiveEventID, fixtures.EnrollmentTargetWorkspaceID, fixtures.EnrollmentTargetLiveEventName, siteapi.NilEnrollmentTargetUnavailableReason{Null: true}},
		"live date with a draft event": {fixtures.EnrollmentTargetLiveDateWithDraftID, fixtures.EnrollmentTargetWorkspaceID, fixtures.EnrollmentTargetLiveDateWithDraftName,
			siteapi.NewNilEnrollmentTargetUnavailableReason(siteapi.EnrollmentTargetUnavailableReasonDateTrigger)},
		"source Automation": {fixtures.EnrollmentTargetSourceID, fixtures.EnrollmentTargetWorkspaceID, fixtures.EnrollmentTargetSourceName,
			siteapi.NewNilEnrollmentTargetUnavailableReason(siteapi.EnrollmentTargetUnavailableReasonSelf)},
		"archived Automation": {fixtures.AutomationDuffArchivedID, fixtures.DuffID, fixtures.AutomationDuffArchivedName,
			siteapi.NewNilEnrollmentTargetUnavailableReason(siteapi.EnrollmentTargetUnavailableReasonArchived)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationEnrollmentTargetsGetParams{
				WorkspaceID: eid(tc.workspaceID), TargetID: eid(tc.id), SourceAutomationID: siteapi.NewOptEntityID(eid(fixtures.EnrollmentTargetSourceID)),
			}

			target, err := dan.SiteAutomationEnrollmentTargetsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, eid(tc.id), target.ID)
			assert.Equal(t, siteapi.Name(tc.named), target.Name)
			assert.Equal(t, tc.reason, target.UnavailableReason)
		})
	}
}

// An Automation of another Workspace is no target, though its Owner is the same person.
func TestSiteEnrollmentTargetsGetRefusesAnAutomationOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAutomationEnrollmentTargetsGetParams{WorkspaceID: eid(fixtures.EnrollmentTargetWorkspaceID), TargetID: eid(fixtures.AutomationDuffArchivedID)}

	_, err := dan.SiteAutomationEnrollmentTargetsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
