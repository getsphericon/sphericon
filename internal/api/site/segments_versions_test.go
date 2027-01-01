package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// renewalDue is the Condition of the first version of SegmentRenewalAudience; its second is everyContact.
const renewalDue = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"renewal-due","operator":"has"}]}`

// A new Segment has version 1 of its Condition (ADR 0316).
func TestSiteSegmentsCreateMakesVersionOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))

	created, err := john.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VersionNumber(1), created.Version)
}

// A save that changes the Condition makes the next version (ADR 0316).
func TestSiteSegmentSaveOfAnotherConditionMakesTheNextVersion(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, taggedVip))

	updated, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VersionNumber(2), updated.Version)
}

// A rename makes no version, and still moves the Revision (ADR 0316).
func TestSiteSegmentRenameMakesNoVersion(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.OptSegmentConditionInput{}

	renamed, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VersionNumber(1), renamed.Version)
	assert.Equal(t, siteapi.Revision(2), renamed.Revision)
}

// A save of the Condition the Segment has makes no version, spelled otherwise or not (ADR 0316).
func TestSiteSegmentSaveOfTheSameConditionMakesNoVersion(t *testing.T) {
	for name, same := range map[string]string{
		"spelled the same":     proPlan,
		"with keys rearranged": `{"entries":[{"test":{"value":"pro","operator":"eq","kind":"text"},"key":"plan","kind":"customField"}],"combinator":"and","kind":"group"}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
			form := fakeSegmentForm(t, gofakeit.New(1))
			form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, same))

			saved, err := john.SiteSegmentsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.VersionNumber(1), saved.Version)
		})
	}
}

// Neither an archive nor an unarchive makes a version (ADR 0316).
func TestSiteSegmentArchiveAndUnarchiveMakeNoVersion(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	t.Run("an archive", func(t *testing.T) {
		params := siteapi.SiteSegmentsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRenewalAudienceID)}

		archived, err := john.SiteSegmentsArchive(t.Context(), params)

		require.NoError(t, err)
		assert.Equal(t, siteapi.VersionNumber(2), archived.Version)
	})

	t.Run("an unarchive", func(t *testing.T) {
		params := siteapi.SiteSegmentsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}

		restored, err := john.SiteSegmentsUnarchive(t.Context(), params)

		require.NoError(t, err)
		assert.Equal(t, siteapi.VersionNumber(1), restored.Version)
	})
}

// The versions read newest first, each with its Condition (ADR 0316).
func TestSiteSegmentVersionsList(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentVersionsListParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRenewalAudienceID)}

	page, err := john.SiteSegmentVersionsList(t.Context(), params)

	require.NoError(t, err)
	numbers := lo.Map(page.Items, func(v siteapi.SegmentVersionResource, _ int) siteapi.VersionNumber { return v.Number })
	require.Equal(t, []siteapi.VersionNumber{2, 1}, numbers)
	second := testhelper.JSONOf(t, &page.Items[0].Condition)
	assert.JSONEq(t, everyContact, second)
	first := testhelper.JSONOf(t, &page.Items[1].Condition)
	assert.JSONEq(t, renewalDue, first)
}

func TestSiteSegmentVersionsListPages(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentVersionsListParams{
		WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRenewalAudienceID),
		PageSize: siteapi.NewOptInt32(1), Page: siteapi.NewOptInt32(2),
	}

	page, err := john.SiteSegmentVersionsList(t.Context(), params)

	require.NoError(t, err)
	numbers := lo.Map(page.Items, func(v siteapi.SegmentVersionResource, _ int) siteapi.VersionNumber { return v.Number })
	assert.Equal(t, []siteapi.VersionNumber{1}, numbers)
}

// A version names the author of the save that made it (ADR 0316).
func TestSiteSegmentVersionNamesItsAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteSegmentVersionsGetParams{WorkspaceID: eid(fixtures.SegStatesID), SegmentID: eid(fixtures.SegmentStatesAuthoredID), Number: 2}

	version, err := sam.SiteSegmentVersionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AuthorKindUser, version.Author.Value.Kind)
	assert.Equal(t, fixtures.SegStatesAdminName, version.Author.Value.User.Value.Name)
}

func TestSiteSegmentVersionsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentVersionsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRenewalAudienceID), Number: 1}

	version, err := john.SiteSegmentVersionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VersionNumber(1), version.Number)
	condition := testhelper.JSONOf(t, &version.Condition)
	assert.JSONEq(t, renewalDue, condition)
}

func TestSiteSegmentVersionOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentVersionsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentGlobexID), Number: 1}

	_, err := john.SiteSegmentVersionsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
