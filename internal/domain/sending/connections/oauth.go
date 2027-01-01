package connections

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/provideroauthattempt"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const (
	oauthAttemptLifetime = 10 * time.Minute
	refreshSkew          = time.Minute
	maxOAuthQueryBytes   = 8192
)

var (
	errOAuthCallback     = validation.InvalidReference("connections: invalid OAuth callback", i18n.ErrorsConnectionOauthCallback)
	ErrOAuthAccountTaken = validation.Conflict("connections: external account already connected", i18n.ErrorsConnectionOauthAccountTaken)
	errOAuthRequired     = validation.Conflict("connections: OAuth authorization required", i18n.ErrorsConnectionOauthRequired)
	oauthConstraints     = db.Declare(
		db.Refusal("connections_active_external_account", ErrOAuthAccountTaken),
		db.Fault("provider_oauth_attempts_state_hash_key", "the OAuth nonce is random"),
	)
)

// OAuthStartInput is what starts an authorization. Authorization holds settings under the names of
// the Provider's account schema, the property that identifies the account among them; an existing
// Connection keeps what of them is left out.
type OAuthStartInput struct {
	ProviderID    providers.ID
	Authorization providercatalog.Fields
	Name          string
	ConnectionID  int64
}

// oauthAttempt is an authorization under way, sealed until the Provider's callback.
type oauthAttempt struct {
	ProviderID   providers.ID      `json:"ProviderID"`
	Account      string            `json:"Account"`
	Settings     map[string]string `json:"Settings,omitempty"`
	Name         string            `json:"Name"`
	ConnectionID int64             `json:"ConnectionID"`
	Version      uint32            `json:"Version"`
	Verifier     string            `json:"Verifier"`
}

type oauthAuthorization struct {
	AccessToken      string            `json:"AccessToken"`
	Settings         map[string]string `json:"Settings,omitempty"`
	RefreshToken     string            `json:"RefreshToken"`
	ExpiresAt        time.Time         `json:"ExpiresAt"`
	RefreshExpiresAt time.Time         `json:"RefreshExpiresAt"`
	GrantedScopes    []string          `json:"GrantedScopes"`
	// RefreshOf is what the grant came from: the grantDigest of the authorization a refresh was of, or
	// the digest of the keys of a keyed account. It is blank on one a member authorized.
	RefreshOf string `json:"RefreshOf,omitempty"`
	// ReplacedAt is when the grant took the place of one of the same keys the Provider refused, zero on
	// any other.
	ReplacedAt time.Time `json:"ReplacedAt,omitzero"`
}

func (m *Module) StartOAuth(ctx context.Context, s *scoped.Scoped, input OAuthStartInput) (string, error) {
	config, err := m.catalog.OAuthSetup(ctx, input.ProviderID)
	manifest, app := config.Manifest, config.App
	if err != nil {
		return "", err
	}
	if s.Actor().Kind != scoped.ActorUser || s.Actor().ID == "" {
		return "", errOAuthCallback
	}
	authorization, err := config.JoinAuthorization(input.Authorization)
	if err != nil {
		return "", err
	}
	previouslyGranted, err := m.prepareOAuthAccount(ctx, s, config, &input, authorization)
	if err != nil {
		return "", err
	}
	account, settings, err := config.SplitAuthorization(authorization)
	if err != nil {
		return "", err
	}
	state := oauthState(s.WorkspaceID(), input)
	start := &v1.OAuthBegin{State: state, RedirectUri: app.RedirectURI}
	if manifest.GetOauth().GetSupportsIncrementalScopes() {
		start.Scopes = append(slices.Clone(previouslyGranted), manifest.GetOauth().GetRequiredScopes()...)
		slices.Sort(start.GetScopes())
		start.Scopes = slices.Compact(start.GetScopes())
	}
	attempt := oauthAttempt{
		ProviderID: input.ProviderID, Account: account, Settings: settings, Name: input.Name,
		ConnectionID: input.ConnectionID, Version: manifest.GetSettingsVersion(),
	}
	if manifest.GetOauth().GetSupportsPkce() {
		attempt.Verifier = rand.Text() + rand.Text()
		start.CodeChallenge = oauth2.S256ChallengeFromVerifier(attempt.Verifier)
	}
	response, err := m.catalog.OAuth(ctx, &v1.OAuthRequest{
		Account: attempt.account().by(withoutSecret(app)), Operation: &v1.OAuthRequest_Begin{Begin: start},
	})
	if err != nil {
		return "", err
	}
	if err := oauthIssue(response.GetIssue()); err != nil {
		return "", err
	}
	redirect, err := url.Parse(response.GetAuthorizationUrl())
	if err != nil || redirect.Scheme != "https" || redirect.Hostname() == "" || redirect.User != nil {
		return "", ErrVerificationUnavailable
	}
	sealed, err := secrets.SealJSON(m.cipher, attempt)
	if err != nil {
		return "", err
	}
	if _, err := s.ProviderOAuthAttempt().Delete().Where(provideroauthattempt.ExpiresAtLTE(m.now())).Exec(ctx); err != nil {
		return "", err
	}
	err = s.ProviderOAuthAttempt().Create().SetStateHash(credentials.HashSecret(state)).SetActorID(s.Actor().ID).
		SetPayloadEncrypted(sealed).SetExpiresAt(m.now().Add(oauthAttemptLifetime)).Exec(ctx)
	return redirect.String(), err
}

