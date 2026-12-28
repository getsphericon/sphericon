//go:build e2e

package e2e

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/convert"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// tokenScopes are everything the scenario steps need; a test's token carries them all.
var tokenScopes = scopeStrings(
	externalapi.APITokenScopeIntegrationsRead, externalapi.APITokenScopeIntegrationsWrite,
	externalapi.APITokenScopeSendingDomainsRead, externalapi.APITokenScopeSendingDomainsWrite,
	externalapi.APITokenScopeContactsRead, externalapi.APITokenScopeContactsWrite, externalapi.APITokenScopeContactsExport,
	externalapi.APITokenScopeBroadcastsRead, externalapi.APITokenScopeBroadcastsWrite, externalapi.APITokenScopeBroadcastsSend,
	externalapi.APITokenScopeAutomationsRead, externalapi.APITokenScopeAutomationsWrite, externalapi.APITokenScopeAutomationsPublish,
	externalapi.APITokenScopeEnrollmentsRead, externalapi.APITokenScopeMessagesRead,
	externalapi.APITokenScopeEventsWrite, externalapi.APITokenScopeWebhooksWrite,
	externalapi.APITokenScopeConfirmationsSend,
)

// scopeStrings names scopes by the contract's generated constants; the token store takes strings.
func scopeStrings(scopes ...externalapi.APITokenScope) []string {
	return lo.Map(scopes, func(s externalapi.APITokenScope, _ int) string { return string(s) })
}

// Workspace is one test's own tenant: a fresh User, Workspace and API token made with
// the product's own domain functions, a unique Sending domain and a client for the
// external API. Everything is Workspace-scoped, so tests are
// independent and may run in parallel.
type Workspace struct {
	t   testing.TB
	env *Env
	api *externalapi.Client
	// collect is the tracking ingestion API, carrying the Workspace's collect key.
	collect *collectapi.Client
	// site is the SPA's API, signed in as the owner.
	site        *siteapi.Client
	workspaceID siteapi.EntityID

	// Domain is this Workspace's unique Sending domain: its records are published in the suite's
	// one DNS, so no two tests may share one.
	Domain string
	// FromEmail is the address mail is sent from, on Domain.
	FromEmail string
	// FromName is the sender display name configured on the Integration.
	FromName string

	// Name is the Workspace's name.
	Name string

	// OwnerEmail is the address of the User who created the Workspace.
	OwnerEmail string

	// Inbox is the only way a scenario observes mail.
	Inbox *Inbox
}

// uniq is a short random token for unique domains and recipients.
func uniq() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type bearer string

func (b bearer) BearerAuth(context.Context, externalapi.OperationName) (externalapi.BearerAuth, error) {
	return externalapi.BearerAuth{Token: string(b)}, nil
}

// BootstrapTokenAuth is skipped: this client never creates a first token.
func (b bearer) BootstrapTokenAuth(context.Context, externalapi.OperationName) (externalapi.BootstrapTokenAuth, error) {
	return externalapi.BootstrapTokenAuth{}, ogenerrors.ErrSkipClientSecurity
}

// collectKey is the x-collect-key of a Workspace, the credential of the tracking snippet.
type collectKey string

func (k collectKey) APIKeyAuth(context.Context, collectapi.OperationName) (collectapi.APIKeyAuth, error) {
	return collectapi.APIKeyAuth{APIKey: string(k)}, nil
}

