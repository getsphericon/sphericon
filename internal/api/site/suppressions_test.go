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
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// A Suppression a member adds is of the normalized destination, for the manual reason, on email when
// no Channel is given, and nothing more is sent there.
func TestSiteSuppressionsCreateSuppressesTheNormalizedDestination(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSuppressionForm(gofakeit.New(1))
	form.Channel = siteapi.OptSuppressionChannel{}
	form.Destination = "Blocked@Example.com"

	created, err := john.SiteSuppressionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SuppressionChannelEmail, created.Channel)
	assert.Equal(t, "blocked@example.com", created.Destination)
	assert.True(t, created.ContactID.Null)
	assert.Equal(t, siteapi.SuppressionReasonManual, created.Reason)
	next := nextSend(t, env, channels.Email, "blocked@example.com", sendingsource.Broadcasts())
	assert.Equal(t, skipreason.Suppressed, next.Reason)
}

// Suppressing a suppressed destination again answers with the entry that stands.
func TestSiteSuppressionsCreateAnswersWithTheStandingEntry(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSuppressionForm(gofakeit.New(1))
	form.Destination = "ghost@codebasics.dev"

	again, err := john.SiteSuppressionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.SuppressionGhostBounceID), again.ID)
	assert.Equal(t, siteapi.SuppressionReasonBounce, again.Reason)
}

// Suppressing a destination whose Suppression was lifted makes a new, active row.
func TestSiteSuppressionsCreateDoesNotReuseALiftedRow(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSuppressionForm(gofakeit.New(1))
	form.Destination = "lifted@codebasics.dev"

	renewed, err := john.SiteSuppressionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.NotEqual(t, eid(fixtures.SuppressionLiftedID), renewed.ID)
	assert.True(t, renewed.LiftedAt.Null, "the new row is active")
}

// Lifting keeps the row, stamped, and the destination is no longer refused.
func TestSiteSuppressionsDeleteLiftsTheSuppression(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SuppressionID: eid(fixtures.SuppressionGhostBounceID)}

	err := john.SiteSuppressionsDelete(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.Suppression.GetX(t.Context(), fixtures.SuppressionGhostBounceID)
	assert.NotNil(t, row.LiftedAt, "the lifted row stays with its lift time")
	next := nextSend(t, env, channels.Email, "ghost@codebasics.dev", sendingsource.Broadcasts())
	assert.Equal(t, skipreason.AddressNotVerified, next.Reason, "a lifted destination is held back only for being unverified")
}

func TestSiteSuppressionsDeleteOfALiftedSuppressionIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SuppressionID: eid(fixtures.SuppressionLiftedID)}

	err := john.SiteSuppressionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// suppressionIDs are the ids of a page's Suppressions, in their order.
func suppressionIDs(page *siteapi.SiteSuppressionsListOK) []siteapi.EntityID {
	return lo.Map(page.Items, func(item siteapi.SiteSuppressionResource, _ int) siteapi.EntityID { return item.ID })
}

// The list shows active Suppressions by default, the newest first, and the lifted ones with lifted=true.
// SqLists holds three active Suppressions, the Third the newest, and a lifted one.
func TestSiteSuppressionsListHoldsTheActiveOrTheLiftedRows(t *testing.T) {
	for name, tc := range map[string]struct {
		lifted siteapi.OptBool
		ids    []siteapi.EntityID
	}{
		"active": {ids: []siteapi.EntityID{eid(fixtures.SuppressionSqListsThirdID), eid(fixtures.SuppressionSqListsSecondID), eid(fixtures.SuppressionSqListsFirstID)}},
		"lifted": {lifted: siteapi.NewOptBool(true), ids: []siteapi.EntityID{eid(fixtures.SuppressionSqListsLiftedID)}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.SqOwnerEmail)
			params := siteapi.SiteSuppressionsListParams{WorkspaceID: eid(fixtures.SqListsID), Lifted: tc.lifted}

			page, err := owner.SiteSuppressionsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.ids, suppressionIDs(page))
			unlifted := lo.Filter(page.Items, func(item siteapi.SiteSuppressionResource, _ int) bool { return item.LiftedAt.Null == tc.lifted.Value })
			assert.Empty(t, unlifted, "a lifted row alone holds its lift time")
		})
	}
}

func TestSiteSuppressionsListLinksTheAssociatedContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsListParams{WorkspaceID: eid(fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100)}

	page, err := john.SiteSuppressionsList(t.Context(), params)

	require.NoError(t, err)
	item, found := lo.Find(page.Items, func(item siteapi.SiteSuppressionResource) bool {
		return item.Destination == fixtures.ContactExportSubjectEmail
	})
	require.True(t, found)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.ContactExportSubjectID)), item.ContactID)
}

// Suppressions are workspace-scoped: a Workspace the User is no member of is a 404.
func TestSiteSuppressionsListOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsListParams{WorkspaceID: eid(fixtures.SqListsID)}

	_, err := john.SiteSuppressionsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A blank destination is refused on its field, with the message the module's refusal carries.
func TestSiteSuppressionsCreateRefusesABlankDestinationOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSuppressionForm(gofakeit.New(1))
	form.Destination = "   "

	_, err := john.SiteSuppressionsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "invalid destination", testhelper.SiteMessage(refused))
	assert.Equal(t, map[string]string{"destination": "invalid destination"}, map[string]string(refused.Fields))
}