// oauthState is the state of a new attempt. It says where the attempt was started from, for the
// frontend to lead back there with nothing kept in the tab (src/utils/oauthOrigin.ts): the Workspace,
// the Connection authorized again (0 for a new one) and the Provider, last since only its id may hold
// a dot. The nonce makes it unguessable, and a completion is matched by the hash of the whole.
func oauthState(workspaceID int64, input OAuthStartInput) string {
	return fmt.Sprintf("%d.%d.%s.%s", workspaceID, input.ConnectionID, rand.Text(), input.ProviderID)
}

// CompleteOAuth saves the account a Member authorized: a new Connection, or new credentials of one
// it names, which clear what the provider said of the old ones (RenewCredentials).
func (m *Module) CompleteOAuth(ctx context.Context, s *scoped.Scoped, callbackQuery string) (Account, error) {
	row, err := m.completeOAuth(ctx, s, callbackQuery)
	return m.accountOrError(ctx, s, row, err)
}

func (m *Module) completeOAuth(ctx context.Context, s *scoped.Scoped, callbackQuery string) (*ent.Connection, error) {
	attempt, state, err := m.claimOAuthAttempt(ctx, s, callbackQuery)
	if err != nil {
		return nil, err
	}
	config, err := m.catalog.OAuthSetup(ctx, attempt.ProviderID)
	manifest, app := config.Manifest, config.App
	if err != nil {
		return nil, err
	}
	if manifest.GetSettingsVersion() != attempt.Version {
		return nil, errSettingsChanged
	}
	// Nothing about the account is answered, and no token is asked for, before the callback is one the
	// Provider signed for this attempt (ADR 0387). A Provider that signs none is asked for the tokens
	// first: its exchange proves whose account it is, and only then is a conflict looked for (ADR 0402).
	authorizing := attempt.account().by(app)
	signed := !manifest.GetOauth().GetUnsignedCallback()
	if signed {
		verify := &v1.OAuthVerifyCallback{State: state, CallbackQuery: callbackQuery}
		request := &v1.OAuthRequest{Account: authorizing, Operation: &v1.OAuthRequest_VerifyCallback{VerifyCallback: verify}}
		if err := m.verifyCallback(ctx, request); err != nil {
			return nil, err
		}
	}
	exchange := &v1.OAuthExchange{
		State: state, RedirectUri: app.RedirectURI, CodeVerifier: attempt.Verifier, CallbackQuery: callbackQuery,
	}
	request := &v1.OAuthRequest{Account: authorizing, Operation: &v1.OAuthRequest_Exchange{Exchange: exchange}}
	if attempt.ConnectionID == 0 {
		if signed {
			if err := m.refuseTakenAccount(ctx, s, attempt); err != nil {
				return nil, err
			}
		}
		return m.connectOAuthAccount(ctx, s, attempt, request)
	}
	leased, _, err := m.leaseGrant(ctx, s, attempt.ConnectionID, func(ctx context.Context, ts *scoped.Scoped, row *ent.Connection) (bool, error) {
		return true, mayAuthorize(ctx, ts, row, attempt, manifest)
	})
	if err != nil {
		return nil, err
	}
	return m.changeGrant(ctx, s, leased, request, func(ctx context.Context, ts *scoped.Scoped, current *ent.Connection, response *v1.OAuthResponse) error {
		sealed, err := m.sealOAuthTokens(response, attempt.Settings, "")
		if err != nil {
			return err
		}
		err = ts.Connection().UpdateOneID(current.ID).SetAuthorizationEncrypted(sealed).
			SetSettingsVersion(narrow.Int32(int64(attempt.Version))).Exec(ctx)
		if err != nil {
			return err
		}
		if err := dropRefreshedGrant(ctx, ts, current.ID); err != nil {
			return err
		}
		return m.RenewCredentials(ctx, ts, current.ID)
	})
}

