package connections

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/provideroauthattempt"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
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

type OAuthStartInput struct {
	ProviderID   providers.ID `json:"ProviderID"`
	Account      string       `json:"Account"`
	Name         string       `json:"Name"`
	ConnectionID int64        `json:"ConnectionID"`
}

type oauthAttempt struct {
	OAuthStartInput

	Version  uint32 `json:"Version"`
	Verifier string `json:"Verifier"`
}

type oauthAuthorization struct {
	AccessToken      string    `json:"AccessToken"`
	RefreshToken     string    `json:"RefreshToken"`
	ExpiresAt        time.Time `json:"ExpiresAt"`
	RefreshExpiresAt time.Time `json:"RefreshExpiresAt"`
	GrantedScopes    []string  `json:"GrantedScopes"`
}

func (m *Module) StartOAuth(ctx context.Context, s *ent.Scoped, input OAuthStartInput) (string, error) {
	config, err := m.catalog.OAuthSetup(ctx, input.ProviderID)
	manifest, app := config.Manifest, config.App
	if err != nil {
		return "", err
	}
	if s.Actor().Kind != ent.ActorUser || s.Actor().ID == "" {
		return "", errOAuthCallback
	}
	previouslyGranted, err := m.prepareOAuthAccount(ctx, s, &input, manifest.GetOauth().GetSupportsIncrementalScopes())
	if err != nil {
		return "", err
	}
	if err := config.ValidateAccount(input.Account); err != nil {
		return "", err
	}
	state := strconv.FormatInt(s.WorkspaceID(), 10) + "." + rand.Text()
	start := &v1.OAuthBegin{State: state, RedirectUri: app.RedirectURI}
	if manifest.GetOauth().GetSupportsIncrementalScopes() {
		start.Scopes = append(slices.Clone(previouslyGranted), manifest.GetOauth().GetRequiredScopes()...)
		slices.Sort(start.GetScopes())
		start.Scopes = slices.Compact(start.GetScopes())
	}
	attempt := oauthAttempt{OAuthStartInput: input, Version: manifest.GetSettingsVersion()}
	if manifest.GetOauth().GetSupportsPkce() {
		attempt.Verifier = rand.Text() + rand.Text()
		start.CodeChallenge = pkceChallenge(attempt.Verifier)
	}
	response, err := m.catalog.OAuth(ctx, oauthRequest(input.ProviderID, attempt.Version, input.Account, app, &v1.OAuthRequest{Operation: &v1.OAuthRequest_Begin{Begin: start}}))
	if err != nil {
		return "", err
	}
	if err := oauthIssue(response.GetIssue()); err != nil {
		return "", err
	}
	redirect, err := url.Parse(response.GetAuthorizationUrl())
	if err != nil || redirect.Scheme != "https" || redirect.Hostname() == "" || redirect.User != nil {
		return "", errVerificationUnavailable
	}
	sealed, err := secrets.SealJSON(m.cipher, attempt)
	if err != nil {
		return "", err
	}
	if _, err := s.ProviderOAuthAttempt().Delete().Where(provideroauthattempt.ExpiresAtLTE(m.now())).Exec(ctx); err != nil {
		return "", err
	}
	err = s.ProviderOAuthAttempt().Create().SetStateHash(stateHash(state)).SetActorID(s.Actor().ID).
		SetPayloadEncrypted(sealed).SetExpiresAt(m.now().Add(oauthAttemptLifetime)).Exec(ctx)
	return redirect.String(), err
}

// CompleteOAuth saves the account a Member authorized: a new Connection, or new credentials of one
// it names, which clear what the provider said of the old ones (RenewCredentials).
func (m *Module) CompleteOAuth(ctx context.Context, s *ent.Scoped, callbackQuery string) (*ent.Connection, error) {
	row, err := m.completeOAuth(ctx, s, callbackQuery)
	return m.withStandingOrError(ctx, s, row, err)
}

