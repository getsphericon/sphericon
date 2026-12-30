package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// A keyed account (providercatalog.Setup.Keyed) authorizes by a client ID and a secret of its own. The
// keys are its authorization and go to no operation but the one that brings a token. The token is kept
// in the system state, as a refreshed OAuth grant is. A Provider may limit how many an account has at
// once, so there is one: it is refreshed, and the keys bring another only when the Provider refuses the
// refresh (ADR 0401).

// tokenReplacementPause keeps an account whose every token is refused, a suspended one for one, from
// using up those the Provider allows.
const tokenReplacementPause = time.Hour

// errTokenLimit is the refusal of a Provider that issues the account no more tokens. The app revokes
// none by itself: it cannot tell which of them another program uses.
var errTokenLimit = validation.RefuseField(fieldname.Authorization, "connections: the account has every token the provider allows", i18n.ErrorsConnectionTokenLimit)

type accountKeys struct {
	clientID, clientSecret string
}

func keysOf(authorization map[string]string) accountKeys {
	return accountKeys{
		clientID: authorization[providercatalog.ClientIDSetting], clientSecret: authorization[providercatalog.ClientSecretSetting],
	}
}

// digest names the keys a token came from, the same under any encryption key.
func (k accountKeys) digest() string {
	sum := sha256.Sum256([]byte(k.clientID + "\x00" + k.clientSecret))
	return hex.EncodeToString(sum[:])
}

// keyedConnection is what an adapter gets of a keyed account: the token and the settings beside the keys.
func keyedConnection(account OpenedAccount, token oauthAuthorization) *v1.OAuthConnection {
	settings := maps.Clone(account.Authorization)
	delete(settings, providercatalog.ClientIDSetting)
	delete(settings, providercatalog.ClientSecretSetting)
	return &v1.OAuthConnection{Account: keysOf(account.Authorization).clientID, AccessToken: token.AccessToken, Settings: settings}
}

// openToken opens the token the keys brought the locked or read row, the zero one when there is none or
// it is of other keys.
func (m *Module) openToken(row *ent.Connection, keys accountKeys) (oauthAuthorization, error) {
	state := row.Edges.SystemState
	if state == nil || state.RefreshedAuthorizationEncrypted == "" {
		return oauthAuthorization{}, nil
	}
	token, err := m.openOAuth(state.RefreshedAuthorizationEncrypted)
	if err != nil || token.RefreshOf != keys.digest() {
		return oauthAuthorization{}, err
	}
	return token, nil
}

// authorizeKeyed gives the account opened from a Connection its token, asking the Provider for one when
// the kept one is about to expire or is refused, the token the Provider no longer takes. One that
// itself replaced a refused token lately stays. One change serves everyone who needs it: the others
// wait for it.
func (m *Module) authorizeKeyed(ctx context.Context, s *ent.Scoped, account OpenedAccount, refused string) (OpenedAccount, error) {
	keys := keysOf(account.Authorization)
	var token oauthAuthorization
	needs := func(_ context.Context, _ *ent.Scoped, current *ent.Connection) (needed bool, err error) {
		if current.AuthorizationEncrypted != account.sealed {
			return false, errSettingsChanged
		}
		token, err = m.openToken(current, keys)
		replaceable := token.AccessToken == refused && m.now().Sub(token.ReplacedAt) >= tokenReplacementPause
		return !m.unexpired(token) || replaceable, err
	}
	row, err := s.Connection().Query().Where(connection.ID(account.ID)).WithSystemState().Only(ctx)
	if ent.IsNotFound(err) {
		return OpenedAccount{}, ErrNotFound
	}
	if err != nil {
		return OpenedAccount{}, err
	}
	needed, err := needs(ctx, s, row)
	if err == nil && needed {
		row, needed, err = m.leaseGrant(ctx, s, account.ID, needs)
	}
	if err != nil {
		return OpenedAccount{}, err
	}
	if needed {
		ask := func(ctx context.Context) (*v1.OAuthResponse, error) { return m.askToken(ctx, account, token) }
		_, err = m.changeGrantBy(ctx, s, row, ask, func(ctx context.Context, ts *ent.Scoped, current *ent.Connection, response *v1.OAuthResponse) error {
			// The refresh token may be spent, so what it brought is kept for the same keys sealed anew. Other
			// keys, which an edit saved meanwhile, have a token of their own.
			saved, err := secrets.OpenJSON[map[string]string](m.cipher, current.AuthorizationEncrypted)
			if err != nil || keysOf(saved) != keys {
				return errors.Join(errSettingsChanged, err)
			}
			var replacedAt time.Time
			if refused != "" && token.AccessToken == refused {
				replacedAt = m.now()
			}
			var sealed string
			token, sealed, err = m.sealToken(response, keys, replacedAt)
			if err != nil {
				return err
			}
			return writeRefreshedGrant(ctx, ts, current.ID, sealed)
		})
		if err != nil {
			return OpenedAccount{}, err
		}
	}
	account.oauth = keyedConnection(account, token)
	return account, nil
}