// verifyCallback refuses a callback the Provider's adapter does not verify, one of a Provider that
// signs none included, with the refusal of an invalid callback.
func (m *Module) verifyCallback(ctx context.Context, request *v1.OAuthRequest) error {
	response, err := m.catalog.OAuth(ctx, request)
	if err != nil {
		return err
	}
	switch issue := response.GetIssue(); issue.GetKind() {
	case v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		if !response.GetCallbackVerified() {
			return errOAuthCallback
		}
		return nil
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return errOAuthCallback
	default:
		return oauthIssue(issue)
	}
}

// errAccountFree rolls back the trial of refuseTakenAccount.
var errAccountFree = errors.New("connections: the external account is free")

// refuseTakenAccount refuses an account another Connection holds, before a token is asked for.
// Another Workspace may have the account, which only its unique index knows, and new tokens could end
// those it holds: the Connection is made once on a transaction that is rolled back, so the constraint
// answers. A conflict asks the Provider for nothing: a revocation can end the account's whole
// authorization of the app, the other Workspace's included.
func (m *Module) refuseTakenAccount(ctx context.Context, s *scoped.Scoped, attempt oauthAttempt) error {
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if _, err := createOAuthAccount(ctx, ts, attempt, ""); err != nil {
			return err
		}
		return errAccountFree
	})
	if errors.Is(err, errAccountFree) {
		return nil
	}
	return err
}

// connectOAuthAccount connects a new account with the tokens request brings. A Provider that signs no
// callback reaches it with no conflict looked for yet: the constraint refuses it after the exchange, and
// the tokens are dropped, which leaves the account's earlier grants working (ADR 0402).
func (m *Module) connectOAuthAccount(ctx context.Context, s *scoped.Scoped, attempt oauthAttempt, request *v1.OAuthRequest) (*ent.Connection, error) {
	response, err := m.askGrant(ctx, request)
	if err != nil {
		return nil, err
	}
	sealed, err := m.sealOAuthTokens(response, attempt.Settings, "")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), answerRecordTimeout)
	defer cancel()
	var row *ent.Connection
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		row, err = createOAuthAccount(ctx, ts, attempt, sealed)
		return err
	})
	return row, err
}

func (m *Module) claimOAuthAttempt(ctx context.Context, s *scoped.Scoped, callbackQuery string) (oauthAttempt, string, error) {
	if len(callbackQuery) > maxOAuthQueryBytes || s.Actor().Kind != scoped.ActorUser || s.Actor().ID == "" {
		return oauthAttempt{}, "", errOAuthCallback
	}
	query, err := url.ParseQuery(callbackQuery)
	if err != nil || len(query["state"]) != 1 || query.Get("state") == "" {
		return oauthAttempt{}, "", errOAuthCallback
	}
	state := query.Get("state")
	hash := provideroauthattempt.StateHashEQ(credentials.HashSecret(state))
	actor := provideroauthattempt.ActorIDEQ(s.Actor().ID)
	live := provideroauthattempt.ExpiresAtGT(m.now())
	row, err := s.ProviderOAuthAttempt().Query().Where(hash, actor, live).Only(ctx)
	if ent.IsNotFound(err) {
		return oauthAttempt{}, "", errOAuthCallback
	}
	if err != nil {
		return oauthAttempt{}, "", err
	}
	count, err := s.ProviderOAuthAttempt().Delete().Where(hash, actor, live).Exec(ctx)
	if err != nil {
		return oauthAttempt{}, "", err
	}
	if count != 1 {
		return oauthAttempt{}, "", errOAuthCallback
	}
	attempt, err := secrets.OpenJSON[oauthAttempt](m.cipher, row.PayloadEncrypted)
	if err != nil {
		return oauthAttempt{}, "", err
	}
	return attempt, state, nil
}