func (m *Module) completeOAuth(ctx context.Context, s *ent.Scoped, callbackQuery string) (*ent.Connection, error) {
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
	var row *ent.Connection
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		var err error
		row, err = m.reserveOAuthAccount(ctx, ts, attempt)
		if err != nil {
			return err
		}
		exchange := &v1.OAuthExchange{
			State: state, RedirectUri: app.RedirectURI, CodeVerifier: attempt.Verifier, CallbackQuery: callbackQuery,
		}
		response, err := m.catalog.OAuth(ctx, oauthRequest(attempt.ProviderID, attempt.Version, attempt.Account, app,
			&v1.OAuthRequest{Operation: &v1.OAuthRequest_Exchange{Exchange: exchange}}))
		if err != nil {
			return err
		}
		sealed, err := m.sealOAuthTokens(response)
		if err != nil {
			return err
		}
		row, err = ts.Connection().UpdateOneID(row.ID).SetAuthorizationEncrypted(sealed).Save(ctx)
		if err != nil || attempt.ConnectionID == 0 {
			return err
		}
		if err := m.RenewCredentials(ctx, ts, row.ID); err != nil {
			return err
		}
		return recordOAuthChange(ctx, ts, pub, row)
	})
	return row, err
}

func (m *Module) claimOAuthAttempt(ctx context.Context, s *ent.Scoped, callbackQuery string) (oauthAttempt, string, error) {
	if len(callbackQuery) > maxOAuthQueryBytes || s.Actor().Kind != ent.ActorUser || s.Actor().ID == "" {
		return oauthAttempt{}, "", errOAuthCallback
	}
	query, err := url.ParseQuery(callbackQuery)
	if err != nil || len(query["state"]) != 1 || query.Get("state") == "" {
		return oauthAttempt{}, "", errOAuthCallback
	}
	state := query.Get("state")
	hash := provideroauthattempt.StateHashEQ(stateHash(state))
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

func (m *Module) reserveOAuthAccount(ctx context.Context, s *ent.Scoped, attempt oauthAttempt) (*ent.Connection, error) {
	if attempt.ConnectionID != 0 {
		if err := m.lockOAuthAccount(ctx, s, attempt.ConnectionID); err != nil {
			return nil, err
		}
		row, err := readOAuthAccount(ctx, s, attempt.ConnectionID)
		if err != nil {
			return nil, err
		}
		if !row.CanChangeAuthorization {
			return nil, errManagedAction
		}
		if row.ProviderID != attempt.ProviderID || *row.ExternalAccount != attempt.Account {
			return nil, errDifferentAccount
		}
		if narrow.Uint32(int64(row.SettingsVersion)) != attempt.Version {
			return nil, errSettingsChanged
		}
		return row, nil
	}
	var row *ent.Connection
	err := oauthConstraints.Write(ctx, s, func() error {
		var err error
		row, err = s.Connection().Create().
			SetOrderSubscriptionState(ordersubscription.Inactive).SetCustomerImportMode(customerimportmode.Disabled).SetProviderID(attempt.ProviderID).SetName(attempt.Name).
			SetSettingsVersion(narrow.Int32(int64(attempt.Version))).SetExternalAccount(attempt.Account).SetAuthorizationEncrypted("").
			SetManaged(false).SetCanChangeAuthorization(true).SetCanSetPause(true).SetCanDelete(true).Save(ctx)
		if err != nil {
			return err
		}
		return createState(ctx, s, row.ID)
	})
	return row, err
}

func oauthRequest(provider providers.ID, version uint32, account string, app providercatalog.OAuthApp, req *v1.OAuthRequest) *v1.OAuthRequest {
	req.ProviderId, req.SettingsVersion, req.Account, req.ClientId = string(provider), version, account, app.ClientID
	if req.GetBegin() == nil && req.GetRevoke() == nil {
		req.ClientSecret = app.ClientSecret
	}
	return req
}

func normalizeAccount(account string) string {
	return strings.TrimSpace(account)
}

func stateHash(state string) string {
	hash := sha256.Sum256([]byte(state))
	return hex.EncodeToString(hash[:])
}

func recordOAuthChange(ctx context.Context, s *ent.Scoped, pub events.Publisher, row *ent.Connection) error {
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: events.ActionConnectionAuthorizationUpdate,
		TargetType: connection.Label, TargetID: strconv.FormatInt(row.ID, 10), TargetName: row.Name,
		Diff: map[string]any{"authorization": "changed"},
	})
}

func (m *Module) lockOAuthAccount(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.LockIn(ctx, s, postgres.WorkspaceKey("connection-oauth", id))
}

