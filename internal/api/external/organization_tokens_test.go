package external_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	role "github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

const (
	workspacesRead  = siteapi.OrganizationTokenScopeWorkspacesRead
	workspacesWrite = siteapi.OrganizationTokenScopeWorkspacesWrite
)

// organizationToken makes an Organization token in the console, as the Organization Owner email.
func organizationToken(t *testing.T, env *testhelper.TestEnv, email string, organizationID int64, in siteapi.SiteCreateOrganizationTokenInput) *siteapi.SiteCreateOrganizationTokenResponse {
	t.Helper()
	// test writes: the token is made as a person makes it
	made, err := env.SiteActor(t, email).SiteOrganizationTokensCreate(t.Context(), &in, siteapi.SiteOrganizationTokensCreateParams{
		OrganizationID: testhelper.EID[siteapi.EntityID](organizationID),
	})
	require.NoError(t, err)
	return made
}

// acmeToken is the secret of an Organization token of Acme's Organization made by email.
func acmeToken(t *testing.T, env *testhelper.TestEnv, email string, scopes ...siteapi.OrganizationTokenScope) string {
	t.Helper()
	return organizationToken(t, env, email, fixtures.AcmeOrganizationID, siteapi.SiteCreateOrganizationTokenInput{Name: "provisioning", Scopes: scopes}).Token
}

func createOrganizationWorkspace(t *testing.T, c *externalapi.Client, organizationID int64, in externalapi.CreateOrganizationWorkspaceInput, key ...string) (*externalapi.CreatedOrganizationWorkspace, error) {
	t.Helper()
	params := externalapi.OrganizationWorkspacesCreateParams{OrganizationID: testhelper.EID[externalapi.EntityID](organizationID)}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	// test writes: the creation is the operation under test: every caller asserts its outcome
	res, err := c.OrganizationWorkspacesCreate(t.Context(), &in, params)
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

func organizationWorkspaceNames(t *testing.T, c *externalapi.Client, organizationID int64) []string {
	t.Helper()
	page, err := c.OrganizationWorkspacesList(t.Context(), externalapi.OrganizationWorkspacesListParams{OrganizationID: testhelper.EID[externalapi.EntityID](organizationID)})
	require.NoError(t, err)
	return lo.Map(page.Items, func(w externalapi.OrganizationWorkspaceResource, _ int) string { return w.Name })
}

// ownersOfWorkspaceNamed are the addresses of the Owners of the Workspace called name.
func ownersOfWorkspaceNamed(t *testing.T, env *testhelper.TestEnv, name string) []string {
	t.Helper()
	ws := env.Unscoped.Workspace.Query().Where(workspace.Name(name)).OnlyX(t.Context())
	members := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(ws.ID), membership.RoleEQ(role.Owner)).AllX(t.Context())
	return lo.Map(members, func(m *ent.Membership, _ int) string {
		return string(env.Unscoped.User.Query().Where(user.ID(m.UserID)).OnlyX(t.Context()).Email)
	})
}

func stripOrganizationOwner(t *testing.T, env *testhelper.TestEnv, userID int64) {
	t.Helper()
	// test writes: the role as it stands after another Owner took it away
	_, err := env.Unscoped.OrganizationRole.Delete().
		Where(entorganizationrole.OrganizationID(fixtures.AcmeOrganizationID), entorganizationrole.UserID(userID)).Exec(t.Context())
	require.NoError(t, err)
}

func TestAnOrganizationTokenCreatesAWorkspaceWithAnAPITokenThatWorksThereAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesWrite))

	created, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, externalapi.CreateOrganizationWorkspaceInput{
		Name: "Provisioned",
		APIToken: externalapi.NewOptCreateAPITokenInput(externalapi.CreateAPITokenInput{
			Name:   "first",
			Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead, externalapi.APITokenScopeContactsWrite},
		}),
	})

	require.NoError(t, err)
	minted, ok := created.APIToken.Get()
	require.True(t, ok)
	// Read before the API token is used: everything recorded so far is what the Organization token did.
	id := env.Unscoped.Workspace.Query().Where(workspace.Name("Provisioned")).OnlyIDX(t.Context())
	entries := env.AuditEntries(t, id)
	ws := env.ExternalWithToken(t, minted.Token)
	own, err := ws.WorkspaceGet(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Provisioned", own.Response.Name)
	_, err = ws.ContactsCreate(t.Context(), newContact("new@example.com"), externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	inAcme := contactsWith(t, env, "new@example.com")
	assert.Empty(t, inAcme, "the Contact is the new Workspace's, not Acme's")
	actors := lo.Uniq(lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind }))
	assert.Equal(t, []string{events.ActorOrganizationToken}, actors)
}