// mayAuthorize refuses an attempt that is not of the account of row, or that row may not take.
func mayAuthorize(ctx context.Context, s *scoped.Scoped, row *ent.Connection, attempt oauthAttempt, manifest *v1.ProviderManifest) error {
	if !row.CanChangeAuthorization {
		return errManagedAction
	}
	if row.ExternalAccount == nil {
		return ErrNotFound
	}
	if row.ProviderID != attempt.ProviderID || *row.ExternalAccount != attempt.Account {
		return errDifferentAccount
	}
	state, err := readState(ctx, s, row.ID)
	if err != nil {
		return err
	}
	if !providerexec.ReadsSettings(manifest, narrow.Uint32(int64(row.SettingsVersion))) && state.SettingsStoppedAt == nil {
		return errSettingsChanged
	}
	return nil
}

func createOAuthAccount(ctx context.Context, s *scoped.Scoped, attempt oauthAttempt, sealed string) (*ent.Connection, error) {
	var row *ent.Connection
	err := oauthConstraints.Write(ctx, s, func() error {
		var err error
		row, err = s.Connection().Create().
			SetProviderID(attempt.ProviderID).SetName(attempt.Name).
			SetSettingsVersion(narrow.Int32(int64(attempt.Version))).SetExternalAccount(attempt.Account).SetAuthorizationEncrypted(sealed).
			SetManaged(false).SetCanChangeAuthorization(true).SetCanSetPause(true).SetCanDelete(true).
			SetReceptionKey(credentials.GenerateIngestKey()).Save(ctx)
		if err != nil {
			return err
		}
		return createState(ctx, s, row.ID)
	})
	return row, err
}

// grantAccount is an account whose grant is asked for, refreshed or ended.
type grantAccount struct {
	provider providers.ID
	version  uint32
	id       string
	settings map[string]string
}

func (a oauthAttempt) account() grantAccount {
	return grantAccount{provider: a.ProviderID, version: a.Version, id: a.Account, settings: a.Settings}
}

func grantAccountOf(row *ent.Connection, auth oauthAuthorization) grantAccount {
	return grantAccount{
		provider: row.ProviderID, version: narrow.Uint32(int64(row.SettingsVersion)), id: *row.ExternalAccount, settings: auth.Settings,
	}
}

// by is the account as the executor reaches it: by the app whose grant it is.
func (a grantAccount) by(app providercatalog.OAuthApp) *v1.Account {
	client := &v1.OAuthClient{ClientId: app.ClientID, ClientSecret: app.ClientSecret, Settings: a.settings}
	return &v1.Account{
		ProviderId: string(a.provider), SettingsVersion: a.version, Id: a.id, Access: &v1.Account_OauthClient{OauthClient: client},
	}
}

// withoutSecret is the app for an operation that has no use for its secret.
func withoutSecret(app providercatalog.OAuthApp) providercatalog.OAuthApp {
	app.ClientSecret = ""
	return app
}

func readOAuthAccount(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.ExternalAccountNotNil()).WithSystemState().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

func (m *Module) sealOAuthTokens(response *v1.OAuthResponse, settings map[string]string, refreshOf string) (string, error) {
	authorization, err := m.authorizationOf(response.GetTokens())
	if err != nil {
		return "", err
	}
	// Only a Member can authorize again, so the grant must be one that can be refreshed.
	if authorization.RefreshToken == "" || authorization.RefreshExpiresAt.IsZero() {
		return "", ErrVerificationUnavailable
	}
	authorization.Settings, authorization.RefreshOf = settings, refreshOf
	return secrets.SealJSON(m.cipher, authorization)
}

// authorizationOf reads the tokens of an adapter's answer, refusing an incomplete one. A refresh token
// may be left out, and so may its expiry.
func (m *Module) authorizationOf(tokens *v1.OAuthTokens) (oauthAuthorization, error) {
	// Guard duration conversion.
	const maxSeconds = int64((10 * 365 * 24 * time.Hour) / time.Second)
	expires, refreshExpires := tokens.GetExpiresInSeconds(), tokens.GetRefreshExpiresInSeconds()
	if tokens.GetAccessToken() == "" || expires <= 0 || expires > maxSeconds || refreshExpires < 0 || refreshExpires > maxSeconds {
		return oauthAuthorization{}, ErrVerificationUnavailable
	}
	now := m.now()
	authorization := oauthAuthorization{
		AccessToken: tokens.GetAccessToken(), RefreshToken: tokens.GetRefreshToken(),
		ExpiresAt:     now.Add(time.Duration(expires) * time.Second),
		GrantedScopes: slices.Clone(tokens.GetGrantedScopes()),
	}
	if refreshExpires > 0 {
		authorization.RefreshExpiresAt = now.Add(time.Duration(refreshExpires) * time.Second)
	}
	return authorization, nil
}