// NewWorkspace is the arrange step: a User, a Workspace and its first API token, made
// with internal/domain/identity/users, internal/usecase/workspaceview and internal/domain/identity/apitokens (the bootstrap token is not used, it
// only addresses the oldest Workspace). Its Inbox deletes the test's own mail on cleanup.
func (e *Env) NewWorkspace(tb testing.TB) *Workspace {
	tb.Helper()
	ctx := tb.Context()
	id := uniq()

	user, err := e.users.CreateUser(ctx, users.CreateUserInput{Name: "E2E " + id, Email: "owner-" + id + "@" + ownersDomain, PasswordHash: "!"})
	require.NoError(tb, err)
	created, err := e.creation.Create(ctx, workspaceview.CreateInput{UserID: user.ID, Name: "e2e " + id, OrganizationName: "e2e " + id})
	require.NoError(tb, err)
	ws := created.Summary.Workspace
	member, err := e.memberships.Scope(ctx, user, ws.ID)
	require.NoError(tb, err)
	minted, err := e.tokens.Mint(ctx, member.Scope, apitokens.Input{Name: "e2e", Scopes: tokenScopes})
	require.NoError(tb, err)

	api, err := externalapi.NewClient(e.BaseURL+"/api", bearer(minted.Value))
	require.NoError(tb, err)

	collect, err := collectapi.NewClient(e.BaseURL+"/collect", collectKey(ws.CollectKey))
	require.NoError(tb, err)

	cookie, err := e.sessions.Issue(user, sessions.Password())
	require.NoError(tb, err)

	domain := id + "." + ownersDomain
	w := &Workspace{
		t: tb, env: e, api: api, collect: collect, site: newSite(tb, e.BaseURL, cookie.Value),
		workspaceID: convert.ID[siteapi.EntityID](ws.ID), Name: ws.Name, OwnerEmail: user.Email.String(),
		Domain:    domain,
		FromEmail: "news@" + domain,
		FromName:  "E2E News",
	}
	w.Inbox = newInbox(tb, e.mailpit)
	return w
}

// Ready is the common setup: an Integration pointing at Mailpit, a verified Sending domain and
// the postal address marketing email is armed with (ADR 0156) and the Consent statement (ADR 0268), so a Broadcast can leave. Scenarios
// that need less call the steps themselves.
func (w *Workspace) Ready() *Workspace {
	w.t.Helper()
	w.CreateMailpitIntegration()
	w.AddVerifiedSendingDomain()
	w.SetPostalAddress(testPostalAddress())
	w.StateConsent()
	return w
}

func testPostalAddress() siteapi.PostalAddressInput {
	return siteapi.PostalAddressInput{Country: siteapi.NewOptString("DE"), Line1: siteapi.NewOptString("1 E2E Street"), Locality: siteapi.NewOptString("Testville"), PostalCode: siteapi.NewOptString("12345")}
}

// StateConsent states, as the owner does in the settings, that the people on the Workspace's list
// agreed to receive its marketing (ADR 0268): only a person states it, so the step goes through the SPA's API.
func (w *Workspace) StateConsent() {
	w.t.Helper()
	_, err := w.site.SiteWorkspacesCreateConsentStatement(w.t.Context(), siteapi.SiteWorkspacesCreateConsentStatementParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "state the consent")
}

// SetPostalAddress saves the Workspace's postal address as its owner does in the settings: only a
// person sets it, so the step goes through the SPA's API.
func (w *Workspace) SetPostalAddress(address siteapi.PostalAddressInput) {
	w.t.Helper()
	read := w.readWorkspace()
	_, err := w.site.SiteWorkspacesUpdate(w.t.Context(), &siteapi.SiteUpdateWorkspaceInput{
		Name: siteapi.Name(read.Name), PostalAddress: siteapi.NewOptNilPostalAddressInput(address),
	}, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "set the postal address")
}

// readWorkspace reads the Workspace as its settings show it.
func (w *Workspace) readWorkspace() *siteapi.SiteWorkspaceResource {
	w.t.Helper()
	read, err := w.site.SiteWorkspacesGet(w.t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "read the workspace")
	return read
}

// The domains the suite's people are at: the Owners and co-Owners of its Workspaces, and the
// recipients of its mail. The suite's DNS gives both a mail exchanger.
const (
	ownersDomain     = "e2e.test"
	recipientsDomain = "recipients.e2e.test"
)

// NewRecipient returns an address unique to this call, so mail can be matched to the test.
func (w *Workspace) NewRecipient() string {
	return "to-" + uniq() + "@" + recipientsDomain
}

// ok unwraps an API result of the expected type or fails the test with whatever
// the API answered instead (an RFC 7807 problem, typically).
func ok[T any](tb testing.TB, step string, res any, err error) *T {
	tb.Helper()
	require.NoError(tb, err, step)
	v, isT := res.(*T)
	require.True(tb, isT, "%s: unexpected response %T: %+v", step, res, res)
	return v
}

// String names the Workspace in failures.
func (w *Workspace) String() string { return "e2e workspace " + w.Domain }