func TestTheNewWorkspacesOwnerIsTheOneNamedOrElseTheMakerThenTheOldestOwner(t *testing.T) {
	env := testhelper.Setup(t)
	byPax := env.ExternalWithToken(t, acmeToken(t, env, fixtures.ProviderOnlyPaxEmail, workspacesWrite))
	create := func(in externalapi.CreateOrganizationWorkspaceInput) {
		t.Helper()
		_, err := createOrganizationWorkspace(t, byPax, fixtures.AcmeOrganizationID, in)
		require.NoError(t, err)
	}

	create(externalapi.CreateOrganizationWorkspaceInput{Name: "Named", OwnerEmail: externalapi.NewOptEmailAddress(fixtures.OwnerJohnEmail)})
	create(externalapi.CreateOrganizationWorkspaceInput{Name: "Maker's"})
	stripOrganizationOwner(t, env, fixtures.ProviderOnlyPaxID)
	create(externalapi.CreateOrganizationWorkspaceInput{Name: "Oldest's"})

	named, makers, fallback := ownersOfWorkspaceNamed(t, env, "Named"), ownersOfWorkspaceNamed(t, env, "Maker's"), ownersOfWorkspaceNamed(t, env, "Oldest's")
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, named)
	assert.Equal(t, []string{fixtures.ProviderOnlyPaxEmail}, makers)
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, fallback)
}

func TestNamingAPersonWhoIsNoOrganizationOwnerIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	before := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)

	for name, email := range map[string]string{
		"a Workspace's member":   fixtures.MemberMaryEmail,
		"a Billing member":       fixtures.ProviderOnlyPiaEmail,
		"another Organization's": fixtures.OwnerJaneEmail,
		"nobody":                 "nobody@example.com",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, externalapi.CreateOrganizationWorkspaceInput{
				Name: "Refused", OwnerEmail: externalapi.NewOptEmailAddress(externalapi.EmailAddress(email)),
			})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			fields := lo.Map(problem.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer })
			assert.Equal(t, []string{"/ownerEmail"}, fields)
		})
	}
	after := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)
	assert.Equal(t, before, after)
}

func TestTheAskedForAPITokenNeverCarriesThePersistentApproval(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	before := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)

	_, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, externalapi.CreateOrganizationWorkspaceInput{
		Name: "Refused",
		APIToken: externalapi.NewOptCreateAPITokenInput(externalapi.CreateAPITokenInput{
			Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeMcpPersistentApproval},
		}),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)
	assert.Equal(t, before, after, "no Workspace is left behind")
}

func TestATokenWithoutTheWritingScopeListsAndCreatesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead))

	_, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, externalapi.CreateOrganizationWorkspaceInput{Name: "Refused"})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	names := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme"}, names)
}

func TestAnExpiredAndARevokedOrganizationTokenAreRefused(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	expiring := organizationToken(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID, siteapi.SiteCreateOrganizationTokenInput{
		Name: "expiring", Scopes: []siteapi.OrganizationTokenScope{workspacesRead},
		ExpiresAt: siteapi.NewOptNilTimestamp(siteapi.Timestamp(clock.Now().Add(time.Hour))),
	})
	revoked := organizationToken(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID, siteapi.SiteCreateOrganizationTokenInput{
		Name: "revoked", Scopes: []siteapi.OrganizationTokenScope{workspacesRead},
	})
	organizationWorkspaceNames(t, env.ExternalWithToken(t, expiring.Token), fixtures.AcmeOrganizationID)
	organizationWorkspaceNames(t, env.ExternalWithToken(t, revoked.Token), fixtures.AcmeOrganizationID)

	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the revocation is the transition under test
	err := owner.SiteOrganizationTokensRevoke(t.Context(), siteapi.SiteOrganizationTokensRevokeParams{
		OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.AcmeOrganizationID), TokenID: revoked.Resource.ID,
	})
	require.NoError(t, err)
	clock.Advance(2 * time.Hour)

	for _, secret := range []string{expiring.Token, revoked.Token} {
		_, err := env.ExternalWithToken(t, secret).OrganizationWorkspacesList(t.Context(), externalapi.OrganizationWorkspacesListParams{
			OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		})
		testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	}
	entries := env.OrganizationAuditEntries(t, fixtures.AcmeOrganizationID, "organization_token.create", "organization_token.revoke")
	assert.Equal(t, []string{"organization_token.create", "organization_token.create", "organization_token.revoke"},
		lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string { return e.Action }))
}