// issueToken gives an account that is not saved yet a token of its keys, and the token sealed to be
// saved with it.
func (m *Module) issueToken(ctx context.Context, account OpenedAccount) (OpenedAccount, string, error) {
	response, err := m.askToken(ctx, account, oauthAuthorization{})
	if err != nil {
		return OpenedAccount{}, "", err
	}
	token, sealed, err := m.sealToken(response, keysOf(account.Authorization), time.Time{})
	if err != nil {
		return OpenedAccount{}, "", err
	}
	account.oauth = keyedConnection(account, token)
	return account, sealed, nil
}

// askToken refreshes token, and asks for one by the keys when there is none to refresh or the Provider
// refuses it. A Provider that cannot be asked has refused nothing.
func (m *Module) askToken(ctx context.Context, account OpenedAccount, token oauthAuthorization) (*v1.OAuthResponse, error) {
	keys := keysOf(account.Authorization)
	ask := func(request *v1.OAuthRequest) (*v1.OAuthResponse, error) {
		request.Settings = keyedConnection(account, token).GetSettings()
		app := providercatalog.OAuthApp{ClientID: keys.clientID, ClientSecret: keys.clientSecret}
		return m.askGrant(ctx, oauthRequest(account.Provider, account.Version, keys.clientID, app, request))
	}
	if token.RefreshToken != "" && (token.RefreshExpiresAt.IsZero() || token.RefreshExpiresAt.After(m.now())) {
		response, err := ask(&v1.OAuthRequest{Operation: &v1.OAuthRequest_Refresh{Refresh: &v1.OAuthRefresh{RefreshToken: token.RefreshToken}}})
		if !errors.Is(err, errReplacementRejected) {
			return response, err
		}
	}
	response, err := ask(&v1.OAuthRequest{Operation: &v1.OAuthRequest_ClientCredentials{ClientCredentials: &v1.OAuthClientCredentials{}}})
	switch {
	case errors.Is(err, errReplacementRejected):
		return nil, &issueError{issue: IssueInvalidCredentials, refusal: errAuthorizationRejected}
	case response.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		return nil, &issueError{issue: IssueSetupRequired, refusal: errTokenLimit}
	}
	return response, err
}

func (m *Module) sealToken(response *v1.OAuthResponse, keys accountKeys, replacedAt time.Time) (oauthAuthorization, string, error) {
	token, err := m.authorizationOf(response.GetTokens())
	if err != nil {
		return oauthAuthorization{}, "", err
	}
	token.RefreshOf, token.ReplacedAt = keys.digest(), replacedAt
	sealed, err := secrets.SealJSON(m.cipher, token)
	return token, sealed, err
}

