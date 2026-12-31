package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Manual suppression CRUD: create (normalized + idempotent), list, delete.
func TestSiteSuppressionsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	// Create normalizes the destination and defaults the reason to manual.
	created, err := c.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{Destination: "Blocked@Example.com"},
		siteapi.SiteSuppressionsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created
	assert.Equal(t, "blocked@example.com", res.Destination)
	assert.True(t, res.ContactID.Null)
	assert.Equal(t, siteapi.SuppressionReasonManual, res.Reason)

	// Suppressing the same destination again is idempotent (no duplicate).
	again, err := c.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{Destination: "blocked@example.com"},
		siteapi.SiteSuppressionsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	againRes := again
	assert.Equal(t, res.ID, againRes.ID, "idempotent: same entry returned")

	// The row is persisted under the workspace (selected from the DB by its key).
	exists, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.AcmeID), suppression.Destination("blocked@example.com")).
		Exist(ctx)
	require.NoError(t, err)
	assert.True(t, exists, "created suppression is persisted")

	// Lifting keeps the row, stamped, and the destination is no longer refused.
	err = c.SiteSuppressionsDelete(ctx, siteapi.SiteSuppressionsDeleteParams{WorkspaceID: workspaceID, SuppressionID: res.ID})
	require.NoError(t, err)

	row, err := env.Unscoped.Suppression.Get(ctx, testhelper.Key(res.ID))
	require.NoError(t, err)
	assert.NotNil(t, row.LiftedAt, "the lifted row stays with its lift time")
	verdict, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: "blocked@example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.AddressNotVerified, verdict.Reason, "a lifted destination is held back only for being unverified")

	// Lifting it a second time is not-found.
	err = c.SiteSuppressionsDelete(ctx, siteapi.SiteSuppressionsDeleteParams{WorkspaceID: workspaceID, SuppressionID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// Suppressing the destination again makes a new, active row.
	renewedRes, err := c.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{Destination: "blocked@example.com"},
		siteapi.SiteSuppressionsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	assert.NotEqual(t, res.ID, renewedRes.ID, "a lifted row is not reused")
	assert.True(t, renewedRes.LiftedAt.Null, "the new row is active")
}

// The list shows active Suppressions by default and the lifted ones with lifted=true.
func TestSiteSuppressionsListHidesLiftedRows(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	activeList, err := c.SiteSuppressionsList(ctx, siteapi.SiteSuppressionsListParams{WorkspaceID: workspaceID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	for _, item := range activeList.Items {
		assert.NotEqual(t, testhelper.EID[siteapi.EntityID](int64(fixtures.SuppressionLiftedID)), item.ID, "a lifted row is hidden by default")
	}

	lifted, err := c.SiteSuppressionsList(ctx, siteapi.SiteSuppressionsListParams{WorkspaceID: workspaceID, Lifted: siteapi.NewOptBool(true)})
	require.NoError(t, err)
	liftedList := lifted
	liftedIDs := lo.Map(liftedList.Items, func(item siteapi.SiteSuppressionResource, _ int) siteapi.EntityID { return item.ID })
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](int64(fixtures.SuppressionLiftedID))}, liftedIDs)
	assert.False(t, liftedList.Items[0].LiftedAt.Null)

	err = c.SiteSuppressionsDelete(ctx, siteapi.SiteSuppressionsDeleteParams{WorkspaceID: workspaceID, SuppressionID: testhelper.EID[siteapi.EntityID](int64(fixtures.SuppressionLiftedID))})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "an already lifted row is not found")
}

func TestSiteSuppressionsListLinksTheAssociatedContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	page, err := c.SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	item, found := lo.Find(page.Items, func(item siteapi.SiteSuppressionResource) bool {
		return item.Destination == fixtures.ContactExportSubjectEmail
	})
	require.True(t, found)
	assert.Equal(t, siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)), item.ContactID)
}

// Suppressions are workspace-scoped: an unowned workspaceID is a 404.
func TestSiteSuppressionsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A blank destination is refused on its field, with the message the module's refusal carries.
func TestSiteSuppressionsRefuseABlankDestinationOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSuppressionsCreate(t.Context(), &siteapi.SiteCreateSuppressionInput{Destination: "   "},
		siteapi.SiteSuppressionsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "invalid destination", testhelper.SiteMessage(refused))
	assert.Equal(t, map[string]string{"destination": "invalid destination"}, map[string]string(refused.Fields))
}
