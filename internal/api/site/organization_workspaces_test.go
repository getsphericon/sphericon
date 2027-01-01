package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// gothamOrganizationID is Gotham Group (fixtures/organizations), the second Organization Dwight owns.
const gothamOrganizationID = 61

func organizationID(id int64) siteapi.EntityID { return eid(id) }

// workspaceLine is what the list says of a Workspace.
type workspaceLine struct {
	Name               string
	Owners             []string
	Suspended, Deleted bool
}

// workspaceNamesIn are the names of the Organization's Workspaces, oldest first.
func workspaceNamesIn(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	names, err := env.DB.Workspace.Query().Where(workspace.OrganizationID(id)).
		Order(ent.Asc(workspace.FieldID)).Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

func TestSiteOrganizationWorkspacesListAnswersEveryWorkspaceOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	list, err := ivy.SiteOrganizationWorkspacesList(t.Context(), params)

	require.NoError(t, err)
	lines := lo.Map(list, func(w siteapi.SiteOrganizationWorkspaceResource, _ int) workspaceLine {
		owners := lo.Map(w.Owners, func(o siteapi.SiteOrganizationWorkspaceOwner, _ int) string { return string(o.Email) })
		return workspaceLine{w.Name, owners, !w.SuspendedAt.Null, !w.DiscardedAt.Null}
	})
	assert.Equal(t, []workspaceLine{
		{"Tidewater Mill", []string{fixtures.TidewaterManagerAbeEmail}, false, false},
		{"Tidewater Forge", []string{fixtures.TidewaterManagerAbeEmail}, false, false},
		{"Tidewater Kiln", []string{fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterCoOwnerRuthEmail}, false, false},
		{"Tidewater Quarry", []string{fixtures.TidewaterManagerAbeEmail}, true, false},
		{"Tidewater Wharf", []string{fixtures.TidewaterManagerAbeEmail}, false, true},
	}, lines)
}

// Marsh has one Workspace, deleted.
func TestSiteOrganizationWorkspacesListSaysWhenADeletedWorkspaceIsErased(t *testing.T) {
	env := testhelper.Setup(t)
	eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)
	params := siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: eid(fixtures.MarshOrganizationID)}

	list, err := eda.SiteOrganizationWorkspacesList(t.Context(), params)

	require.NoError(t, err)
	windows := lo.Map(list, func(w siteapi.SiteOrganizationWorkspaceResource, _ int) time.Duration {
		return time.Time(w.EraseAt.Value).Sub(time.Time(w.DiscardedAt.Value))
	})
	assert.Equal(t, []time.Duration{30 * 24 * time.Hour}, windows)
}

func TestSiteOrganizationWorkspacesListRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteOrganizationWorkspacesList(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

// Dwight owns two Organizations and chooses one, Finn owns one, Mary owns none and names a new one; on
// selfhosted there is one, which nobody is asked about.
func TestSiteNewWorkspaceGetSaysWhereTheWorkspaceMayGo(t *testing.T) {
	for name, tc := range map[string]struct {
		mode          config.Mode
		email         string
		organizations []string
		nameRequired  bool
		suggested     string
	}{
		"an Owner of two":        {config.ModeSaaS, fixtures.DunderOwnerDwightEmail, []string{"Dunder Group", "Gotham Group"}, false, ""},
		"an Owner of one":        {config.ModeSaaS, fixtures.FjordOwnerFinnEmail, []string{"Fjord Group"}, false, ""},
		"an Owner of none":       {config.ModeSaaS, fixtures.MemberMaryEmail, []string{}, true, "Acme"},
		"a person on selfhosted": {config.ModeSelfHosted, fixtures.MemberMaryEmail, []string{}, false, ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			actor := env.SiteActor(t, tc.email)

			offer, err := actor.SiteNewWorkspaceGet(t.Context())

			require.NoError(t, err)
			choices := lo.Map(offer.Organizations, func(o siteapi.SiteNewWorkspaceOrganization, _ int) string { return o.Name })
			assert.Equal(t, tc.organizations, choices)
			assert.Equal(t, tc.nameRequired, offer.OrganizationNameRequired)
			assert.Equal(t, tc.suggested, offer.OrganizationName)
		})
	}
}

