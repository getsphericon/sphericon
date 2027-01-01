package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	role "github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

const (
	workspacesRead  = string(siteapi.OrganizationTokenScopeWorkspacesRead)
	workspacesWrite = string(siteapi.OrganizationTokenScopeWorkspacesWrite)
)

// mintOrganizationToken makes the Organization token of the Organization Owner ownerID.
func mintOrganizationToken(t *testing.T, env *testhelper.TestEnv, ownerID, organizationID int64, in organizationtokens.Input) organizationtokens.Minted {
	t.Helper()
	owner := organizations.Caller{
		OrganizationID: organizationID, UserID: ownerID, Role: orgrole.Owner,
		Actor: events.SessionActor(ownerID, "Owner"),
	}
	// test writes: a credential minted by the test itself
	minted, err := testhelper.Module[*organizationtokens.Module](env).Mint(t.Context(), owner, in)
	require.NoError(t, err)
	return minted
}

// acmeToken is the secret of an Organization token of Acme's Organization made by the Owner email.
func acmeToken(t *testing.T, env *testhelper.TestEnv, email string, scopes ...string) string {
	t.Helper()
	address, err := emailaddress.Parse(email)
	require.NoError(t, err)
	ownerID := env.Unscoped.User.Query().Where(user.EmailEqualFold(address)).OnlyIDX(t.Context())
	return mintOrganizationToken(t, env, ownerID, fixtures.AcmeOrganizationID, organizationtokens.Input{Name: "provisioning", Scopes: scopes}).Value
}

// peopleDeskBearer is a client bearing the Organization token of PeopleDesk's Organization that has the
// fixture prefix and secret.
func peopleDeskBearer(t *testing.T, env *testhelper.TestEnv, prefix, secret string) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, credentials.OrganizationToken.Value(prefix, secret))
}

// workspaceInput is the body that creates the Organization's Workspace name.
func workspaceInput(name string) *externalapi.CreateOrganizationWorkspaceInput {
	return &externalapi.CreateOrganizationWorkspaceInput{Name: externalapi.Name(name)}
}

// withAPIToken asks for an API token with the scopes beside the Workspace.
func withAPIToken(in *externalapi.CreateOrganizationWorkspaceInput, scopes ...externalapi.APITokenScope) *externalapi.CreateOrganizationWorkspaceInput {
	in.APIToken = externalapi.NewOptCreateAPITokenInput(externalapi.CreateAPITokenInput{Name: "first", Scopes: scopes})
	return in
}

func acmeWorkspaces(key ...string) externalapi.OrganizationWorkspacesCreateParams {
	params := externalapi.OrganizationWorkspacesCreateParams{OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID)}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	return params
}

// workspacesOf are the names of the stored Workspaces of the Organization.
func workspacesOf(t *testing.T, env *testhelper.TestEnv, organizationID int64) []string {
	t.Helper()
	names, err := env.Unscoped.Workspace.Query().Where(workspace.OrganizationID(organizationID)).
		Order(ent.Asc(workspace.FieldID)).Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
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

// The secret of the API token answered beside the new Workspace verifies against a token of that
// Workspace, and everything recorded there is the Organization token's doing.
func TestAnOrganizationTokenCreatesAWorkspaceWithAnAPITokenThatWorksThereAlone(t *testing.T) {
	env := testhelper.Setup(t)
	provisioner := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeProvisioningPrefix, fixtures.OrganizationTokenAcmeProvisioningSecret))
	form := withAPIToken(workspaceInput("Provisioned"), externalapi.APITokenScopeContactsRead, externalapi.APITokenScopeContactsWrite)

	created, err := provisioner.OrganizationWorkspacesCreate(t.Context(), form, acmeWorkspaces())

	require.NoError(t, err)
	minted, ok := created.Response.APIToken.Get()
	require.True(t, ok)
	made := env.Unscoped.Workspace.Query().Where(workspace.Name("Provisioned")).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.AcmeOrganizationID)), made.OrganizationID)
	assert.Equal(t, made.ID, testhelper.Key(created.Response.ID))
	parsed := credentials.APIToken.Parse(minted.Token)
	require.NotNil(t, parsed)
	row := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(parsed.Prefix)).OnlyX(t.Context())
	assert.Equal(t, made.ID, row.WorkspaceID)
	assert.Equal(t, row.ID, testhelper.Key(minted.TokenInfo.ID))
	assert.Equal(t, "first", row.Name)
	assert.Equal(t, []string{"contacts:read", "contacts:write"}, row.Scopes)
	verified := credentials.VerifySecret(parsed.Secret, row.SecretHash)
	assert.True(t, verified)
	entries := env.AuditEntries(t, made.ID)
	actors := lo.Uniq(lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind }))
	assert.Equal(t, []string{events.ActorOrganizationToken}, actors)
}

