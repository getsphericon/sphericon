package connections

import (
	"context"
	"errors"
	"math"
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// CheckState is whether an account check found the account, a permission or a feature available.
type CheckState string

const (
	CheckAvailable   CheckState = "available"
	CheckUnavailable CheckState = "unavailable"
	CheckUnknown     CheckState = "unknown"
)

// CheckIssue is what an account check found standing in the account's way; the zero CheckIssue is
// none.
type CheckIssue string

const (
	IssueUnsupported            CheckIssue = "unsupported"
	IssueInvalidCredentials     CheckIssue = "invalidCredentials"
	IssuePermissionDenied       CheckIssue = "permissionDenied"
	IssueSetupRequired          CheckIssue = "setupRequired"
	IssueTemporarilyUnavailable CheckIssue = "temporarilyUnavailable"
)

// HookState is whether the provider's delivery callbacks are set up to reach the app; the zero
// HookState is a feature without callbacks.
type HookState string

const (
	HookSetupRequired HookState = "setupRequired"
	HookConfigured    HookState = "configured"
	HookVerified      HookState = "verified"
)

// WarningCode is what a check or a sender's setting found wrong, from a closed set the console
// words itself (ADR 0319).
type WarningCode string

// WarningSettingNotFound says the Provider has no resource of the name the property holds.
const WarningSettingNotFound WarningCode = "settingNotFound"

// CheckWarning is a code and the use schema property it concerns.
type CheckWarning struct {
	Code     WarningCode
	Property string
}

type CheckReport struct {
	Warnings       []CheckWarning
	Access         CheckState
	Issue          CheckIssue
	Permissions    []PermissionCheck
	Features       []FeatureCheck
	AccountBalance *AccountBalance
}

type FeatureCheck struct {
	Capability   providercatalog.Capability
	Availability CheckState
	Issue        CheckIssue
	HookState    HookState
}

type PermissionCheck struct {
	Permission   string
	Availability CheckState
}

type AccountBalance struct {
	Amount   float64
	Currency string
}

// Check inspects authorization without sending or changing activation state.
func (m *Module) Check(ctx context.Context, s *ent.Scoped, id int64) (CheckReport, error) {
	metadata, err := readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldExternalAccount})
	if err != nil {
		return CheckReport{}, err
	}
	report, err := m.checkProvider(ctx, s, id, metadata)
	if err != nil || report.Issue == "" && report.Access == CheckAvailable {
		return report, err
	}
	return report, m.recordConnectionSetupIssue(ctx, s, id, "check", report.Issue)
}

func (m *Module) checkProvider(ctx context.Context, s *ent.Scoped, id int64, metadata *ent.Connection) (CheckReport, error) {
	if metadata.ExternalAccount != nil {
		return m.checkOAuth(ctx, s, id)
	}
	auth, err := m.authorize(ctx, s, id, false, m.catalog.AccountSetup)
	if err != nil {
		return CheckReport{}, err
	}
	hook, err := m.expectedHookURL(ctx, s, id)
	if err != nil {
		return CheckReport{}, err
	}
	report := m.catalog.CheckAccount(ctx, auth.Setup, providercatalog.CheckAccountInput{
		Credentials: auth.SendCredentials(), ExpectedHookURL: hook,
	})
	return checkReport(report, len(auth.CallbackCredentials()) != 0), nil
}

// SenderWarnings asks the Provider of the account about the settings of a sender that uses it, and
// answers what it found wrong, by code and property. It is best effort: an account the Provider
// cannot check says nothing.
func (m *Module) SenderWarnings(ctx context.Context, s *ent.Scoped, id int64, use map[string]string) ([]CheckWarning, error) {
	auth, err := m.authorize(ctx, s, id, false, m.catalog.AccountSetup)
	if err != nil {
		return nil, err
	}
	report := m.catalog.CheckAccount(ctx, auth.Setup, providercatalog.CheckAccountInput{
		Credentials: auth.SendCredentials(), UseSettings: use,
	})
	return checkReport(report, false).Warnings, nil
}

// expectedHookURL is the URL the account's callbacks should reach when the account has one enabled
// sender to claim it; it is blank for an account with none or with several, where no one URL is meant.
func (m *Module) expectedHookURL(ctx context.Context, s *ent.Scoped, id int64) (string, error) {
	rows, err := senders(s, id).Where(integration.Enabled(true)).Select(integration.FieldIngestKey).Limit(2).All(ctx)
	if err != nil || len(rows) != 1 {
		return "", err
	}
	return paths.HookEndpoint.Link(rows[0].IngestKey).On(m.appURL), nil
}

