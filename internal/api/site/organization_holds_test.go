package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/hold"
	"github.com/getsphericon/sphericon/ent/organizationhold"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

const (
	organizationHoldMessage = "The whole organization is paused."
	organizationHoldURL     = "https://account.example.test/resolve"
)

var staffActor = events.Actor{Kind: events.ActorStaff, ID: "1", Name: "Sam Staff"}

// setOnOrganizationInput is a hold an Edition sets on the Organization under key.
func setOnOrganizationInput(organizationID int64, key string) holds.SetOnOrganizationInput {
	return holds.SetOnOrganizationInput{
		OrganizationID: organizationID, Actor: staffActor,
		Hold: holds.SetInput{Key: key, SetBy: "service-a", Hold: holds.Input{
			ReasonCode: "review", Message: organizationHoldMessage, ActionURL: new(organizationHoldURL), ExpiresAt: time.Now().Add(time.Hour),
		}},
	}
}

// organizationHoldKeys are the keys of the holds stored on the Organization id.
func organizationHoldKeys(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	keys, err := env.Unscoped.OrganizationHold.Query().Where(organizationhold.OrganizationID(id)).
		Order(organizationhold.ByKey()).Select(organizationhold.FieldKey).Strings(t.Context())
	require.NoError(t, err)
	return keys
}

// tidewaterLive are Tidewater's Workspaces that are not deleted.
var tidewaterLive = []int64{fixtures.TidewaterMillID, fixtures.TidewaterForgeID, fixtures.TidewaterKilnID, fixtures.TidewaterQuarryID}

// holdActionsIn are the actions on holds each of the Workspaces ids recorded, and who made them.
func holdActionsIn(t *testing.T, env *testhelper.TestEnv, ids []int64) map[int64][]string {
	t.Helper()
	return lo.SliceToMap(ids, func(id int64) (int64, []string) {
		entries := env.AuditEntries(t, id, auditaction.HoldCreate, auditaction.HoldDelete)
		return id, lo.Map(entries, func(e *events.AuditEntry, _ int) string { return string(e.Action) + " by " + e.Actor.Name })
	})
}

// The link is for who has a role in the Organization, and the Owners to turn to are for who resolves holds
// in the Workspace.
func TestSiteWorkspacesGetShowsTheOrganizationsHoldByTheViewersRole(t *testing.T) {
	env := testhelper.Setup(t)
	owners := []string{fixtures.TidewaterOwnerIvyName, fixtures.TidewaterCoOwnerRuthName}

	for name, tc := range map[string]struct {
		email    string
		url      siteapi.NilSiteHoldActionURL
		contacts []string
	}{
		"an Organization Owner who is a Member": {fixtures.TidewaterCoOwnerRuthEmail, siteapi.NewNilSiteHoldActionURL(organizationHoldURL), []string{}},
		"a Workspace Owner without a role":      {fixtures.TidewaterManagerAbeEmail, siteapi.NilSiteHoldActionURL{Null: true}, owners},
		"an Admin":                              {fixtures.TidewaterAdminGusEmail, siteapi.NilSiteHoldActionURL{Null: true}, owners},
		"a Member":                              {fixtures.TidewaterMemberJoyEmail, siteapi.NilSiteHoldActionURL{Null: true}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			viewer := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

			mill, err := viewer.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			messages := lo.Map(mill.OrganizationHolds, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message })
			links := lo.Map(mill.OrganizationHolds, func(h siteapi.SiteOrganizationHold, _ int) siteapi.NilSiteHoldActionURL { return h.ActionURL })
			assert.Equal(t, []string{organizationHoldMessage}, messages)
			assert.Equal(t, []siteapi.NilSiteHoldActionURL{tc.url}, links)
			assert.Equal(t, tc.contacts, mill.OrganizationHoldContacts)
		})
	}
}

func TestSiteWorkspacesGetShowsNoHoldOfAnotherOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	acme, err := john.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, acme.OrganizationHolds)
	assert.Empty(t, acme.OrganizationHoldContacts)
}

func TestSiteOrganizationsListHoldsShowsThemToEitherRole(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationsListHoldsParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	for name, email := range map[string]string{
		"an Owner":         fixtures.TidewaterOwnerIvyEmail,
		"a Billing member": fixtures.TidewaterBillingCalEmail,
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, email)

			held, err := actor.SiteOrganizationsListHolds(t.Context(), params)

			require.NoError(t, err)
			messages := lo.Map(held, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message + " " + string(h.ActionURL.Value) })
			assert.Equal(t, []string{organizationHoldMessage + " " + organizationHoldURL}, messages)
		})
	}
}

// A person with no role is not told of the Organization.
func TestSiteOrganizationsListHoldsRefusesAPersonWithNoRole(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteOrganizationsListHoldsParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	_, err := abe.SiteOrganizationsListHolds(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteOrganizationsListHoldsIsEmptyWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationsListHoldsParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	held, err := ivy.SiteOrganizationsListHolds(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, held)
}

func TestSiteWorkspacesGetShowsNoOrganizationHoldWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	mill, err := abe.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, mill.OrganizationHolds)
}