// The new Workspace's Owner is the one named, or else the maker of the token.
func TestTheNewWorkspacesOwnerIsTheOneNamedOrElseTheMaker(t *testing.T) {
	for name, tc := range map[string]struct {
		named externalapi.OptEmailAddress
		want  string
	}{
		"named": {named: externalapi.NewOptEmailAddress(fixtures.OwnerJohnEmail), want: fixtures.OwnerJohnEmail},
		"maker": {want: fixtures.ProviderOnlyPaxEmail},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			byPax := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmePaxPrefix, fixtures.OrganizationTokenAcmePaxSecret))
			form := workspaceInput("Owned")
			form.OwnerEmail = tc.named

			_, err := byPax.OrganizationWorkspacesCreate(t.Context(), form, acmeWorkspaces())

			require.NoError(t, err)
			owners := ownersOfWorkspaceNamed(t, env, "Owned")
			assert.Equal(t, []string{tc.want}, owners)
		})
	}
}

// The token's maker is the Billing member now, no Owner.
func TestTheNewWorkspacesOwnerIsTheOldestOwnerOnceTheMakerIsNone(t *testing.T) {
	env := testhelper.Setup(t)
	byFormerOwner := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeFormerOwnerPrefix, fixtures.OrganizationTokenAcmeFormerOwnerSecret))

	_, err := byFormerOwner.OrganizationWorkspacesCreate(t.Context(), workspaceInput("Oldest's"), acmeWorkspaces())

	require.NoError(t, err)
	owners := ownersOfWorkspaceNamed(t, env, "Oldest's")
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, owners)
}

func TestNamingAPersonWhoIsNoOrganizationOwnerIsRefused(t *testing.T) {
	for name, email := range map[string]string{
		"a Workspace's member":   fixtures.MemberMaryEmail,
		"a Billing member":       fixtures.ProviderOnlyPiaEmail,
		"another Organization's": fixtures.OwnerJaneEmail,
		"nobody":                 "nobody@example.com",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			provisioner := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeProvisioningPrefix, fixtures.OrganizationTokenAcmeProvisioningSecret))
			form := workspaceInput("Refused")
			form.OwnerEmail = externalapi.NewOptEmailAddress(externalapi.EmailAddress(email))

			_, err := provisioner.OrganizationWorkspacesCreate(t.Context(), form, acmeWorkspaces())

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			fields := lo.Map(problem.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer })
			assert.Equal(t, []string{"/ownerEmail"}, fields)
			names := workspacesOf(t, env, fixtures.AcmeOrganizationID)
			assert.Equal(t, []string{"Acme"}, names)
		})
	}
}

func TestTheAskedForAPITokenNeverCarriesThePersistentApproval(t *testing.T) {
	env := testhelper.Setup(t)
	provisioner := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeProvisioningPrefix, fixtures.OrganizationTokenAcmeProvisioningSecret))
	form := withAPIToken(workspaceInput("Refused"), externalapi.APITokenScopeMcpPersistentApproval)

	_, err := provisioner.OrganizationWorkspacesCreate(t.Context(), form, acmeWorkspaces())

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	names := workspacesOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme"}, names, "no Workspace is left behind")
}

func TestATokenWithoutTheWritingScopeCreatesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeReadingPrefix, fixtures.OrganizationTokenAcmeReadingSecret))

	_, err := reader.OrganizationWorkspacesCreate(t.Context(), workspaceInput("Refused"), acmeWorkspaces())

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	names := workspacesOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme"}, names)
}

func TestATokenWithTheReadingScopeListsTheOrganizationsWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeReadingPrefix, fixtures.OrganizationTokenAcmeReadingSecret))
	params := externalapi.OrganizationWorkspacesListParams{OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID)}

	page, err := reader.OrganizationWorkspacesList(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(page.Items, func(w externalapi.OrganizationWorkspaceResource, _ int) string { return w.Name })
	assert.Equal(t, []string{"Acme"}, names)
}

// A revoked and an expired token are refused; the live one of the same Organization is the control of
// TestALiveOrganizationTokenListsItsWorkspaces.
func TestAnExpiredAndARevokedOrganizationTokenAreRefused(t *testing.T) {
	for name, tc := range map[string]struct{ prefix, secret string }{
		"revoked": {fixtures.OrganizationTokenPeopleDeskRevokedPrefix, fixtures.OrganizationTokenPeopleDeskRevokedSecret},
		"expired": {fixtures.OrganizationTokenPeopleDeskExpiredPrefix, fixtures.OrganizationTokenPeopleDeskExpiredSecret},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			caller := peopleDeskBearer(t, env, tc.prefix, tc.secret)
			params := externalapi.OrganizationWorkspacesListParams{OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.PeopleDeskOrganizationID)}

			_, err := caller.OrganizationWorkspacesList(t.Context(), params)

			testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

func TestALiveOrganizationTokenListsItsWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	caller := peopleDeskBearer(t, env, fixtures.OrganizationTokenPeopleDeskPrefix, fixtures.OrganizationTokenPeopleDeskSecret)
	params := externalapi.OrganizationWorkspacesListParams{OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.PeopleDeskOrganizationID)}

	page, err := caller.OrganizationWorkspacesList(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(page.Items, func(w externalapi.OrganizationWorkspaceResource, _ int) string { return w.Name })
	assert.Equal(t, []string{"PeopleDesk"}, names)
}