func TestSiteWorkspacesCreateGoesToAnExistingOrganization(t *testing.T) {
	for name, tc := range map[string]struct {
		mode         config.Mode
		email        string
		chosen       siteapi.OptEntityID
		organization int64
	}{
		"the one chosen of two":        {config.ModeSaaS, fixtures.DunderOwnerDwightEmail, siteapi.NewOptEntityID(eid(gothamOrganizationID)), gothamOrganizationID},
		"the only one the User owns":   {config.ModeSaaS, fixtures.OwnerJohnEmail, siteapi.OptEntityID{}, fixtures.AcmeOrganizationID},
		"the one a selfhosted one has": {config.ModeSelfHosted, fixtures.MemberMaryEmail, siteapi.OptEntityID{}, fixtures.AcmeOrganizationID},
		// A suspended Workspace in its deletion window holds no creation back.
		"beside a suspended Workspace that is deleted": {config.ModeSaaS, fixtures.MarshOwnerEdaEmail, siteapi.OptEntityID{}, fixtures.MarshOrganizationID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			actor := env.SiteActor(t, tc.email)
			form := fakeWorkspaceForm(gofakeit.New(1))
			form.OrganizationID = tc.chosen

			made, err := actor.SiteWorkspacesCreate(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, eid(tc.organization), made.Organization.Value.ID)
			stored := env.DB.Workspace.GetX(t.Context(), testhelper.Key(made.ID))
			assert.Equal(t, new(tc.organization), stored.OrganizationID)
		})
	}
}

// Mary is a member of Acme and of Globex and owns neither Organization, as a client of an agency.
func TestSiteWorkspacesCreateMakesAnOrganizationForWhoOwnsNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	form.OrganizationName = siteapi.NewOptName("Mary Studio")

	made, err := mary.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, "Mary Studio", made.Organization.Value.Name)
	owners := ownersOf(t, env, convert.Key(made.Organization.Value.ID))
	assert.Equal(t, []int64{fixtures.MemberMaryID}, owners)
	agency := workspaceNamesIn(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme"}, agency)
}

func TestSiteWorkspacesCreateAsksForTheOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	for name, tc := range map[string]struct{ email, field string }{
		"of an Owner of two":  {fixtures.DunderOwnerDwightEmail, "organizationId"},
		"of an Owner of none": {fixtures.MemberMaryEmail, "organizationName"},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeWorkspaceForm(gofakeit.New(1))

			_, err := actor.SiteWorkspacesCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, []string{tc.field}, fields)
			made, err := env.DB.Workspace.Query().Where(workspace.Name(string(form.Name))).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
		})
	}
}

func TestSiteWorkspacesCreateIntoAnOrganizationIsForItsOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	for name, tc := range map[string]struct {
		email        string
		organization int64
		status       int
	}{
		"a member of a Workspace of it": {fixtures.MemberMaryEmail, fixtures.AcmeOrganizationID, http.StatusNotFound},
		"a Billing member of it":        {fixtures.ProviderOnlyPiaEmail, fixtures.AcmeOrganizationID, http.StatusForbidden},
		"the former Owner of a deleted": {fixtures.ReedFormerOwnerUmaEmail, fixtures.ReedOrganizationID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeWorkspaceForm(gofakeit.New(1))
			form.OrganizationID = siteapi.NewOptEntityID(eid(tc.organization))

			_, err := actor.SiteWorkspacesCreate(t.Context(), form)

			testhelper.SiteRefusal(t, err, tc.status)
			made, err := env.DB.Workspace.Query().Where(workspace.Name(string(form.Name))).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
		})
	}
}

// A suspended sender does not go on from the next Workspace.
func TestOnSaaSNoWorkspaceIsCreatedBesideASuspendedOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))

	_, err := ivy.SiteWorkspacesCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeWorkspaceSuspendedInOrganization, refused.Code.Value)
	names := workspaceNamesIn(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"Tidewater Mill", "Tidewater Forge", "Tidewater Kiln", "Tidewater Quarry", "Tidewater Wharf"}, names)
}

// The suspension of Slate Yard refuses a creation beside it, and stops no sending of Slate Desk.
func TestExternalEmailsSendGoesOutBesideASuspendedWorkspace(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	desk := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.SlateDeskTokenPrefix, fixtures.SlateDeskTokenSecret))
	form := fakeTransactionalEmailForm(gofakeit.New(1), fixtures.TemplateSlateDeskReceiptID)

	// test writes: the send is the operation under test
	message, err := desk.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, message.DeliveryState)
}

