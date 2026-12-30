package connections

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// AccountBinding identifies the stable origin and opens the credentials of a Connection, for what is not sending.
// Credentials belong to the selected executor and must never be returned by an API or logged.
type AccountBinding struct {
	ProviderID  providers.ID
	Version     uint32
	AccountID   string
	Credentials map[string]string
	OAuth       *v1.OAuthConnection
	definition  *v1.DataSourceDefinition
	// schema is that of the account's settings, nil for an account without any.
	schema      *providercatalog.Schema
	accountFree bool
	sealed      string
	// keyed is the account OAuth is the token of, nil for one that has no keys of its own.
	keyed *OpenedAccount
	// warehouseFeed names the Warehouse feed a check of the account asks about, empty to leave it out.
	warehouseFeed string
}

// heldBy says whether the Connection's row still holds the account the binding was opened from.
func (b AccountBinding) heldBy(row *ent.Connection) bool {
	return row.AuthorizationEncrypted == b.sealed && row.ProviderID == b.ProviderID && int64(row.SettingsVersion) == int64(b.Version)
}

// StableAccountID is the provider account common to imports and direct Order deliveries.
func StableAccountID(row *ent.Connection) string {
	if row.ExternalAccount != nil {
		return *row.ExternalAccount
	}
	return row.ProviderAccountID
}

func (m *Module) GetAccountBinding(ctx context.Context, s *ent.Scoped, id int64, active bool) (AccountBinding, error) {
	row, err := readConnection(ctx, s, id, bindingFields)
	if err != nil {
		return AccountBinding{}, err
	}
	if active {
		if row.Paused {
			return AccountBinding{}, ErrNotFound
		}
		// Settings the app cannot use stop the whole Connection (ADR 0349).
		state, err := readState(ctx, s, id)
		if err != nil {
			return AccountBinding{}, err
		}
		if state.SettingsStoppedAt != nil {
			return AccountBinding{}, errSettingsUnusable
		}
	}
	if row.ExternalAccount != nil {
		grant, auth, err := m.currentOAuth(ctx, s, id, active)
		if err != nil {
			return AccountBinding{}, err
		}
		setup, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
		if err != nil {
			return AccountBinding{}, err
		}
		version := narrow.Uint32(int64(grant.SettingsVersion))
		if !providerexec.ReadsSettings(setup.Manifest, version) {
			return AccountBinding{}, errSettingsChanged
		}
		return AccountBinding{ProviderID: grant.ProviderID, Version: version, AccountID: StableAccountID(grant),
			OAuth: &v1.OAuthConnection{Account: *grant.ExternalAccount, AccessToken: auth.AccessToken, Settings: auth.Settings}, definition: setup.Manifest.GetDataSource(), schema: setup.AccountSchema(), sealed: grant.AuthorizationEncrypted}, nil
	}
	account, err := m.openAccount(ctx, row)
	if err != nil {
		return AccountBinding{}, err
	}
	if err := account.Setup.RequireAccountOrigin(); err != nil {
		return AccountBinding{}, err
	}
	origin := StableAccountID(row)
	if account.Setup.AccountFree {
		origin = "connection:" + strconv.FormatInt(id, 10)
	}
	if origin == "" {
		return AccountBinding{}, ErrVerificationUnavailable
	}
	if account.Setup.Keyed {
		if account, err = m.authorizeKeyed(ctx, s, account, ""); err != nil {
			return AccountBinding{}, err
		}
		return AccountBinding{ProviderID: account.Provider, Version: account.Version, AccountID: origin, OAuth: account.oauth, definition: account.Setup.DataSource, schema: account.Setup.Account, sealed: account.sealed, keyed: &account}, nil
	}
	return AccountBinding{ProviderID: account.Provider, Version: account.Version, AccountID: origin, Credentials: account.SendCredentials(), definition: account.Setup.DataSource, schema: account.Setup.Account, accountFree: account.Setup.AccountFree, sealed: account.sealed}, nil
}

type authorizationCheck struct {
	CheckReport

	accountID string
	// token is the sealed token of a keyed account, to be saved with it.
	token string
}

// checkNewAuthorization checks the authorization of an account to be saved. Its AccountID is that of the
// Connection that takes it, empty for a new Connection. A keyed account without a token gets one. Beside a
// refusal the answer holds the report it follows from, if the Provider gave one.
func (m *Module) checkNewAuthorization(ctx context.Context, account OpenedAccount) (authorizationCheck, error) {
	setup := account.Setup
	if setup.AccountFree {
		return authorizationCheck{}, nil
	}
	var token string
	if setup.Keyed && account.oauth == nil {
		var err error
		if account, token, err = m.issueToken(ctx, account); err != nil {
			return authorizationCheck{}, err
		}
	}
	raw, report := m.checkAccount(ctx, account, "")
	if report.Issue == IssueInvalidCredentials {
		return authorizationCheck{}, errAuthorizationRejected
	}
	var id string
	if setup.ConnectsAccount && setup.Account != nil {
		id = raw.GetAccountId()
		if refusal := report.refuseAccount(); refusal != nil {
			return authorizationCheck{CheckReport: report}, refusal
		}
		if report.Issue == IssueRequestRefused {
			return authorizationCheck{}, errRequestRefused
		}
		if report.Access != CheckAvailable || id == "" || len(id) > 256 || !utf8.ValidString(id) || strings.TrimSpace(id) != id {
			return authorizationCheck{}, ErrVerificationUnavailable
		}
		if err := m.validateSelections(ctx, account, ValidateSelectionsInput{Schema: setup.Account, Values: account.Authorization}, fieldname.Authorization); err != nil {
			return authorizationCheck{}, err
		}
	}
	return authorizationCheck{CheckReport: report, accountID: id, token: token}, nil
}