func readOAuthAccount(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.ExternalAccountNotNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

func (m *Module) sealOAuthTokens(response *v1.OAuthResponse) (string, error) {
	if err := oauthIssue(response.GetIssue()); err != nil {
		return "", err
	}
	tokens := response.GetTokens()
	// Guard duration conversion and reject incomplete adapter responses.
	const maxSeconds = int64((10 * 365 * 24 * time.Hour) / time.Second)
	if tokens.GetAccessToken() == "" || tokens.GetRefreshToken() == "" ||
		tokens.GetExpiresInSeconds() <= 0 || tokens.GetExpiresInSeconds() > maxSeconds ||
		tokens.GetRefreshExpiresInSeconds() <= 0 || tokens.GetRefreshExpiresInSeconds() > maxSeconds {
		return "", errVerificationUnavailable
	}
	now := m.now()
	return secrets.SealJSON(m.cipher, oauthAuthorization{
		AccessToken: tokens.GetAccessToken(), RefreshToken: tokens.GetRefreshToken(),
		ExpiresAt:        now.Add(time.Duration(tokens.GetExpiresInSeconds()) * time.Second),
		RefreshExpiresAt: now.Add(time.Duration(tokens.GetRefreshExpiresInSeconds()) * time.Second),
		GrantedScopes:    slices.Clone(tokens.GetGrantedScopes()),
	})
}

func oauthIssue(issue v1.CheckIssue) error {
	switch issue {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return nil
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return errReplacementRejected
	default:
		return errVerificationUnavailable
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
	auth, err := m.openOAuth(row.AuthorizationEncrypted)
	if err != nil {
		return nil, err
	}
	metadata.HasAuthorization = true
	metadata.GrantedScopes = auth.GrantedScopes
	return metadata, nil
}

func (m *Module) storeSetup(ctx context.Context, row *ent.Connection, capability v1.Capability) (providercatalog.OAuthSettings, error) {
	setup, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		return providercatalog.OAuthSettings{}, err
	}
	if setup.Manifest.GetSettingsVersion() != narrow.Uint32(int64(row.SettingsVersion)) {
		return providercatalog.OAuthSettings{}, errSettingsChanged
	}
	if !slices.Contains(setup.Manifest.GetCapabilities(), capability) {
		return providercatalog.OAuthSettings{}, ErrNotFound
	}
	return setup, nil
}

// requireStoreCapability checks the current grant before activating a store use.
func (m *Module) requireStoreCapability(ctx context.Context, s *ent.Scoped, id int64, capability v1.Capability, field string) error {
	row, auth, err := m.currentOAuth(ctx, s, id, false)
	if err != nil {
		return err
	}
	setup, err := m.storeSetup(ctx, row, capability)
	if err != nil {
		return err
	}
	report := m.checkOAuthAuthorization(ctx, row, auth, setup)
	return report.RequireCapability(providercatalog.CapabilityName(capability), field)
}

// StoreAccess binds offline credentials to one active store and adapter version.
type StoreAccess struct {
	ProviderID  providers.ID
	Version     uint32
	Account     string
	AccessToken string
}

// AuthorizeStoreSync checks an active store's grant for historical imports.
func (m *Module) AuthorizeStoreSync(ctx context.Context, s *ent.Scoped, id int64) (StoreAccess, error) {
	row, auth, err := m.currentOAuth(ctx, s, id, true)
	if err != nil {
		return StoreAccess{}, err
	}
	setup, err := m.storeSetup(ctx, row, v1.Capability_CAPABILITY_COMMERCE_SYNC)
	if err != nil {
		return StoreAccess{}, err
	}
	return StoreAccess{
		ProviderID: row.ProviderID, Version: setup.Manifest.GetSettingsVersion(),
		Account: *row.ExternalAccount, AccessToken: auth.AccessToken,
	}, nil
}

func (m *Module) currentOAuth(ctx context.Context, s *ent.Scoped, id int64, requireActive bool) (*ent.Connection, oauthAuthorization, error) {
	row, auth, err := m.readOAuth(ctx, s, id, requireActive)
	if err != nil || auth.ExpiresAt.After(m.now().Add(refreshSkew)) {
		return row, auth, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		row, auth, err = m.readOAuth(ctx, ts, id, requireActive)
		if err != nil || auth.ExpiresAt.After(m.now().Add(refreshSkew)) {
			return err
		}
		auth, err = m.refreshOAuth(ctx, ts, row, auth)
		return err
	})
	return row, auth, err
}

func (m *Module) readOAuth(ctx context.Context, s *ent.Scoped, id int64, requireActive bool) (*ent.Connection, oauthAuthorization, error) {
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return nil, oauthAuthorization{}, err
	}
	if requireActive && row.Paused {
		return nil, oauthAuthorization{}, ErrNotFound
	}
	auth, err := m.openOAuth(row.AuthorizationEncrypted)
	return row, auth, err
}