func oauthIssue(issue *v1.Issue) error {
	switch issue.GetKind() {
	case v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return nil
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return errReplacementRejected
	case v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:
		return &issueError{issue: IssueRequestRefused, refusal: errRequestRefused}
	default:
		return providerexecutor.Throttle(issue, ErrVerificationUnavailable)
	}
}

// OAuthMetadata is the account information a Workspace Member can read.
type OAuthMetadata struct {
	Account          string
	HasAuthorization bool
	GrantedScopes    []string
}

// oauthMetadata reads the last recorded grant without checking or refreshing it.
func (m *Module) oauthMetadata(row *ent.Connection) (*OAuthMetadata, error) {
	if row.ExternalAccount == nil {
		return nil, nil
	}
	metadata := &OAuthMetadata{Account: *row.ExternalAccount}
	if row.AuthorizationEncrypted == "" {
		return metadata, nil
	}
	auth, err := m.openGrant(row)
	if err != nil {
		return nil, err
	}
	metadata.HasAuthorization = true
	metadata.GrantedScopes = auth.GrantedScopes
	return metadata, nil
}

// currentOAuth reads the grant of an OAuth account, refreshed first when its access token is about to
// expire. One refresh serves everyone who needs it: the others wait for it.
func (m *Module) currentOAuth(ctx context.Context, s *scoped.Scoped, id int64, requireActive bool) (*ent.Connection, oauthAuthorization, error) {
	row, auth, err := m.readOAuth(ctx, s, id, requireActive)
	if err != nil || m.unexpired(auth) {
		return row, auth, err
	}
	if !auth.RefreshExpiresAt.After(m.now()) {
		return nil, oauthAuthorization{}, errOAuthRequired
	}
	config, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		return nil, oauthAuthorization{}, err
	}
	if !providerexec.ReadsSettings(config.Manifest, narrow.Uint32(int64(row.SettingsVersion))) {
		return nil, oauthAuthorization{}, errSettingsChanged
	}
	row, leased, err := m.leaseGrant(ctx, s, id, func(_ context.Context, _ *scoped.Scoped, current *ent.Connection) (bool, error) {
		if requireActive && current.Paused {
			return false, ErrNotFound
		}
		var err error
		auth, err = m.openGrant(current)
		return !m.unexpired(auth), err
	})
	if err != nil || !leased {
		return row, auth, err
	}
	request := &v1.OAuthRequest{
		Account:   grantAccountOf(row, auth).by(config.App),
		Operation: &v1.OAuthRequest_Refresh{Refresh: &v1.OAuthRefresh{RefreshToken: auth.RefreshToken}},
	}
	row, err = m.changeGrant(ctx, s, row, request, func(ctx context.Context, ts *scoped.Scoped, current *ent.Connection, response *v1.OAuthResponse) error {
		// The settings as they are now: a rewrite for a newer adapter may have replaced them meanwhile.
		kept, err := m.openGrant(current)
		if err != nil {
			return err
		}
		authorized, err := m.openOAuth(current.AuthorizationEncrypted)
		if err != nil {
			return err
		}
		sealed, err := m.sealOAuthTokens(response, kept.Settings, grantDigest(authorized))
		if err != nil {
			return err
		}
		return writeRefreshedGrant(ctx, ts, current.ID, sealed)
	})
	if errors.Is(err, errReplacementRejected) {
		err = errOAuthRequired
	}
	if err != nil {
		return nil, oauthAuthorization{}, err
	}
	auth, err = m.openGrant(row)
	return row, auth, err
}

// unexpired tells whether the access token still serves the call it is read for.
func (m *Module) unexpired(auth oauthAuthorization) bool {
	return auth.ExpiresAt.After(m.now().Add(refreshSkew))
}

func (m *Module) readOAuth(ctx context.Context, s *scoped.Scoped, id int64, requireActive bool) (*ent.Connection, oauthAuthorization, error) {
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return nil, oauthAuthorization{}, err
	}
	if requireActive && row.Paused {
		return nil, oauthAuthorization{}, ErrNotFound
	}
	auth, err := m.openGrant(row)
	return row, auth, err
}

