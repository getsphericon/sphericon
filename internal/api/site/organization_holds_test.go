package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

const (
	organizationHoldMessage = "The whole organization is paused."
	organizationHoldURL     = "https://account.example.test/resolve"
)

var staffActor = events.Actor{Kind: events.ActorStaff, ID: "1", Name: "Sam Staff"}

// holdOrganization sets a hold with a link on the Organization, as an Edition's endpoint does.
func holdOrganization(t *testing.T, env *testhelper.TestEnv, organizationID int64, key string) {
	t.Helper()
	// test writes: an Edition sets the hold, core has no endpoint for it, and what each surface shows of it is under test
	_, err := testhelper.Module[*holds.Holds](env).SetOnOrganization(t.Context(), holds.SetOnOrganizationInput{
		OrganizationID: organizationID, Actor: staffActor,
		Hold: holds.SetInput{Key: key, SetBy: "service-a", Hold: holds.Input{
			ReasonCode: "review", Message: organizationHoldMessage, ActionURL: new(organizationHoldURL),
			ExpiresAt: time.Now().Add(time.Hour),
		}},
	})
	require.NoError(t, err)
}

func organizationHoldsOfList(t *testing.T, c *siteapi.Client, workspaceID int64) (messages, links, contacts []string) {
	t.Helper()
	ws := workspaceOf(t, c, testhelper.EID[siteapi.EntityID](workspaceID))
	for _, h := range ws.OrganizationHolds {
		messages = append(messages, h.Message)
		if url, ok := h.ActionURL.Get(); ok {
			links = append(links, string(url))
		}
	}
	return messages, links, ws.OrganizationHoldContacts
}

// Initech's Organization Owner is Olga; its Workspace's second Owner, its Admin and its Member
// have no role there.
func TestAWorkspaceShowsItsOrganizationsHoldByTheViewersRole(t *testing.T) {
	env := testhelper.Setup(t)
	holdOrganization(t, env, initechOrganizationID, "review")
	ownerName := env.Unscoped.User.GetX(t.Context(), fixtures.InitechOwnerOlgaID).Name

	for name, want := range map[string]struct {
		email    string
		links    []string
		contacts []string
	}{
		"an Organization Owner":            {fixtures.InitechOwnerOlgaEmail, []string{organizationHoldURL}, []string{ownerName}},
		"a Workspace Owner without a role": {fixtures.InitechCoOwnerOwenEmail, nil, []string{ownerName}},
		"an Admin":                         {fixtures.InitechAdminAdaEmail, nil, []string{ownerName}},
		"a Member":                         {fixtures.InitechMemberMaxEmail, nil, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			messages, links, contacts := organizationHoldsOfList(t, env.SiteActor(t, want.email), fixtures.InitechID)

			assert.Equal(t, []string{organizationHoldMessage}, messages)
			assert.Equal(t, want.links, links)
			assert.Equal(t, want.contacts, contacts)
		})
	}
}

func TestAWorkspaceOfAnotherOrganizationShowsNoHold(t *testing.T) {
	env := testhelper.Setup(t)
	holdOrganization(t, env, initechOrganizationID, "review")

	messages, _, contacts := organizationHoldsOfList(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeID)

	assert.Empty(t, messages)
	assert.Empty(t, contacts)
}

func TestTheOrganizationsPagesShowItsHoldToEitherRole(t *testing.T) {
	env := testhelper.Setup(t)
	holdOrganization(t, env, fixtures.AcmeOrganizationID, "review")

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.ProviderOnlyPiaEmail} {
		held, err := env.SiteActor(t, email).SiteOrganizationsListHolds(t.Context(), siteapi.SiteOrganizationsListHoldsParams{OrganizationID: acmeOrganization})

		require.NoError(t, err, email)
		messages := lo.Map(held, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message })
		require.Equal(t, []string{organizationHoldMessage}, messages, email)
		url, _ := held[0].ActionURL.Get()
		assert.Equal(t, siteapi.SiteHoldActionURL(organizationHoldURL), url)
	}
	_, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteOrganizationsListHolds(t.Context(), siteapi.SiteOrganizationsListHoldsParams{OrganizationID: acmeOrganization})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a person with no role is not told of the Organization")
}

func TestOrganizationHoldsAreNotShownWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	holdOrganization(t, env, fixtures.AcmeOrganizationID, "review")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	messages, _, _ := organizationHoldsOfList(t, john, fixtures.AcmeID)
	held, err := john.SiteOrganizationsListHolds(t.Context(), siteapi.SiteOrganizationsListHoldsParams{OrganizationID: acmeOrganization})

	require.NoError(t, err)
	assert.Empty(t, messages)
	assert.Empty(t, held)
}

// The two kinds of hold stand apart: the same key on a Workspace and on its Organization is two
// holds, and clearing one leaves the other.
func TestAnOrganizationsHoldAndAWorkspacesStandApart(t *testing.T) {
	env, clock := testhelper.SetupInStaffHoldWindow(t)
	ctx := t.Context()
	module := testhelper.Module[*holds.Holds](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: an Edition sets the hold: it and the clears are the operations under test
	_, err := module.SetOnOrganization(ctx, holds.SetOnOrganizationInput{
		OrganizationID: fixtures.AcmeOrganizationID, Actor: staffActor,
		Hold: holds.SetInput{Key: fixtures.HoldAcmeLapsedKey, SetBy: "service-a", Hold: holds.Input{ReasonCode: "review", Message: organizationHoldMessage, ExpiresAt: clock.Now().Add(time.Hour)}},
	})
	require.NoError(t, err)

	// test writes: clearing the Organization's hold is under test
	_, err = module.ClearOnOrganization(ctx, holds.ClearOnOrganizationInput{OrganizationID: fixtures.AcmeOrganizationID, Actor: staffActor, Hold: holds.ClearInput{Key: fixtures.HoldAcmeLapsedKey}})
	require.NoError(t, err)

	acme := workspaceOf(t, john, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Empty(t, acme.OrganizationHolds)
	assert.Equal(t, fixtureHoldKeys, holdKeys(acme.Holds), "the Workspace's holds stay")

	holdOrganization(t, env, fixtures.AcmeOrganizationID, "review")
	for _, key := range fixtureHoldKeys {
		// test writes: clearing the Workspace's holds is under test
		_, err = module.Clear(ctx, s, holds.ClearInput{Key: key})
		require.NoError(t, err)
	}

	acme = workspaceOf(t, john, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Empty(t, acme.Holds)
	messages := lo.Map(acme.OrganizationHolds, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message })
	assert.Equal(t, []string{organizationHoldMessage}, messages, "the Organization's hold stays")
}

// Bazaar Group holds several Workspaces: a change is recorded in each.
func TestSettingAndClearingAnOrganizationsHoldIsRecordedInEveryLiveWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	workspaces := []int64{fixtures.BazaarID, fixtures.EmporiumID, fixtures.MercadoID, fixtures.SoukID}

	holdOrganization(t, env, fixtures.BazaarOrganizationID, "review")
	// test writes: clearing the hold is under test
	_, err := testhelper.Module[*holds.Holds](env).ClearOnOrganization(t.Context(), holds.ClearOnOrganizationInput{
		OrganizationID: fixtures.BazaarOrganizationID, Actor: staffActor, Hold: holds.ClearInput{Key: "review"},
	})
	require.NoError(t, err)

	for _, id := range workspaces {
		entries := env.AuditEntries(t, id, "hold.create", "hold.delete")
		actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
		assert.ElementsMatch(t, []auditaction.Action{"hold.create", "hold.delete"}, actions, "workspace %d", id)
	}
	untouched := env.AuditEntries(t, fixtures.AcmeID, "hold.create", "hold.delete")
	assert.Empty(t, untouched)
}

// Acme Group is the one a selfhosted Instance's new Workspaces join.
func TestAWorkspaceCreatedDuringAnOrganizationsHoldIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	holdOrganization(t, env, fixtures.AcmeOrganizationID, "review")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: the creation during the hold is under test
	created, err := john.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "New brand"})
	require.NoError(t, err)

	messages := lo.Map(created.OrganizationHolds, func(h siteapi.SiteOrganizationHold, _ int) string { return h.Message })
	assert.Equal(t, []string{organizationHoldMessage}, messages)
	id, err := strconv.ParseInt(string(created.ID), 10, 64)
	require.NoError(t, err)
	// test writes: the new Workspace has no sending setup, and the answer of its send is the standing under test
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), env.DB.Scoped(id), outboundmessages.Request{
		Key: "new-brand", Destination: "receipt@example.com",
		Ref: outboundmessages.TransactionalRef{}, Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Received</p>"},
	})
	require.NoError(t, err)
	assert.Equal(t, holdreason.StaffHold, res.Hold)
}
