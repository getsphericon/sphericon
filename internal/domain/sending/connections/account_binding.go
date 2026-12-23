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
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// AccountBinding identifies the stable origin and opens the credentials of a Data source Connection.
// Credentials belong to the selected executor and must never be returned by an API or logged.
type AccountBinding struct {
	ProviderID  providers.ID
	Version     uint32
	AccountID   string
	Credentials map[string]string
	OAuth       *v1.OAuthConnection
	definition  *v1.DataSourceDefinition
	accountFree bool
	sealed      string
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
	row, err := readConnection(ctx, s, id, []string{
		connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldExternalAccount,
		connection.FieldProviderAccountID, connection.FieldPaused,
	})
	if err != nil {
		return AccountBinding{}, err
	}
	if active && row.Paused {
		return AccountBinding{}, ErrNotFound
	}
	if active {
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
			OAuth: &v1.OAuthConnection{Account: *grant.ExternalAccount, AccessToken: auth.AccessToken, Settings: auth.Settings}, definition: setup.Manifest.GetDataSource(), sealed: grant.AuthorizationEncrypted}, nil
	}
	account, err := m.Authorize(ctx, s, id, active)
	if err != nil {
		return AccountBinding{}, err
	}
	if err := account.Setup.RequireDataSource(); err != nil {
		return AccountBinding{}, err
	}
	origin := StableAccountID(row)
	if account.Setup.AccountFree {
		origin = "connection:" + strconv.FormatInt(id, 10)
	}
	if origin == "" {
		return AccountBinding{}, errVerificationUnavailable
	}
	return AccountBinding{ProviderID: account.Provider, Version: account.Version, AccountID: origin, Credentials: account.SendCredentials(), definition: account.Setup.DataSource, accountFree: account.Setup.AccountFree, sealed: account.sealed}, nil
}

type authorizationCheck struct {
	CheckReport

	accountID string
}

func (m *Module) checkNewAuthorization(ctx context.Context, setup providercatalog.Setup, values map[string]string) (authorizationCheck, error) {
	if setup.AccountFree {
		return authorizationCheck{}, nil
	}
	account := SMSAccount{Provider: setup.ProviderID, Version: setup.Version, Setup: setup, Authorization: values}
	raw := m.catalog.CheckAccount(ctx, setup, providercatalog.CheckAccountInput{Version: account.Version, Credentials: account.SendCredentials()})
	report := checkReport(raw, setup.Capabilities, len(account.CallbackCredentials()) != 0)
	if report.Issue == IssueInvalidCredentials {
		return authorizationCheck{}, errAuthorizationRejected
	}
	var id string
	if setup.DataSource != nil && setup.Account != nil {
		id = raw.GetAccountId()
		if report.Access == CheckUnavailable {
			return authorizationCheck{}, errAuthorizationRejected
		}
		if report.Access != CheckAvailable || id == "" || len(id) > 256 || !utf8.ValidString(id) || strings.TrimSpace(id) != id {
			return authorizationCheck{}, errVerificationUnavailable
		}
		if err := m.validateSelections(ctx, account, ValidateSelectionsInput{Schema: setup.Account, Values: values}, fieldname.Authorization); err != nil {
			return authorizationCheck{}, err
		}
	}
	return authorizationCheck{CheckReport: report, accountID: id}, nil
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
	inspection := m.inspectBinding(ctx, binding)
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
	inspection := m.catalog.InspectConnection(ctx, &v1.CheckConnectionRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version,
		Credentials: binding.Credentials, Oauth: binding.OAuth,
	})
	report := inspection.Report
	if binding.OAuth == nil && report.GetAccess() == v1.CheckState_CHECK_STATE_AVAILABLE && report.GetAccountId() != binding.AccountID {
		return providercatalog.Inspection{Report: &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS}}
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
		return errVerificationUnavailable
	}
	key := i18n.ErrorsConnectionCapabilityPermission
	switch issue {
	case IssueInvalidCredentials:
		key = i18n.ErrorsConnectionAuthorizationRejected
	case IssueSetupRequired:
		key = i18n.ErrorsConnectionCapabilitySetup
	case IssueUnsupported:
		key = i18n.ErrorsProviderSetupUnsupported
	case "", IssuePermissionDenied, IssueTemporarilyUnavailable:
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
