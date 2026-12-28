package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

var acmeOrganization = testhelper.EID[siteapi.EntityID](fixtures.AcmeOrganizationID)

func readOrganization(t *testing.T, c *siteapi.Client) (*siteapi.SiteOrganizationResource, error) {
	t.Helper()
	return c.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: acmeOrganization})
}

func renameOrganization(t *testing.T, c *siteapi.Client, name string, revision siteapi.Revision) (*siteapi.SiteOrganizationResource, error) {
	t.Helper()
	// test writes: the rename is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationsUpdate(t.Context(), &siteapi.SiteUpdateOrganizationInput{Name: siteapi.Name(name), Revision: revision},
		siteapi.SiteOrganizationsUpdateParams{OrganizationID: acmeOrganization})
}

// organizationsOfMe are the Organizations the User's own answer lists, as name and role.
func organizationsOfMe(t *testing.T, c *siteapi.Client) []string {
	t.Helper()
	me, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)
	return lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) string {
		return o.Name + " " + string(o.Role)
	})
}

func TestTheUsersOwnAnswerListsTheOrganizationsTheyHaveARoleIn(t *testing.T) {
	env := testhelper.Setup(t)

	for email, want := range map[string][]string{
		fixtures.OwnerJohnEmail:       {"Acme Group owner"},
		fixtures.ProviderOnlyPaxEmail: {"Acme Group owner"},
		fixtures.ProviderOnlyPiaEmail: {"Acme Group billing_member"},
		fixtures.MemberMaryEmail:      {},
	} {
		listed := organizationsOfMe(t, env.SiteActor(t, email))
		assert.Equal(t, want, listed, email)
	}
}

func TestAnOrganizationOwnerRenamesTheOrganizationAndNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read, err := readOrganization(t, john)
	require.NoError(t, err)
	assert.Equal(t, "Acme Group", read.Name)

	renamed, err := renameOrganization(t, john, "  Acme Holding  ", read.Revision)

	require.NoError(t, err)
	assert.Equal(t, "Acme Holding", renamed.Name)
	assert.Equal(t, read.Revision+1, renamed.Revision)
	listed := organizationsOfList(t, john)
	assert.Equal(t, map[string]string{"Acme": "Acme Holding"}, listed)
}

// A person with no role is told what they would be told of an Organization that does not exist; a
// Billing member knows it exists and is refused.
func TestOnlyAnOrganizationOwnerOpensGeneral(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"a member of a Workspace": {fixtures.MemberMaryEmail, http.StatusNotFound},
		"an Owner of a Workspace": {fixtures.InitechCoOwnerOwenEmail, http.StatusNotFound},
		"an Owner of another":     {fixtures.OwnerJaneEmail, http.StatusNotFound},
		"a Billing member of it":  {fixtures.ProviderOnlyPiaEmail, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			c := env.SiteActor(t, want.email)

			_, readErr := readOrganization(t, c)
			_, renameErr := renameOrganization(t, c, "Mine", 1)

			testhelper.SiteRefusal(t, readErr, want.status)
			testhelper.SiteRefusal(t, renameErr, want.status)
		})
	}
	read, err := readOrganization(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	require.NoError(t, err)
	assert.Equal(t, "Acme Group", read.Name)
}

func TestAnOrganizationThatDoesNotExistIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := john.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: testhelper.EID[siteapi.EntityID](999999)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAnOrganizationOwnerWithNoMembershipReachesGeneralAndNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)

	read, err := readOrganization(t, pax)

	require.NoError(t, err)
	assert.Equal(t, "Acme Group", read.Name)
	list, err := pax.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Empty(t, list)
	_, err = pax.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestARenameOnAnOldRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read, err := readOrganization(t, john)
	require.NoError(t, err)
	_, err = renameOrganization(t, john, "First", read.Revision)
	require.NoError(t, err)

	_, err = renameOrganization(t, john, "Second", read.Revision)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	now, err := readOrganization(t, john)
	require.NoError(t, err)
	assert.Equal(t, "First", now.Name)
}

// recordedEntry is what an entry of the Organization audit log says.
type recordedEntry struct {
	Action    string
	Diff      map[string]any
	ActorKind auditactor.Kind
	ActorID   string
	ActorName string
}

func TestARenameIsOneEntryOfTheOrganizationAuditLogAndNoneOfAWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read, err := readOrganization(t, john)
	require.NoError(t, err)

	renamed, err := renameOrganization(t, john, "Acme Holding", read.Revision)
	require.NoError(t, err)
	// The name it has already changes nothing and records nothing.
	_, err = renameOrganization(t, john, "Acme Holding", renamed.Revision)
	require.NoError(t, err)

	entries := env.OrganizationAuditEntries(t, fixtures.AcmeOrganizationID)
	recorded := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) recordedEntry {
		return recordedEntry{e.Action, e.Diff, e.ActorKind, lo.FromPtr(e.ActorID), lo.FromPtr(e.ActorName)}
	})
	assert.Equal(t, []recordedEntry{{
		"organization.rename",
		map[string]any{"name": map[string]any{"from": "Acme Group", "to": "Acme Holding"}},
		auditactor.User, "1", fixtures.OwnerJohnName,
	}}, recorded)
	workspaceEntries := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, workspaceEntries)
}
