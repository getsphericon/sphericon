package connections

import (
	"context"
	"errors"
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

type CheckState = accountcheck.CheckState
type CheckIssue = accountcheck.CheckIssue
type HookState = accountcheck.HookState

const (
	CheckAvailable   = accountcheck.CheckAvailable
	CheckUnavailable = accountcheck.CheckUnavailable
	CheckUnknown     = accountcheck.CheckUnknown

	IssueUnsupported            = accountcheck.IssueUnsupported
	IssueInvalidCredentials     = accountcheck.IssueInvalidCredentials
	IssuePermissionDenied       = accountcheck.IssuePermissionDenied
	IssueSetupRequired          = accountcheck.IssueSetupRequired
	IssueRequestRefused         = accountcheck.IssueRequestRefused
	IssueTemporarilyUnavailable = accountcheck.IssueTemporarilyUnavailable

	HookSetupRequired = accountcheck.HookSetupRequired
	HookConfigured    = accountcheck.HookConfigured
	HookVerified      = accountcheck.HookVerified
)

// WarningCode is what a check or a sender's setting found wrong, from a closed set the console
// words itself (ADR 0319).
type WarningCode string

// WarningSettingNotFound says the Provider has no resource of the name the property holds.
const WarningSettingNotFound WarningCode = "settingNotFound"

// WarningSettingsOutdated says a sender's values are of a settings version its account has left and
// could not be translated, so that nothing is sent through it until it is saved again (ADR 0349). It
// concerns no one property.
const WarningSettingsOutdated WarningCode = "settingsOutdated"

// CheckWarning is a code and the use schema property it concerns.
type CheckWarning struct {
	Code     WarningCode
	Property string
}

type CheckReport struct {
	Warnings []CheckWarning
	Access   CheckState
	Issue    CheckIssue
	// Setting is the property of the account's schema that Issue is about, "" when none is known.
	Setting            string
	Permissions        []PermissionCheck
	Features           []FeatureCheck
	AccountBalance     *AccountBalance
	ImportStreams      []ResourceCheck
	SubscriptionTopics []ResourceCheck
	// Senders are what the Provider says of each sender it is asked about on its own (ADR 0403),
	// which the Integrations module reads.
	Senders []SenderCheck

	// schema is the account's, which titles a setting; nil for an account without settings.
	schema *providercatalog.Schema
}

// SenderCheck is what a check found of one sender of the account: whether it can send, and the
// limits read of it, nil where the Provider reports none.
type SenderCheck struct {
	IntegrationID     int64
	Name              string
	Availability      CheckState
	Issue             CheckIssue
	PerSecond, PerDay *int
}

// IssueOf is the issue of a Provider's check answer, "" for none.
func IssueOf(issue *integrationv1.Issue) CheckIssue { return checkIssue(issue) }

// CheckStateOf is the state an adapter reports, as the app names it.
func CheckStateOf(state integrationv1.CheckState) CheckState { return checkState(state) }

type FeatureCheck = accountcheck.Feature[providercatalog.Capability]

type ResourceCheck struct {
	ID           string
	Availability CheckState
	Issue        CheckIssue
}

type PermissionCheck struct {
	Permission   string
	Availability CheckState
}

type AccountBalance struct {
	Amount   float64
	Currency string
}

// Check inspects authorization without sending or changing activation state. A Warehouse feed of the Connection is
// in the report when it is wanted, and of a Provider that offers nothing else.
func (m *Module) Check(ctx context.Context, s *ent.Scoped, id int64, feed FeedWanted) (CheckReport, error) {
	row, err := readConnection(ctx, s, id, bindingFields)
	if err != nil {
		return CheckReport{}, err
	}
	report, err := m.checkProvider(ctx, s, row, feed)
	if err != nil || report.Issue == "" && report.Access == CheckAvailable {
		return report, err
	}
	return report, m.recordConnectionSetupIssue(ctx, s, id, "check", report.Issue)
}

func (m *Module) checkProvider(ctx context.Context, s *ent.Scoped, row *ent.Connection, wanted FeedWanted) (CheckReport, error) {
	if row.ExternalAccount != nil {
		return m.checkOAuth(ctx, s, row.ID, wanted)
	}
	auth, err := m.openAccount(ctx, row)
	if err != nil {
		return CheckReport{}, err
	}
	if err := auth.Setup.RequireAccountCheck(); err != nil {
		return CheckReport{}, err
	}
	if auth.Setup.ConnectsAccount || auth.Setup.Keyed {
		feed, err := m.checkedFeed(ctx, s, row.ID, accountcheck.FeedUse{
			Taken: takesFeed(auth.Setup.AccountCapabilities), Alone: auth.Setup.WarehouseFeedAlone, Wanted: bool(wanted),
		})
		if err != nil {
			return CheckReport{}, err
		}
		if auth.Setup.Keyed {
			return m.checkKeyed(ctx, s, auth, feed)
		}
		report := m.checkBinding(ctx, AccountBinding{
			ProviderID: auth.Provider, Version: auth.Version, AccountID: row.ProviderAccountID,
			Credentials: auth.SendCredentials(), warehouseFeed: feed,
		})
		result := checkReport(report, auth.Setup.Account, reportedCapabilities(auth.Setup.AccountCapabilities, feed), false)
		markBlank(result.Features, auth.Authorization)
		addResourceChecks(&result, report, auth.Setup.DataSource)
		return result, nil
	}
	hook, err := m.expectedHookURL(ctx, s, row.ID)
	if err != nil {
		return CheckReport{}, err
	}
	_, report := m.checkAccount(ctx, auth, hook)
	return report, nil
}

// checkAccount asks the Provider about the account, whose callbacks should reach hook (blank for no
// one URL): its answer and the report of it.
func (m *Module) checkAccount(ctx context.Context, account OpenedAccount, hook string) (*integrationv1.CheckConnectionResponse, CheckReport) {
	raw := m.catalog.CheckAccount(ctx, account.Setup, providercatalog.CheckAccountInput{
		Version: account.Version, Credentials: account.SendCredentials(), OAuth: account.oauth, AccountID: account.AccountID, ExpectedHookURL: hook,
	})
	capabilities := reportedCapabilities(account.Setup.AccountCapabilities, "")
	return raw, checkReport(raw, account.Setup.Account, capabilities, len(account.CallbackCredentials()) != 0)
}

// SenderWarnings asks the Provider of the account about the settings of a sender that uses it, and
// answers what it found wrong, by code and property. It is best effort: an account the Provider
// cannot check says nothing.
func (m *Module) SenderWarnings(ctx context.Context, auth OpenedAccount, use map[string]string) []CheckWarning {
	report := m.catalog.CheckAccount(ctx, auth.Setup, providercatalog.CheckAccountInput{
		Version: auth.Version, Credentials: auth.SendCredentials(), AccountID: auth.AccountID, UseSettings: use,
	})
	return checkReport(report, nil, nil, false).Warnings
}

// expectedHookURL is the URL the account's callbacks should reach when the account has one enabled
// sender to claim it; it is blank for an account with none or with several, where no one URL is meant.
func (m *Module) expectedHookURL(ctx context.Context, s *ent.Scoped, id int64) (string, error) {
	rows, err := senders(s, id).Where(integration.Enabled(true)).Select(integration.FieldIngestKey).Limit(2).All(ctx)
	if err != nil || len(rows) != 1 {
		return "", err
	}
	return paths.HookEndpoint.Link(rows[0].IngestKey).On(m.ingestURL), nil
}

// checkReport is the report in the app's words. schema is that of the account's settings, nil for none.
func checkReport(
	report *integrationv1.CheckConnectionResponse, schema *providercatalog.Schema, capabilities []integrationv1.Capability, callbackConfigured bool,
) CheckReport {
	result := CheckReport{
		Access: checkState(report.GetAccess()), Issue: checkIssue(report.GetIssue()), Setting: wrongSetting(report.GetIssue(), schema), schema: schema,
	}
	for _, permission := range report.GetPermissions() {
		if permission.GetPermission() == integrationv1.Permission_PERMISSION_ACCOUNT_BALANCE_READ {
			result.Permissions = append(result.Permissions, PermissionCheck{
				Permission: "accountBalanceRead", Availability: checkState(permission.GetAvailability()),
			})
		}
	}
	reported := make([]FeatureCheck, 0, len(report.GetFeatures()))
	for _, feature := range report.GetFeatures() {
		status := FeatureCheck{
			Capability:    providercatalog.CapabilityName(feature.GetCapability()),
			Availability:  checkState(feature.GetAvailability()),
			Issue:         checkIssue(feature.GetIssue()),
			Setting:       wrongSetting(feature.GetIssue(), schema),
			ForeignTables: foreignTables(feature),
		}
		if status.Issue == IssuePermissionDenied {
			status.MissingRights = accountcheck.RightNames(feature.GetMissingRights())
		}
		switch feature.GetHookState() {
		case integrationv1.HookState_HOOK_STATE_VERIFIED:
			status.HookState = HookVerified
		case integrationv1.HookState_HOOK_STATE_SETUP_REQUIRED:
			status.HookState = HookSetupRequired
		case integrationv1.HookState_HOOK_STATE_CONFIGURED, integrationv1.HookState_HOOK_STATE_UNSPECIFIED:
		}
		reported = append(reported, status)
	}
	names := make([]providercatalog.Capability, 0, len(capabilities))
	for _, capability := range capabilities {
		names = append(names, providercatalog.CapabilityName(capability))
	}
	account := accountcheck.Account{Access: result.Access, Issue: result.Issue, Setting: result.Setting}
	result.Features = accountcheck.Features(account, names, reported, providercatalog.CapabilityDeliveryCallbacks, callbackConfigured)

	for _, warning := range report.GetWarnings() {
		if warning.GetCode() == integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND && warning.GetProperty() != "" {
			result.Warnings = append(result.Warnings, CheckWarning{Code: WarningSettingNotFound, Property: warning.GetProperty()})
		}
	}
	balance := report.GetAccountBalance()
	if balance != nil && accountcheck.ValidBalance(balance.GetAmount(), balance.GetCurrency()) {
		result.AccountBalance = &AccountBalance{Amount: balance.GetAmount(), Currency: balance.GetCurrency()}
	}
	return result
}

// markBlank tells which of the settings that the features cannot use have no value among those of the account.
func markBlank(features []FeatureCheck, settings map[string]string) {
	for i := range features {
		feature := &features[i]
		feature.SettingBlank = feature.Setting != "" && settings[feature.Setting] == ""
	}
}

// RequireCapability refuses a known denial. An inconclusive read-only probe leaves activation
// available because Providers may lack a read-only operation for a permission they grant.
func (r CheckReport) RequireCapability(capability providercatalog.Capability, field string) error {
	for i := range r.Features {
		feature := &r.Features[i]
		if feature.Capability != capability {
			continue
		}
		if feature.Availability != CheckUnavailable {
			return nil
		}
		return r.refuseFeature(feature, field)
	}
	return validation.RefuseField(field, "connections: provider does not offer the capability", i18n.ErrorsProviderSetupUnsupported)
}

// RequireVerifiedCapability also refuses an inconclusive probe, with ErrVerificationUnavailable.
func (r CheckReport) RequireVerifiedCapability(capability providercatalog.Capability, field string) error {
	for i := range r.Features {
		if feature := &r.Features[i]; feature.Capability == capability && feature.Availability == CheckUnknown {
			return ErrVerificationUnavailable
		}
	}
	return r.RequireCapability(capability, field)
}

// refuseFeature says why the feature is unavailable, by the names the check gave. A setting that the account itself
// works with is told apart from one that closes the account.
func (r CheckReport) refuseFeature(feature *FeatureCheck, field string) error {
	const text = "connections: account capability unavailable"
	switch {
	case feature.Setting != "" && r.Setting == "" && feature.SettingBlank:
		return validation.RefuseField(field, text, i18n.ErrorsConnectionFeatureSettingBlank).Args(map[string]any{"Field": r.schema.TitleOf(feature.Setting)})
	case feature.Setting != "" && r.Setting == "":
		return validation.RefuseField(field, text, i18n.ErrorsConnectionFeatureSettingWrong).Args(map[string]any{"Field": r.schema.TitleOf(feature.Setting)})
	case feature.Setting != "":
		return validation.RefuseField(field, text, i18n.ErrorsConnectionSettingWrong).Args(map[string]any{"Field": r.schema.TitleOf(feature.Setting)})
	case len(feature.MissingRights) != 0:
		rights := lo.Map(feature.MissingRights, func(name string, _ int) i18n.Text { return i18n.Raw(name) })
		return validation.RefuseField(field, text, i18n.ErrorsConnectionMissingRights).Args(map[string]any{"Rights": i18n.List(rights...)})
	}
	return validation.RefuseField(field, text, issueKey(feature.Issue))
}

// wrongSetting is the setting an adapter names beside a setup that is not right, or "" for a name that is no
// property of the account's schema: nothing else an adapter writes there is shown.
func wrongSetting(issue *integrationv1.Issue, schema *providercatalog.Schema) string {
	if schema == nil || checkIssue(issue) != IssueSetupRequired {
		return ""
	}
	if _, declared := schema.Properties[issue.GetSetting()]; !declared {
		return ""
	}
	return issue.GetSetting()
}

// issueKey words the issue of a check for a Member.
func issueKey(issue CheckIssue) i18n.ID {
	switch issue {
	case IssueInvalidCredentials:
		return i18n.ErrorsConnectionAuthorizationRejected
	case IssueSetupRequired:
		return i18n.ErrorsConnectionCapabilitySetup
	case IssueRequestRefused:
		return i18n.ErrorsConnectionRequestRefused
	case IssueUnsupported:
		return i18n.ErrorsConnectionAccountUnsupported
	case "", IssuePermissionDenied, IssueTemporarilyUnavailable:
	}
	return i18n.ErrorsConnectionCapabilityPermission
}

// CheckAuthorization checks the capabilities of the same authorization used to configure the sender.
func (m *Module) CheckAuthorization(ctx context.Context, account OpenedAccount) CheckReport {
	_, report := m.checkAccount(ctx, account, "")
	return report
}

func checkState(state integrationv1.CheckState) CheckState {
	switch state {
	case integrationv1.CheckState_CHECK_STATE_AVAILABLE:
		return CheckAvailable
	case integrationv1.CheckState_CHECK_STATE_UNAVAILABLE:
		return CheckUnavailable
	case integrationv1.CheckState_CHECK_STATE_UNSPECIFIED, integrationv1.CheckState_CHECK_STATE_UNKNOWN:
	}
	return CheckUnknown
}

func checkIssue(issue *integrationv1.Issue) CheckIssue {
	switch issue.GetKind() {
	case integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return ""
	case integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return IssueUnsupported
	case integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS:
		return IssueInvalidCredentials
	case integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return IssuePermissionDenied
	case integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		return IssueSetupRequired
	case integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:
		return IssueRequestRefused
	case integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_THROTTLED:
	}
	return IssueTemporarilyUnavailable
}

func (m *Module) checkOAuth(ctx context.Context, s *ent.Scoped, id int64, wanted FeedWanted) (CheckReport, error) {
	row, auth, err := m.currentOAuth(ctx, s, id, false)
	if errors.Is(err, errOAuthRequired) {
		return CheckReport{Access: CheckUnavailable, Issue: IssueInvalidCredentials}, nil
	}
	if refused, ok := errors.AsType[*issueError](err); ok {
		return CheckReport{Access: CheckUnknown, Issue: refused.issue}, nil
	}
	// A refresh of the grant needs the Provider's OAuth setup: without one, as below, the check says it
	// could not ask. An authorized external account is never refused as unsupported
	// (accountcheck.Checkable).
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	if ok && refusal.Kind() == validation.KindUnavailable || errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return CheckReport{Access: CheckUnknown, Issue: IssueTemporarilyUnavailable}, ctx.Err()
	}
	if err != nil {
		return CheckReport{}, err
	}
	config, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		// A missing catalog is a diagnostic result for this read-only check.
		report := CheckReport{Access: CheckUnknown, Issue: IssueTemporarilyUnavailable}
		return report, ctx.Err()
	}
	feed, err := m.checkedFeed(ctx, s, id, accountcheck.FeedUse{
		Taken: takesFeed(providercatalog.AccountCapabilities(config.Manifest)), Alone: providercatalog.WarehouseFeedAlone(config.Manifest),
		Wanted: bool(wanted),
	})
	if err != nil {
		return CheckReport{}, err
	}
	return m.checkOAuthAuthorization(ctx, row, auth, config, feed), nil
}

