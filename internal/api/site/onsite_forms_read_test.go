package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Gable lists On-site forms of both purposes and every priority, the high banner live while its draft became
// a low-priority form, and holds one archived form (fixtures/onsite_forms.yml).

func TestSiteOnsiteFormsGetReadsADraft(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteOnsiteFormsGetParams{WorkspaceID: eid(fixtures.AcmeID), OnsiteFormID: eid(fixtures.OnsiteFormAcmeGraceID)}

	form, err := mary.SiteOnsiteFormsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.OnsiteFormAcmeGraceID), form.ID)
	assert.Equal(t, "Form under test", form.Name)
	assert.Equal(t, siteapi.SiteOnsiteFormFormatPopup, form.Format)
	assert.Equal(t, siteapi.SiteOnsiteFormActivityStateInactive, form.ActivityState)
	assert.True(t, form.ArchivedAt.Null)
	assert.True(t, form.LiveVersion.Null)
	assert.Equal(t, int32(1), form.DraftVersion.Value)
	assert.True(t, form.Definition.Set)
}

func TestSiteOnsiteFormsGetTellsABannerFromAForm(t *testing.T) {
	env := testhelper.Setup(t)
	grace := env.SiteActor(t, fixtures.GableOwnerGraceEmail)
	params := siteapi.SiteOnsiteFormsGetParams{WorkspaceID: eid(fixtures.GableID), OnsiteFormID: eid(fixtures.OnsiteFormGableLowBannerID)}

	banner, err := grace.SiteOnsiteFormsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOnsiteFormPurposeNotice, banner.Purpose)
}

// Another Workspace's form is not found, nor is its review.
func TestSiteOnsiteFormsGetHidesAnotherWorkspacesForm(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteOnsiteFormsGetParams{WorkspaceID: eid(fixtures.GlobexID), OnsiteFormID: eid(fixtures.OnsiteFormAcmeGraceID)}

	_, err := jane.SiteOnsiteFormsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteOnsiteFormsReviewHidesAnotherWorkspacesForm(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: eid(fixtures.GlobexID), OnsiteFormID: eid(fixtures.OnsiteFormAcmeGraceID)}

	_, err := jane.SiteOnsiteFormsReview(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The list is the kept forms, the newest first, or the archived ones; a purpose, a priority and a name
// narrow or order it. A published form is listed as its live version, whatever its draft has become.
func TestSiteOnsiteFormsList(t *testing.T) {
	byPriority := siteapi.NewOptSiteOnsiteFormsSort(siteapi.SiteOnsiteFormsSortPriority)
	for name, tc := range map[string]struct {
		params siteapi.SiteOnsiteFormsListParams
		want   []string
	}{
		"every kept form": {
			siteapi.SiteOnsiteFormsListParams{},
			[]string{"High banner", "Normal form", "High form", "Low banner"},
		},
		"the archived ones": {
			siteapi.SiteOnsiteFormsListParams{Archived: siteapi.NewOptBool(true)},
			[]string{"Retired form"},
		},
		"by a part of the name in any case": {
			siteapi.SiteOnsiteFormsListParams{Search: siteapi.NewOptString("LOW ban")},
			[]string{"Low banner"},
		},
		"the high priority first": {
			siteapi.SiteOnsiteFormsListParams{Sort: byPriority},
			[]string{"High banner", "High form", "Normal form", "Low banner"},
		},
		"the low priority first": {
			siteapi.SiteOnsiteFormsListParams{Sort: byPriority, Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc)},
			[]string{"Low banner", "Normal form", "High banner", "High form"},
		},
		"the banners": {
			siteapi.SiteOnsiteFormsListParams{Purpose: []siteapi.SiteOnsiteFormPurpose{siteapi.SiteOnsiteFormPurposeNotice}},
			[]string{"High banner", "Low banner"},
		},
		"the forms that ask": {
			siteapi.SiteOnsiteFormsListParams{Purpose: []siteapi.SiteOnsiteFormPurpose{siteapi.SiteOnsiteFormPurposeCapture}},
			[]string{"Normal form", "High form"},
		},
		"the second page of the order by priority": {
			siteapi.SiteOnsiteFormsListParams{Sort: byPriority, Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1)},
			[]string{"High form"},
		},
		"the second page of the banners": {
			siteapi.SiteOnsiteFormsListParams{
				Purpose: []siteapi.SiteOnsiteFormPurpose{siteapi.SiteOnsiteFormPurposeNotice},
				Page:    siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1),
			},
			[]string{"Low banner"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			grace := env.SiteActor(t, fixtures.GableOwnerGraceEmail)
			params := tc.params
			params.WorkspaceID = eid(fixtures.GableID)

			forms, err := grace.SiteOnsiteFormsList(t.Context(), params)

			require.NoError(t, err)
			names := lo.Map(forms.Items, func(form siteapi.SiteOnsiteFormListItem, _ int) string { return form.Name })
			assert.Equal(t, tc.want, names)
		})
	}
}

// Archiving keeps the draft: the form moves to the archived list (the table above), its versions stay.
func TestSiteOnsiteFormsArchiveKeepsTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteOnsiteFormsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), OnsiteFormID: eid(fixtures.OnsiteFormAcmeGraceID)}

	_, err := mary.SiteOnsiteFormsArchive(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.OnsiteForm.GetX(t.Context(), fixtures.OnsiteFormAcmeGraceID)
	assert.NotNil(t, stored.ArchivedAt)
	version := env.Unscoped.OnsiteFormVersion.Query().Where(onsiteformversion.OnsiteFormID(fixtures.OnsiteFormAcmeGraceID)).OnlyX(t.Context())
	assert.Equal(t, definitionstate.PublicationStateDraft, version.PublicationState)
}

// Restoring leaves the form inactive.
func TestSiteOnsiteFormsUnarchiveLeavesTheFormInactive(t *testing.T) {
	env := testhelper.Setup(t)
	grace := env.SiteActor(t, fixtures.GableOwnerGraceEmail)
	params := siteapi.SiteOnsiteFormsUnarchiveParams{WorkspaceID: eid(fixtures.GableID), OnsiteFormID: eid(fixtures.OnsiteFormGableArchivedID)}

	_, err := grace.SiteOnsiteFormsUnarchive(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.OnsiteForm.GetX(t.Context(), fixtures.OnsiteFormGableArchivedID)
	assert.Nil(t, stored.ArchivedAt)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}