// externalOperations are the operations of the contract that take a Bearer token, each as a request
// with its path parameters filled in.
func externalOperations(t *testing.T) map[string]*http.Request {
	t.Helper()
	raw, err := os.ReadFile("../../../openapi/external.openapi.json")
	require.NoError(t, err)
	var spec struct {
		Security []map[string][]string                 `json:"security"`
		Paths    map[string]map[string]json.RawMessage `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(raw, &spec))
	parameter := regexp.MustCompile(`\{[^}]+\}`)
	out := map[string]*http.Request{}
	for path, item := range spec.Paths {
		for method, body := range item {
			var op struct {
				OperationID string                 `json:"operationId"`
				Security    *[]map[string][]string `json:"security"`
			}
			if method == "parameters" {
				continue
			}
			require.NoError(t, json.Unmarshal(body, &op))
			security := spec.Security
			if op.Security != nil {
				security = *op.Security
			}
			if !slices.ContainsFunc(security, func(s map[string][]string) bool { _, bearer := s["BearerAuth"]; return bearer }) {
				continue
			}
			url := "/api" + parameter.ReplaceAllString(path, "1")
			req := httptest.NewRequestWithContext(t.Context(), strings.ToUpper(method), url, http.NoBody)
			out[op.OperationID] = req
		}
	}
	require.NotEmpty(t, out)
	return out
}

// refusalOf is the status and the code req is answered with when it bears bearer.
func refusalOf(t *testing.T, env *testhelper.TestEnv, req *http.Request, bearer string) string {
	t.Helper()
	req.Header.Set("Authorization", "Bearer "+bearer)
	res, err := env.Transport(nil).Do(req)
	require.NoError(t, err)
	defer func() { require.NoError(t, res.Body.Close()) }()
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&problem))
	return fmt.Sprintf("%d %s", res.StatusCode, problem.Code)
}

// The walk is over the contract, so an operation added to it is held to the same.
func TestEveryOperationRefusesTheOtherKindOfCredential(t *testing.T) {
	env := testhelper.Setup(t)
	organization := acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite)
	api := env.ScopedBearer(t, apitokens.ScopeContactsRead)
	all := externalOperations(t)
	ofOrganization := lo.PickBy(all, func(_ string, req *http.Request) bool { return strings.HasPrefix(req.URL.Path, "/api/organizations/") })
	ofWorkspace := lo.OmitByKeys(all, lo.Keys(ofOrganization))

	refused := lo.MapValues(ofWorkspace, func(req *http.Request, _ string) string { return refusalOf(t, env, req, organization) })
	assert.Equal(t, lo.MapValues(ofWorkspace, func(*http.Request, string) string {
		return fmt.Sprintf("%d %s", http.StatusForbidden, validation.CodeAPITokenRequired)
	}), refused)
	refused = lo.MapValues(ofOrganization, func(req *http.Request, _ string) string { return refusalOf(t, env, req, api) })
	assert.Equal(t, lo.MapValues(ofOrganization, func(*http.Request, string) string {
		return fmt.Sprintf("%d %s", http.StatusForbidden, validation.CodeOrganizationTokenRequired)
	}), refused)
	// What an Organization token reaches: no token of an existing Workspace, no deletion, no Billing.
	assert.ElementsMatch(t, []string{
		"OrganizationWorkspaces_list", "OrganizationWorkspaces_create", "OrganizationWorkspaces_get", "OrganizationWorkspaces_update",
		"OrganizationPeople_list", "OrganizationPeople_invite", "OrganizationPeople_changeRole", "OrganizationPeople_deactivate",
	}, lo.Keys(ofOrganization))
}

func TestMCPRefusesAnOrganizationToken(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead)

	_, err := env.ExternalOverMCP(t, bearer).WorkspaceGet(t.Context())

	problem := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.EqualValues(t, validation.CodeAPITokenRequired, problem.Code)
}

func TestARepeatedIdempotencyKeyCreatesOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	in := externalapi.CreateOrganizationWorkspaceInput{Name: "Once"}

	first, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, in, "provision-1")
	require.NoError(t, err)
	second, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, in, "provision-1")
	require.NoError(t, err)

	assert.Equal(t, first.ID, second.ID)
	names := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme", "Once"}, names)
}

// A retry after the Workspace was made and its answer lost makes no second one (ADR 0245). The API
// token's secret was kept nowhere, so the retry answers the Workspace without it.
func TestARetryAfterALostAnswerFindsTheWorkspaceTheFirstAttemptMade(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	in := externalapi.CreateOrganizationWorkspaceInput{
		Name: "Once",
		APIToken: externalapi.NewOptCreateAPITokenInput(externalapi.CreateAPITokenInput{
			Name: "First", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead},
		}),
	}
	// The answer is lost: the key's completion fails after the creation.
	var losing atomic.Bool
	losing.Store(true)
	env.Unscoped.OrganizationIdempotencyKey.Use(func(next ent.Mutator) ent.Mutator {
		return hook.OrganizationIdempotencyKeyFunc(func(ctx context.Context, m *ent.OrganizationIdempotencyKeyMutation) (ent.Value, error) {
			if _, completing := m.CompletedAt(); completing && losing.Load() {
				return nil, errors.New("the database went away")
			}
			return next.Mutate(ctx, m)
		})
	})

	first, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, in, "lost-1")
	require.NoError(t, err)
	losing.Store(false)
	clock.Advance(idempotencykeys.Lease + time.Second)
	retry, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, in, "lost-1")
	require.NoError(t, err)

	assert.Equal(t, first.ID, retry.ID)
	assert.False(t, first.APIToken.IsNull())
	assert.True(t, retry.APIToken.IsNull(), "a secret is answered once")
	names := organizationWorkspaceNames(t, c, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme", "Once"}, names)
}

func TestAnOrganizationTokenReachesNoWorkspaceOfAnotherOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))
	globex := testhelper.EID[externalapi.EntityID](fixtures.GlobexOrganizationID)

	_, err := acme.OrganizationWorkspacesList(t.Context(), externalapi.OrganizationWorkspacesListParams{OrganizationID: globex})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = createOrganizationWorkspace(t, acme, fixtures.GlobexOrganizationID, externalapi.CreateOrganizationWorkspaceInput{Name: "Intruder"})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = acme.OrganizationWorkspacesGet(t.Context(), externalapi.OrganizationWorkspacesGetParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.GlobexID),
	})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = acme.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Taken"}, externalapi.OrganizationWorkspacesUpdateParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.GlobexID),
		IfMatch:        testhelper.ETag(1),
	})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestAnOrganizationTokenRenamesAWorkspaceAndTheAuditLogNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, acmeToken(t, env, fixtures.OwnerJohnEmail, workspacesRead, workspacesWrite))

	read, err := c.OrganizationWorkspacesGet(t.Context(), externalapi.OrganizationWorkspacesGetParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)

	renamed, err := c.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Acme Renamed"}, externalapi.OrganizationWorkspacesUpdateParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.AcmeID),
		IfMatch:        read.ETag,
	})

	require.NoError(t, err)
	assert.Equal(t, "Acme Renamed", renamed.Response.Name)
	entries := env.AuditEntries(t, fixtures.AcmeID, "workspace.update")
	actors := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return fmt.Sprintf("%s %s", e.Actor.Kind, e.Actor.Name) })
	assert.Equal(t, []string{"organization_token provisioning"}, actors)
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOrganizationTokensList(t.Context(), siteapi.SiteOrganizationTokensListParams{
		OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.AcmeOrganizationID),
	})
	require.NoError(t, err)
	unused := lo.FilterMap(list, func(token siteapi.SiteOrganizationTokenResource, _ int) (string, bool) {
		return token.Name, token.LastUsedAt.Null
	})
	assert.Empty(t, unused, "the token's last use is recorded")
}

// The token is live when its request is admitted, and its revocation commits first: the write reads
// it again, under the lock of the revocation, and is refused.
func TestAWriteByATokenRevokedMeanwhileIsRefused(t *testing.T) {
	acme := testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID)
	for name, write := range map[string]func(t *testing.T, c *externalapi.Client) error{
		"creating a Workspace": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := createOrganizationWorkspace(t, c, fixtures.AcmeOrganizationID, externalapi.CreateOrganizationWorkspaceInput{Name: "Too late"})
			return err
		},
		"renaming a Workspace": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			// test writes: the rename is the operation under test
			_, err := c.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Too late"}, externalapi.OrganizationWorkspacesUpdateParams{
				OrganizationID: acme, WorkspaceID: testhelper.EID[externalapi.EntityID](fixtures.AcmeID), IfMatch: testhelper.ETag(1),
			})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			made := organizationToken(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID, siteapi.SiteCreateOrganizationTokenInput{
				Name: "provisioning", Scopes: []siteapi.OrganizationTokenScope{workspacesRead, workspacesWrite},
			})
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			c := env.ExternalWithToken(t, made.Token)

			errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.AcmeOrganizationID),
				testhelper.Writer{Name: "revoke", Run: func() error {
					// test writes: the revocation is what the write is raced against
					return john.SiteOrganizationTokensRevoke(t.Context(), siteapi.SiteOrganizationTokensRevokeParams{
						OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.AcmeOrganizationID), TokenID: made.Resource.ID,
					})
				}},
				testhelper.Writer{Name: "write", Run: func() error { return write(t, c) }},
			)

			require.NoError(t, errs["revoke"])
			testhelper.ExternalRefusal(t, errs["write"], http.StatusForbidden)
			ws, err := env.DB.Workspace.Query().Where(workspace.OrganizationID(fixtures.AcmeOrganizationID)).All(t.Context())
			require.NoError(t, err)
			names := lo.Map(ws, func(w *ent.Workspace, _ int) string { return w.Name })
			assert.Equal(t, []string{"Acme"}, names)
		})
	}
}