func (m *Module) openOAuth(sealed string) (oauthAuthorization, error) {
	if sealed == "" {
		return oauthAuthorization{}, errOAuthRequired
	}
	return secrets.OpenJSON[oauthAuthorization](m.cipher, sealed)
}

func (m *Module) refreshOAuth(ctx context.Context, s *ent.Scoped, row *ent.Connection, auth oauthAuthorization) (oauthAuthorization, error) {
	if !auth.RefreshExpiresAt.After(m.now()) {
		return oauthAuthorization{}, errOAuthRequired
	}
	config, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	manifest, app := config.Manifest, config.App
	if err != nil {
		return oauthAuthorization{}, err
	}
	if manifest.GetSettingsVersion() != narrow.Uint32(int64(row.SettingsVersion)) {
		return oauthAuthorization{}, errSettingsChanged
	}
	response, err := m.catalog.OAuth(ctx, oauthRequest(row.ProviderID, narrow.Uint32(int64(row.SettingsVersion)), *row.ExternalAccount, app,
		&v1.OAuthRequest{Operation: &v1.OAuthRequest_Refresh{Refresh: &v1.OAuthRefresh{RefreshToken: auth.RefreshToken}}}))
	if err != nil {
		return oauthAuthorization{}, err
	}
	sealed, err := m.sealOAuthTokens(response)
	if errors.Is(err, errReplacementRejected) {
		return oauthAuthorization{}, errOAuthRequired
	}
	if err != nil {
		return oauthAuthorization{}, err
	}
	if err := s.Connection().UpdateOneID(row.ID).SetAuthorizationEncrypted(sealed).Exec(ctx); err != nil {
		return oauthAuthorization{}, err
	}
	return m.openOAuth(sealed)
}

// RevokeOAuth removes provider access while retaining the Connection's identity for reauthorization.
func (m *Module) RevokeOAuth(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		row, err := readOAuthAccount(ctx, ts, id)
		if err != nil {
			return err
		}
		if !row.CanChangeAuthorization {
			return errManagedAction
		}
		if row.OrderSubscriptionState != ordersubscription.Inactive {
			return errInUse
		}
		if row.AuthorizationEncrypted == "" {
			return nil
		}
		auth, err := m.openOAuth(row.AuthorizationEncrypted)
		if err != nil {
			return err
		}
		if !auth.ExpiresAt.After(m.now().Add(refreshSkew)) {
			auth, err = m.refreshOAuth(ctx, ts, row, auth)
			if err != nil {
				return err
			}
		}
		request := oauthRequest(row.ProviderID, narrow.Uint32(int64(row.SettingsVersion)), *row.ExternalAccount, providercatalog.OAuthApp{},
			&v1.OAuthRequest{Operation: &v1.OAuthRequest_Revoke{Revoke: &v1.OAuthRevoke{AccessToken: auth.AccessToken}}})
		response, err := m.catalog.OAuth(ctx, request)
		if err != nil {
			return err
		}
		if err := oauthIssue(response.GetIssue()); err != nil {
			return err
		}
		if err := ts.Connection().UpdateOneID(id).SetAuthorizationEncrypted("").Exec(ctx); err != nil {
			return err
		}
		return recordOAuthChange(ctx, ts, pub, row)
	})
}

func pkceChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func (m *Module) previousGrants(row *ent.Connection) ([]string, error) {
	if row.AuthorizationEncrypted == "" {
		return nil, nil
	}
	previous, err := m.openOAuth(row.AuthorizationEncrypted)
	return previous.GrantedScopes, err
}

func (m *Module) prepareOAuthAccount(ctx context.Context, s *ent.Scoped, input *OAuthStartInput, incremental bool) ([]string, error) {
	if input.ConnectionID == 0 {
		name, err := validation.Name(input.Name)
		if err != nil {
			return nil, err
		}
		input.Name = name
		input.Account = normalizeAccount(input.Account)
		return nil, nil
	}
	row, err := readOAuthAccount(ctx, s, input.ConnectionID)
	if err != nil {
		return nil, err
	}
	if !row.CanChangeAuthorization {
		return nil, errManagedAction
	}
	if row.ProviderID != input.ProviderID || (input.Account != "" && normalizeAccount(input.Account) != *row.ExternalAccount) {
		return nil, errDifferentAccount
	}
	input.Account = *row.ExternalAccount

	if incremental {
		return m.previousGrants(row)
	}
	return nil, nil
}