// Revoking a token in the frontend ends the pending Invitations it sent, and records both.
func TestRevokingTheTokenEndsItsPendingInvitations(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PeopleDeskOwnerEmail)
	params := siteapi.SiteOrganizationTokensRevokeParams{
		OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.PeopleDeskOrganizationID),
		TokenID:        testhelper.EID[siteapi.EntityID](fixtures.OrganizationTokenPeopleDeskID),
	}

	// test writes: the write by another surface is a step of the rule under test
	err := owner.SiteOrganizationTokensRevoke(t.Context(), params)

	require.NoError(t, err)
	token := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationTokenPeopleDeskID)
	assert.NotNil(t, token.RevokedAt)
	pending, err := env.Unscoped.Invitation.Query().Where(invitation.ID(fixtures.InvitationPeopleDeskByTokenID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, pending)
	revoked := env.AuditEntries(t, fixtures.PeopleDeskID, auditaction.InvitationRevoke)
	targets := lo.Map(revoked, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	assert.Equal(t, []string{testhelper.ID(fixtures.InvitationPeopleDeskByTokenID)}, targets)
	entries := env.OrganizationAuditEntries(t, fixtures.PeopleDeskOrganizationID)
	actions := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string { return e.Action })
	assert.Equal(t, []string{"organization_token.revoke"}, actions)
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
			url := paths.API + parameter.ReplaceAllString(path, "1")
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

// The walk is over the contract, so an operation added to it is held to the same: an Organization token
// is refused by every operation of a Workspace.
func TestEveryOperationOfAWorkspaceRefusesAnOrganizationToken(t *testing.T) {
	env := testhelper.Setup(t)
	organization := credentials.OrganizationToken.Value(fixtures.OrganizationTokenPeopleDeskPrefix, fixtures.OrganizationTokenPeopleDeskSecret)

	for name, req := range lo.OmitBy(externalOperations(t), ofOrganization) {
		t.Run(name, func(t *testing.T) {
			refused := refusalOf(t, env, req, organization)

			assert.Equal(t, fmt.Sprintf("%d %s", http.StatusForbidden, validation.CodeAPITokenRequired), refused)
		})
	}
}

func TestEveryOperationOfAnOrganizationRefusesAnAPIToken(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ScopedBearer(t, apitokens.ScopeContactsRead)

	for name, req := range lo.PickBy(externalOperations(t), ofOrganization) {
		t.Run(name, func(t *testing.T) {
			refused := refusalOf(t, env, req, api)

			assert.Equal(t, fmt.Sprintf("%d %s", http.StatusForbidden, validation.CodeOrganizationTokenRequired), refused)
		})
	}
}

// What an Organization token reaches: no token of an existing Workspace, no deletion, no Billing.
func TestAnOrganizationTokenReachesOnlyWorkspacesAndPeople(t *testing.T) {
	reached := lo.PickBy(externalOperations(t), ofOrganization)

	assert.ElementsMatch(t, []string{
		"OrganizationWorkspaces_list", "OrganizationWorkspaces_create", "OrganizationWorkspaces_get", "OrganizationWorkspaces_update",
		"OrganizationPeople_list", "OrganizationPeople_invite", "OrganizationPeople_changeRole", "OrganizationPeople_deactivate",
	}, lo.Keys(reached))
}

// ofOrganization tells an operation of an Organization from one of a Workspace.
func ofOrganization(_ string, req *http.Request) bool {
	return strings.HasPrefix(req.URL.Path, "/api/organizations/")
}

// postAsPeopleDesk is a raw POST of PeopleDesk's Organization token under a key: the fixture keys hold the
// hash of these bytes.
func postAsPeopleDesk(t *testing.T, env *testhelper.TestEnv, operation, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	bearer := credentials.OrganizationToken.Value(fixtures.OrganizationTokenPeopleDeskPrefix, fixtures.OrganizationTokenPeopleDeskSecret)
	path := applink.At(paths.API, "organizations", testhelper.ID(fixtures.PeopleDeskOrganizationID), operation).String()
	return send(t, env, bearer, http.MethodPost, path, body, map[string]string{"Content-Type": jsonType, "Idempotency-Key": key})
}

func TestARepeatedIdempotencyKeyCreatesOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	rec := postAsPeopleDesk(t, env, "workspaces", fixtures.OrganizationIdempotencyKeyFinishedKey, `{"name":"Once"}`)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	assert.Equal(t, "true", rec.Header().Get("Idempotent-Replayed"))
	assert.JSONEq(t, `{"id":"4810000","name":"PeopleDesk","apiToken":null}`, rec.Body.String())
	names := workspacesOf(t, env, fixtures.PeopleDeskOrganizationID)
	assert.Equal(t, []string{"PeopleDesk"}, names)
}

// A retry after the Workspace was made and its answer lost makes no second one (ADR 0245). The API
// token's secret was kept nowhere, so the retry answers the Workspace without it.
func TestARetryAfterALostAnswerFindsTheWorkspaceTheFirstAttemptMade(t *testing.T) {
	env := testhelper.Setup(t)

	rec := postAsPeopleDesk(t, env, "workspaces", fixtures.OrganizationIdempotencyKeyMadeWorkspaceKey,
		`{"name":"PeopleDesk","apiToken":{"name":"first","scopes":["contacts:read"]}}`)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	answer := testhelper.JSONFieldsOf(t, rec.Body.String())
	assert.JSONEq(t, `"4810000"`, string(answer["id"]))
	assert.JSONEq(t, `null`, string(answer["apiToken"]), "a secret is answered once")
	names := workspacesOf(t, env, fixtures.PeopleDeskOrganizationID)
	assert.Equal(t, []string{"PeopleDesk"}, names)
}