func (m *Module) checkOAuthAuthorization(ctx context.Context, row *ent.Connection, auth oauthAuthorization, config providercatalog.OAuthSettings, feed string) CheckReport {
	manifest := config.Manifest
	report := m.checkBinding(ctx, AccountBinding{
		ProviderID: row.ProviderID, Version: narrow.Uint32(int64(row.SettingsVersion)),
		OAuth:         &integrationv1.OAuthConnection{Account: *row.ExternalAccount, AccessToken: auth.AccessToken, Settings: auth.Settings},
		warehouseFeed: feed,
	})
	result := checkReport(report, config.AccountSchema(), reportedCapabilities(providercatalog.AccountCapabilities(manifest), feed), false)
	markBlank(result.Features, auth.Settings)
	addResourceChecks(&result, report, manifest.GetDataSource())
	if result.Access != CheckAvailable {
		return result
	}
	granted := report.GetGrantedScopes()
	for _, scope := range manifest.GetOauth().GetRequiredScopes() {
		availability := CheckUnavailable
		if slices.Contains(granted, scope) {
			availability = CheckAvailable
		} else {
			result.Issue = IssuePermissionDenied
		}
		result.Permissions = append(result.Permissions, PermissionCheck{Permission: scope, Availability: availability})
	}
	for _, scope := range granted {
		if !slices.Contains(manifest.GetOauth().GetRequiredScopes(), scope) {
			result.Permissions = append(result.Permissions, PermissionCheck{Permission: scope, Availability: CheckAvailable})
		}
	}
	return result
}

func addResourceChecks(r *CheckReport, report *integrationv1.CheckConnectionResponse, definition *integrationv1.DataSourceDefinition) {
	for _, stream := range definition.GetImportStreams() {
		r.ImportStreams = append(r.ImportStreams, resourceCheck(stream.GetId(), report, report.GetImportStreams()))
	}
	for _, topic := range definition.GetSubscriptionTopics() {
		r.SubscriptionTopics = append(r.SubscriptionTopics, resourceCheck(topic.GetId(), report, report.GetSubscriptionTopics()))
	}
}

func resourceCheck(id string, report *integrationv1.CheckConnectionResponse, resources []*integrationv1.ResourceAccess) ResourceCheck {
	if report.GetAccess() == integrationv1.CheckState_CHECK_STATE_AVAILABLE {
		for _, resource := range resources {
			if resource.GetId() == id {
				return ResourceCheck{ID: id, Availability: checkState(resource.GetAvailability()), Issue: checkIssue(resource.GetIssue())}
			}
		}
	}
	return ResourceCheck{ID: id, Availability: checkState(report.GetAccess()), Issue: checkIssue(report.GetIssue())}
}