// Mill and its Organization are each held under one key: that is two holds, and clearing the
// Organization's leaves the Workspace's. The change is recorded in every live Workspace.
func TestClearOnOrganizationLeavesAWorkspacesHoldOfTheSameKey(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*holds.Holds](env)
	in := holds.ClearOnOrganizationInput{
		OrganizationID: fixtures.TidewaterOrganizationID, Actor: staffActor, Hold: holds.ClearInput{Key: fixtures.OrganizationHoldTidewaterKey},
	}

	// test writes: clearing the Organization's hold is the operation under test
	_, err := module.ClearOnOrganization(t.Context(), in)

	require.NoError(t, err)
	ofOrganization := organizationHoldKeys(t, env, fixtures.TidewaterOrganizationID)
	assert.Empty(t, ofOrganization)
	ofMill, err := env.Unscoped.Hold.Query().Where(hold.WorkspaceID(fixtures.TidewaterMillID)).Select(hold.FieldKey).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.HoldTidewaterMillKey}, ofMill)
	recorded := holdActionsIn(t, env, append(tidewaterLive, fixtures.AcmeID))
	assert.Equal(t, map[int64][]string{
		fixtures.TidewaterMillID: {"hold.delete by Sam Staff"}, fixtures.TidewaterForgeID: {"hold.delete by Sam Staff"},
		fixtures.TidewaterKilnID: {"hold.delete by Sam Staff"}, fixtures.TidewaterQuarryID: {"hold.delete by Sam Staff"},
		fixtures.AcmeID: {},
	}, recorded)
}

func TestClearOfAWorkspacesHoldLeavesTheOrganizationsOfTheSameKey(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*holds.Holds](env)
	mill := scoped.New(env.DB, fixtures.TidewaterMillID)

	// test writes: clearing the Workspace's hold is the operation under test
	_, err := module.Clear(t.Context(), mill, holds.ClearInput{Key: fixtures.HoldTidewaterMillKey})

	require.NoError(t, err)
	ofMill, err := env.Unscoped.Hold.Query().Where(hold.WorkspaceID(fixtures.TidewaterMillID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, ofMill)
	ofOrganization := organizationHoldKeys(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{fixtures.OrganizationHoldTidewaterKey}, ofOrganization)
}

func TestSetOnOrganizationIsRecordedInEveryLiveWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*holds.Holds](env)
	in := setOnOrganizationInput(fixtures.TidewaterOrganizationID, "payment")

	// test writes: an Edition sets the hold, core has no endpoint for it, and what it records is under test
	_, err := module.SetOnOrganization(t.Context(), in)

	require.NoError(t, err)
	keys := organizationHoldKeys(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"payment", fixtures.OrganizationHoldTidewaterKey}, keys)
	recorded := holdActionsIn(t, env, append(tidewaterLive, fixtures.AcmeID))
	assert.Equal(t, map[int64][]string{
		fixtures.TidewaterMillID: {"hold.create by Sam Staff"}, fixtures.TidewaterForgeID: {"hold.create by Sam Staff"},
		fixtures.TidewaterKilnID: {"hold.create by Sam Staff"}, fixtures.TidewaterQuarryID: {"hold.create by Sam Staff"},
		fixtures.AcmeID: {},
	}, recorded)
}

func TestSetOnOrganizationFindsNoDeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*holds.Holds](env)
	in := setOnOrganizationInput(fixtures.ReedOrganizationID, "late")

	// test writes: the hold's refusal is under test
	_, err := module.SetOnOrganization(t.Context(), in)

	require.ErrorIs(t, err, organizations.ErrNotFound)
	keys := organizationHoldKeys(t, env, fixtures.ReedOrganizationID)
	assert.Empty(t, keys)
}

func TestSiteWorkspacesCreateDuringTheOrganizationsHoldIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	finn := env.SiteActor(t, fixtures.FjordOwnerFinnEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))

	created, err := finn.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	messages := lo.Map(created.OrganizationHolds, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message })
	assert.Equal(t, []string{organizationHoldMessage}, messages)
	stored := env.DB.Workspace.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, new(int64(fixtures.FjordOrganizationID)), stored.OrganizationID)
}

// Fjord Floats was created while Fjord was on hold, and has all it needs to send.
func TestExternalEmailsSendOfAWorkspaceCreatedDuringTheOrganizationsHoldIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	floats := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.FjordFloatsTokenPrefix, fixtures.FjordFloatsTokenSecret))
	form := fakeTransactionalEmailForm(gofakeit.New(1), fixtures.TemplateFjordFloatsReceiptID)

	// test writes: the send is the operation under test
	_, err := floats.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "the message was not sent: sending is on hold for this workspace", refused.Detail.Value)
}