func TestAnOrganizationTokenReachesNoWorkspaceOfAnotherOrganization(t *testing.T) {
	acmeOrganization := testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID)
	globexOrganization := testhelper.EID[externalapi.EntityID](fixtures.GlobexOrganizationID)
	globex := testhelper.EID[externalapi.EntityID](fixtures.GlobexID)
	for name, call := range map[string]func(*testing.T, *externalapi.Client) error{
		"list of another Organization": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.OrganizationWorkspacesList(t.Context(), externalapi.OrganizationWorkspacesListParams{OrganizationID: globexOrganization})
			return err
		},
		"create in another Organization": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.OrganizationWorkspacesCreate(t.Context(), workspaceInput("Intruder"),
				externalapi.OrganizationWorkspacesCreateParams{OrganizationID: globexOrganization})
			return err
		},
		"read of another Organization's Workspace": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.OrganizationWorkspacesGet(t.Context(), externalapi.OrganizationWorkspacesGetParams{OrganizationID: acmeOrganization, WorkspaceID: globex})
			return err
		},
		"rename of another Organization's Workspace": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			// test writes: the rename is the operation under test: it is refused
			_, err := c.OrganizationWorkspacesUpdate(t.Context(), &externalapi.UpdateOrganizationWorkspaceInput{Name: "Taken"},
				externalapi.OrganizationWorkspacesUpdateParams{OrganizationID: acmeOrganization, WorkspaceID: globex, IfMatch: testhelper.ETag(1)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			acme := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeReadingAndWritingPrefix, fixtures.OrganizationTokenAcmeReadingAndWritingSecret))

			err := call(t, acme)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			names := workspacesOf(t, env, fixtures.GlobexOrganizationID)
			assert.Equal(t, []string{"Globex"}, names)
		})
	}
}

func TestAnOrganizationTokenReadsAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeReadingPrefix, fixtures.OrganizationTokenAcmeReadingSecret))
	params := externalapi.OrganizationWorkspacesGetParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.AcmeID),
	}

	read, err := reader.OrganizationWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "Acme", read.Response.Name)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, testhelper.ETag(stored.Revision), read.ETag)
}

// The rename is recorded with the token as its actor, and the token's last use with it.
func TestAnOrganizationTokenRenamesAWorkspaceAndTheAuditLogNamesIt(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	provisioner := env.ExternalWithToken(t, credentials.OrganizationToken.Value(fixtures.OrganizationTokenAcmeProvisioningPrefix, fixtures.OrganizationTokenAcmeProvisioningSecret))
	form := &externalapi.UpdateOrganizationWorkspaceInput{Name: "Acme Renamed"}
	params := externalapi.OrganizationWorkspacesUpdateParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.AcmeOrganizationID),
		WorkspaceID:    testhelper.EID[externalapi.EntityID](fixtures.AcmeID),
		IfMatch:        testhelper.ETag(1),
	}

	// test writes: the rename is the operation under test
	renamed, err := provisioner.OrganizationWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Acme Renamed", renamed.Response.Name)
	names := workspacesOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme Renamed"}, names)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, testhelper.ETag(stored.Revision), renamed.ETag, "the next rename takes the revision answered")
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	actors := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return fmt.Sprintf("%s %s", e.Actor.Kind, e.Actor.Name) })
	assert.Equal(t, []string{"organization_token provisioning"}, actors)
	used := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationTokenAcmeProvisioningID)
	require.NotNil(t, used.LastUsedAt)
	assert.True(t, used.LastUsedAt.Equal(clock.Now()))
}