func checkReport(report *integrationv1.CheckConnectionResponse, callbackConfigured bool) CheckReport {
	result := CheckReport{Access: checkState(report.GetAccess()), Issue: checkIssue(report.GetIssue())}
	for _, permission := range report.GetPermissions() {
		if permission.GetPermission() == integrationv1.Permission_PERMISSION_ACCOUNT_BALANCE_READ {
			result.Permissions = append(result.Permissions, PermissionCheck{
				Permission: "accountBalanceRead", Availability: checkState(permission.GetAvailability()),
			})
		}
	}
	for _, feature := range report.GetFeatures() {
		switch feature.GetCapability() {
		case integrationv1.Capability_CAPABILITY_UNSPECIFIED,
			integrationv1.Capability_CAPABILITY_WHATSAPP_SEND,
			integrationv1.Capability_CAPABILITY_COMMERCE_SYNC,
			integrationv1.Capability_CAPABILITY_BUSINESS_EVENTS,
			integrationv1.Capability_CAPABILITY_EVENT_SOURCE,
			integrationv1.Capability_CAPABILITY_HTTP_API_GUIDE,
			integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP,
			integrationv1.Capability_CAPABILITY_HOOK_SETUP:
			continue
		case integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:
			status := FeatureCheck{Capability: providercatalog.CapabilityTelegramBot, Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue())}
			switch feature.GetHookState() {
			case integrationv1.HookState_HOOK_STATE_VERIFIED:
				status.HookState = HookVerified
			case integrationv1.HookState_HOOK_STATE_SETUP_REQUIRED:
				status.HookState = HookSetupRequired
			default:
				// Access alone says nothing about where Telegram delivers updates.
			}
			result.Features = append(result.Features, status)
		case integrationv1.Capability_CAPABILITY_EMAIL_SEND:
			result.Features = append(result.Features, FeatureCheck{
				Capability: providercatalog.CapabilityEmailSend, Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue()),
			})
		case integrationv1.Capability_CAPABILITY_SMS_SEND:
			result.Features = append(result.Features, FeatureCheck{
				Capability: providercatalog.CapabilitySMSSend, Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue()),
			})
		case integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK:
			status := FeatureCheck{Capability: providercatalog.CapabilityDeliveryCallbacks, Availability: CheckUnavailable, Issue: IssueSetupRequired, HookState: HookSetupRequired}
			if callbackConfigured {
				status.Availability = checkState(feature.GetAvailability())
				status.Issue = checkIssue(feature.GetIssue())
				status.HookState = HookConfigured
				if feature.GetHookState() == integrationv1.HookState_HOOK_STATE_VERIFIED {
					status.HookState = HookVerified
				}
			}
			result.Features = append(result.Features, status)
		}
	}
	for _, warning := range report.GetWarnings() {
		if warning.GetCode() == integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND && warning.GetProperty() != "" {
			result.Warnings = append(result.Warnings, CheckWarning{Code: WarningSettingNotFound, Property: warning.GetProperty()})
		}
	}
	balance := report.GetAccountBalance()
	if balance != nil && balance.GetCurrency() == "EUR" && !math.IsNaN(balance.GetAmount()) && !math.IsInf(balance.GetAmount(), 0) {
		result.AccountBalance = &AccountBalance{Amount: balance.GetAmount(), Currency: balance.GetCurrency()}
	}
	return result
}

func checkState(state integrationv1.CheckState) CheckState {
	switch state {
	case integrationv1.CheckState_CHECK_STATE_AVAILABLE:
		return CheckAvailable
	case integrationv1.CheckState_CHECK_STATE_UNAVAILABLE:
		return CheckUnavailable
	default:
		return CheckUnknown
	}
}

func checkIssue(issue integrationv1.CheckIssue) CheckIssue {
	switch issue {
	case integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return ""
	case integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return IssueUnsupported
	case integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS:
		return IssueInvalidCredentials
	case integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return IssuePermissionDenied
	case integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED:
		return IssueSetupRequired
	default:
		return IssueTemporarilyUnavailable
	}
}

func (m *Module) checkOAuth(ctx context.Context, s *ent.Scoped, id int64) (CheckReport, error) {
	row, auth, err := m.currentOAuth(ctx, s, id, false)
	if errors.Is(err, errOAuthRequired) || errors.Is(err, errReplacementRejected) {
		return CheckReport{Access: CheckUnavailable, Issue: IssueInvalidCredentials}, nil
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
	manifest := config.Manifest
	report := m.catalog.CheckOAuth(ctx, &integrationv1.CheckConnectionRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: narrow.Uint32(int64(row.SettingsVersion)),
		Credentials: map[string]string{config.AccountField(): *row.ExternalAccount, "accessToken": auth.AccessToken},
	})
	result := CheckReport{Access: checkState(report.GetAccess()), Issue: checkIssue(report.GetIssue())}
	if result.Access != CheckAvailable {
		return result, nil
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
	return result, nil
}