func TestOnSelfHostedASuspendedWorkspaceRefusesNoCreation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	// test writes: a state no row can hold: a selfhosted Instance puts every new Workspace in its Organization
	// with the lowest id, Acme's, whoever creates it, so no other Organization can stand in; and a suspended
	// fixture Workspace in Acme's would refuse on saas every creation of its Owner
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
	require.NoError(t, err)

	made, err := mary.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.AcmeOrganizationID), made.Organization.Value.ID)
	stored := env.DB.Workspace.GetX(t.Context(), testhelper.Key(made.ID))
	assert.Equal(t, new(int64(fixtures.AcmeOrganizationID)), stored.OrganizationID)
}

func takeOwnership(t *testing.T, c *siteapi.Client, organization, workspaceID int64) error {
	t.Helper()
	// test writes: taking ownership is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationWorkspacesTakeOwnership(t.Context(), siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{
		OrganizationID: organizationID(organization), WorkspaceID: eid(workspaceID),
	})
}

// takingsOf is who took ownership of the Workspace as whom, as its Audit log says.
func takingsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, auditaction.MembershipTakeOwnership)
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind + " " + e.TargetName })
}

// Ivy is in no Workspace of Tidewater. Ruth is a member of Mill and a Deactivated admin of Forge.
func TestSiteOrganizationWorkspacesTakeOwnershipMakesTheCallerAnActiveOwner(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email               string
		userID, workspaceID int64
		source              membershipsource.Source
		recorded            string
	}{
		"of who is in no Workspace":   {fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterOwnerIvyID, fixtures.TidewaterKilnID, membershipsource.Organization, "user Ivy Calloway"},
		"of a member":                 {fixtures.TidewaterCoOwnerRuthEmail, fixtures.TidewaterCoOwnerRuthID, fixtures.TidewaterMillID, membershipsource.Invitation, "user Ruth Amador"},
		"of who has been Deactivated": {fixtures.TidewaterCoOwnerRuthEmail, fixtures.TidewaterCoOwnerRuthID, fixtures.TidewaterForgeID, membershipsource.Invitation, "user Ruth Amador"},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), WorkspaceID: eid(tc.workspaceID)}

			err := owner.SiteOrganizationWorkspacesTakeOwnership(t.Context(), params)

			require.NoError(t, err)
			held, err := env.Unscoped.Membership.Query().
				Where(membership.UserID(tc.userID), membership.WorkspaceID(tc.workspaceID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, memberrole.Owner, held.Role)
			assert.Nil(t, held.DeactivatedAt)
			assert.Equal(t, tc.source, held.Source)
			recorded := takingsOf(t, env, tc.workspaceID)
			assert.Equal(t, []string{tc.recorded}, recorded)
		})
	}
}

func TestSiteOrganizationWorkspacesTakeOwnershipOfOnesOwnWorkspaceRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ruth := env.SiteActor(t, fixtures.TidewaterCoOwnerRuthEmail)
	params := siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), WorkspaceID: eid(fixtures.TidewaterKilnID)}

	err := ruth.SiteOrganizationWorkspacesTakeOwnership(t.Context(), params)

	require.NoError(t, err)
	recorded := takingsOf(t, env, fixtures.TidewaterKilnID)
	assert.Empty(t, recorded)
}

func TestSiteOrganizationWorkspacesTakeOwnershipFindsOnlyALiveWorkspaceOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)

	for name, workspaceID := range map[string]int64{
		"a Workspace of another Organization": fixtures.AcmeID,
		"a deleted Workspace":                 fixtures.TidewaterWharfID,
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), WorkspaceID: eid(workspaceID)}

			err := ivy.SiteOrganizationWorkspacesTakeOwnership(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			roles := activeRolesOf(t, env, fixtures.TidewaterOwnerIvyID)
			assert.Empty(t, roles)
		})
	}
}

func TestSiteOrganizationWorkspacesTakeOwnershipRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{OrganizationID: eid(fixtures.AcmeOrganizationID), WorkspaceID: eid(fixtures.AcmeID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			err := actor.SiteOrganizationWorkspacesTakeOwnership(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			recorded := takingsOf(t, env, fixtures.AcmeID)
			assert.Empty(t, recorded)
		})
	}
}