// CallAs makes call as the account of binding, and once more with another token when the Provider refused
// the one it has before it expired, which its owner may have ended there: call says so in refused. When no
// second call answers, the first answer stands, beside the error of why.
func (m *Module) CallAs[T any](ctx context.Context, s *ent.Scoped, binding AccountBinding, call func(AccountBinding) (answer T, refused bool, err error)) (T, error) {
	first, refused, err := call(binding)
	if binding.keyed == nil || !refused {
		return first, err
	}
	token := binding.OAuth.GetAccessToken()
	account, failure := m.authorizeKeyed(ctx, s, *binding.keyed, token)
	if failure != nil {
		return first, failure
	}
	if account.oauth.GetAccessToken() == token {
		return first, err
	}
	binding.OAuth = account.oauth
	second, _, failure := call(binding)
	if failure != nil {
		return first, failure
	}
	return second, nil
}

// inspectAccount asks the Provider about the account of binding, and returns it with the token the
// answer is about.
func (m *Module) inspectAccount(ctx context.Context, s *ent.Scoped, binding AccountBinding) (AccountBinding, providercatalog.Inspection, error) {
	asked := binding
	inspection, err := m.CallAs(ctx, s, binding, func(as AccountBinding) (providercatalog.Inspection, bool, error) {
		asked = as
		inspection := m.inspectBinding(ctx, as)
		return inspection, inspection.Report.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, nil
	})
	return asked, inspection, err
}

// inspectKeyed gives a saved keyed account a token the Provider takes, if there is one, and what the
// Provider says of the account.
func (m *Module) inspectKeyed(ctx context.Context, s *ent.Scoped, account OpenedAccount) (OpenedAccount, providercatalog.Inspection, error) {
	account, err := m.authorizeKeyed(ctx, s, account, "")
	if err != nil {
		return OpenedAccount{}, providercatalog.Inspection{}, err
	}
	feed, err := m.checkedFeed(ctx, s, account.ID, account.Setup.AccountCapabilities)
	if err != nil {
		return OpenedAccount{}, providercatalog.Inspection{}, err
	}
	binding, inspection, err := m.inspectAccount(ctx, s, AccountBinding{
		ProviderID: account.Provider, Version: account.Version, AccountID: account.AccountID, OAuth: account.oauth, keyed: &account,
		warehouseFeed: feed,
	})
	account.oauth = binding.OAuth
	return account, inspection, err
}

// checkEdited checks the edited authorization of a saved account, previous being the one it replaces.
// Keys that stay keep their token, and an edit to another account's asks for none.
func (m *Module) checkEdited(ctx context.Context, s *ent.Scoped, account OpenedAccount, previous map[string]string) (authorizationCheck, error) {
	if account.Setup.Keyed && keysOf(previous) == keysOf(account.Authorization) {
		var err error
		if account, _, err = m.inspectKeyed(ctx, s, account); err != nil {
			return authorizationCheck{}, err
		}
	}
	return m.checkNewAuthorization(ctx, account)
}

// checkKeyed checks a keyed account, whose keys may bring no token.
func (m *Module) checkKeyed(ctx context.Context, s *ent.Scoped, account OpenedAccount) (CheckReport, error) {
	_, inspection, err := m.inspectKeyed(ctx, s, account)
	if refused, ok := errors.AsType[*issueError](err); ok {
		access := CheckUnavailable
		if refused.issue == IssueRequestRefused {
			access = CheckUnknown
		}
		return CheckReport{Access: access, Issue: refused.issue}, nil
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindUnavailable {
		return CheckReport{Access: CheckUnknown, Issue: IssueTemporarilyUnavailable}, ctx.Err()
	}
	if err != nil {
		return CheckReport{}, err
	}
	result := checkReport(inspection.Report, account.Setup.Account, account.Setup.AccountCapabilities, false)
	addResourceChecks(&result, inspection.Report, account.Setup.DataSource)
	return result, nil
}