func (m *Module) openOAuth(sealed string) (oauthAuthorization, error) {
	if sealed == "" {
		return oauthAuthorization{}, errOAuthRequired
	}
	return secrets.OpenJSON[oauthAuthorization](m.cipher, sealed)
}

// RevokeOAuth removes provider access while retaining the Connection's identity for reauthorization.
func (m *Module) RevokeOAuth(ctx context.Context, s *scoped.Scoped, id int64) error {
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return err
	}
	if held, err := mayRevoke(ctx, s, row); err != nil || !held {
		return err
	}
	// A refresh of its own first: its tokens stay when the revocation then fails.
	if _, _, err := m.currentOAuth(ctx, s, id, false); err != nil {
		return err
	}
	var auth oauthAuthorization
	leased, held, err := m.leaseGrant(ctx, s, id, func(ctx context.Context, ts *scoped.Scoped, current *ent.Connection) (bool, error) {
		held, err := mayRevoke(ctx, ts, current)
		if err != nil || !held {
			return false, err
		}
		auth, err = m.openGrant(current)
		return true, err
	})
	if err != nil || !held {
		return err
	}
	request := &v1.OAuthRequest{
		Account:   grantAccountOf(leased, auth).by(providercatalog.OAuthApp{}),
		Operation: &v1.OAuthRequest_Revoke{Revoke: &v1.OAuthRevoke{AccessToken: auth.AccessToken}},
	}
	// A Provider that takes back no grant leaves that to the account's owner, and the app forgets it.
	ask := func(ctx context.Context) (*v1.OAuthResponse, error) {
		response, err := m.askGrant(ctx, request)
		if response.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_UNSUPPORTED {
			return response, nil
		}
		return response, err
	}
	_, err = m.changeGrantBy(ctx, s, leased, ask, func(ctx context.Context, ts *scoped.Scoped, _ *ent.Connection, _ *v1.OAuthResponse) error {
		if err := ts.Connection().UpdateOneID(id).SetAuthorizationEncrypted("").Exec(ctx); err != nil {
			return err
		}
		return dropRefreshedGrant(ctx, ts, id)
	})
	return err
}

// mayRevoke refuses the revocation of a grant that must stay, and tells whether there is one.
func mayRevoke(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (bool, error) {
	if !row.CanChangeAuthorization {
		return false, errManagedAction
	}
	subscribed, err := topicSubscriptionsInUse(ctx, s, row.ID)
	if err != nil {
		return false, err
	}
	if subscribed {
		return false, errInUse
	}
	audiences, err := adAudiencesInUse(ctx, s, row.ID)
	if err != nil {
		return false, err
	}
	if audiences {
		return false, errInUse
	}
	return row.AuthorizationEncrypted != "", nil
}

// prepareOAuthAccount completes input and its settings, values, with what is stored of the Connection
// it authorizes again, whose account it may not change, and returns the scopes to ask for once more.
func (m *Module) prepareOAuthAccount(ctx context.Context, s *scoped.Scoped, config providercatalog.OAuthSettings, input *OAuthStartInput, values map[string]string) ([]string, error) {
	identity := config.AccountProperty()
	account := strings.TrimSpace(values[identity])
	values[identity] = account
	if input.ConnectionID == 0 {
		name, err := validation.Name(input.Name)
		if err != nil {
			return nil, err
		}
		input.Name = name
		return nil, nil
	}
	row, err := readOAuthAccount(ctx, s, input.ConnectionID)
	if err != nil {
		return nil, err
	}
	if !row.CanChangeAuthorization {
		return nil, errManagedAction
	}
	if row.ProviderID != input.ProviderID || (account != "" && account != *row.ExternalAccount) {
		return nil, errDifferentAccount
	}
	values[identity] = *row.ExternalAccount

	if row.AuthorizationEncrypted == "" {
		return nil, nil
	}
	auth, err := m.openGrant(row)
	if err != nil {
		return nil, err
	}
	for name, value := range auth.Settings {
		given, ok := values[name]
		if !ok || (given == "" && config.AccountSchema().IsSecret(name)) {
			values[name] = value
		}
	}
	if config.Manifest.GetOauth().GetSupportsIncrementalScopes() {
		return auth.GrantedScopes, nil
	}
	return nil, nil
}