// refuseAccount says why an account to be saved cannot be used, nil for one that can or is not known to. A
// setting the Provider named is refused at its own field.
func (r CheckReport) refuseAccount() error {
	switch {
	case r.Access == CheckAvailable:
		return nil
	case r.Setting != "":
		return r.schema.Refuse(r.Setting, i18n.ErrorsConnectionSettingWrong).Under(fieldname.Authorization)
	case r.Access == CheckUnknown:
		return nil
	case r.Issue == IssueSetupRequired:
		return errAccountSetup
	case r.Issue == IssueUnsupported:
		return errAccountUnsupported
	}
	return errAuthorizationRejected
}

type importAccess struct {
	account AccountBinding
	stream  *v1.ImportStream
}

// requireImportStream checks that the selected account can use the declared Import stream.
func (m *Module) requireImportStream(ctx context.Context, s *ent.Scoped, id int64, streamID string) (importAccess, error) {
	if err := m.requireDeclaredStream(ctx, s, id, streamID); err != nil {
		return importAccess{}, err
	}
	binding, err := m.GetAccountBinding(ctx, s, id, true)
	if err != nil {
		return importAccess{}, err
	}
	stream, err := providercatalog.ImportStream(binding.definition, streamID)
	if err != nil {
		return importAccess{}, err
	}
	binding, inspection, err := m.inspectAccount(ctx, s, binding)
	if err != nil {
		return importAccess{}, err
	}
	report := inspection.Report
	if err := requireResourceAccess(report, report.GetImportStreams(), streamID, fieldname.SyncMode); err != nil {
		// A stream's job waits out a check that was held back instead of counting a failed read.
		err = errors.Join(err, inspection.Held)
		return importAccess{}, err
	}
	return importAccess{account: binding, stream: stream}, nil
}

// requireSubscriptionTopic checks that the account of binding can manage the declared topic.
func (m *Module) requireSubscriptionTopic(ctx context.Context, binding AccountBinding, topicID string) error {
	if err := providercatalog.RequireTopic(binding.definition, topicID); err != nil {
		return err
	}
	report := m.checkBinding(ctx, binding)
	return requireResourceAccess(report, report.GetSubscriptionTopics(), topicID, fieldname.TopicID)
}

func (m *Module) checkBinding(ctx context.Context, binding AccountBinding) *v1.CheckConnectionResponse {
	return m.inspectBinding(ctx, binding).Report
}

// inspectBinding is checkBinding with how long the Provider's calls stay paused.
func (m *Module) inspectBinding(ctx context.Context, binding AccountBinding) providercatalog.Inspection {
	if binding.accountFree {
		return providercatalog.Inspection{Report: &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_AVAILABLE}}
	}
	request := &v1.CheckConnectionRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version,
		Credentials: binding.Credentials, Oauth: binding.OAuth, WarehouseFeed: binding.warehouseFeed,
	}
	// A grant a Member gave names its account itself; no check of it ever returned one.
	checked := binding.OAuth == nil || binding.keyed != nil
	if checked {
		request.AccountId = binding.AccountID
	}
	inspection := m.catalog.InspectConnection(ctx, request)
	report := inspection.Report
	if checked && report.GetAccess() == v1.CheckState_CHECK_STATE_AVAILABLE && report.GetAccountId() != binding.AccountID {
		return providercatalog.Inspection{Report: &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}}
	}
	return inspection
}

func requireResourceAccess(report *v1.CheckConnectionResponse, resources []*v1.ResourceAccess, id, field string) error {
	if report.GetAccess() != v1.CheckState_CHECK_STATE_AVAILABLE {
		return refuseResourceAccess(checkState(report.GetAccess()), checkIssue(report.GetIssue()), field)
	}
	for _, resource := range resources {
		if resource.GetId() == id && resource.GetAvailability() != v1.CheckState_CHECK_STATE_AVAILABLE {
			return refuseResourceAccess(checkState(resource.GetAvailability()), checkIssue(resource.GetIssue()), field)
		}
	}
	return nil
}

func refuseResourceAccess(state CheckState, issue CheckIssue, field string) error {
	if state == CheckUnknown && (issue == "" || issue == IssueTemporarilyUnavailable) {
		return ErrVerificationUnavailable
	}
	key := issueKey(issue)
	if issue == IssueUnsupported {
		key = i18n.ErrorsProviderSetupUnsupported
	}
	return &issueError{issue: issue, refusal: validation.RefuseField(field, "connections: account operation unavailable", key)}
}

// issueError is a Member's refusal beside the issue the Provider reported, which a Sync run names
// its failure by.
type issueError struct {
	issue   CheckIssue
	refusal error
}

func (e *issueError) Error() string { return e.refusal.Error() }

func (e *issueError) Unwrap() error { return e.refusal }
