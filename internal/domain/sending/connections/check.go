package connections

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	sharedses "github.com/getsphericon/integrations/ses"
	"github.com/getsphericon/integrations/shopify"
	"github.com/getsphericon/integrations/smtp"
	"github.com/getsphericon/integrations/telegram"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

type CheckReport struct {
	Access         string
	Issue          string
	Permissions    []PermissionCheck
	Features       []FeatureCheck
	AccountBalance *AccountBalance
}

type FeatureCheck struct {
	Capability   string
	Availability string
	Issue        string
	HookState    string
}

type PermissionCheck struct {
	Permission   string
	Availability string
}

type AccountBalance struct {
	Amount   float64
	Currency string
}

// Check inspects authorization without sending or changing activation state.
func (m *Module) Check(ctx context.Context, s *ent.Scoped, id int64) (CheckReport, error) {
	metadata, err := m.Get(ctx, s, id)
	if err != nil {
		return CheckReport{}, err
	}
	report, err := m.checkProvider(ctx, s, id, metadata.ProviderID)
	if err != nil || report.Issue == "" && report.Access == accessAvailable {
		return report, err
	}
	return report, m.recordConnectionSetupIssue(ctx, s, id, "check", report.Issue)
}

func (m *Module) checkProvider(ctx context.Context, s *ent.Scoped, id int64, provider string) (CheckReport, error) {
	if provider == shopify.ID {
		return m.checkOAuth(ctx, s, id)
	}
	switch provider {
	case smtp.ID, smtp.MailgunID, smtp.PostmarkID:
		account, err := m.AuthorizeSMTP(ctx, s, id, false)
		if err != nil {
			return CheckReport{}, err
		}
		setup, err := m.catalog.AccountSetup(ctx, account.Provider)
		if err != nil {
			return CheckReport{}, err
		}
		credentials := map[string]string{
			"host": account.Host, "port": strconv.Itoa(account.Port), "username": account.Username, "password": account.Password,
		}
		return checkReport(m.catalog.CheckSMS(ctx, setup, credentials), false), nil
	}
	if provider == sharedses.ID {
		values, err := m.AuthorizeSES(ctx, s, id, false)
		if err != nil {
			return CheckReport{}, err
		}
		setup, err := m.catalog.AccountSetup(ctx, sharedses.ID)
		if err != nil {
			return CheckReport{}, err
		}
		return checkReport(m.catalog.CheckSMS(ctx, setup, values), false), nil
	}
	if provider == telegram.ID {
		token, err := m.AuthorizeTelegram(ctx, s, id, false)
		if err != nil {
			return CheckReport{}, err
		}
		setup, err := m.catalog.AccountSetup(ctx, provider)
		if err != nil {
			return CheckReport{}, err
		}
		return checkReport(m.catalog.CheckSMS(ctx, setup, map[string]string{"token": token}), false), nil
	}
	auth, err := m.AuthorizeSMS(ctx, s, id, false)
	if err != nil {
		return CheckReport{}, err
	}
	report := m.catalog.CheckSMS(ctx, auth.Setup, auth.SendCredentials())
	return checkReport(report, len(auth.CallbackCredentials()) != 0), nil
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
			integrationv1.Capability_CAPABILITY_COMMERCE_SYNC,
			integrationv1.Capability_CAPABILITY_BUSINESS_EVENTS,
			integrationv1.Capability_CAPABILITY_EVENT_SOURCE:
			continue
		case integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:
			result.Features = append(result.Features, FeatureCheck{
				Capability: "telegramBot", Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue()),
			})
		case integrationv1.Capability_CAPABILITY_EMAIL_SEND:
			result.Features = append(result.Features, FeatureCheck{
				Capability: "emailSend", Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue()),
			})
		case integrationv1.Capability_CAPABILITY_SMS_SEND:
			result.Features = append(result.Features, FeatureCheck{
				Capability: "smsSend", Availability: checkState(feature.GetAvailability()), Issue: checkIssue(feature.GetIssue()),
			})
		case integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK:
			status := FeatureCheck{Capability: "deliveryCallbacks", Availability: "unavailable", Issue: "setupRequired", HookState: "setupRequired"}
			if callbackConfigured {
				status.Availability = checkState(feature.GetAvailability())
				status.Issue = checkIssue(feature.GetIssue())
				status.HookState = "configured"
				if feature.GetHookState() == integrationv1.HookState_HOOK_STATE_VERIFIED {
					status.HookState = "verified"
				}
			}
			result.Features = append(result.Features, status)
		}
	}
	balance := report.GetAccountBalance()
	if balance != nil && balance.GetCurrency() == "EUR" && !math.IsNaN(balance.GetAmount()) && !math.IsInf(balance.GetAmount(), 0) {
		result.AccountBalance = &AccountBalance{Amount: balance.GetAmount(), Currency: balance.GetCurrency()}
	}
	return result
}

const accessAvailable = "available"

func checkState(state integrationv1.CheckState) string {
	switch state {
	case integrationv1.CheckState_CHECK_STATE_AVAILABLE:
		return accessAvailable
	case integrationv1.CheckState_CHECK_STATE_UNAVAILABLE:
		return "unavailable"
	default:
		return "unknown"
	}
}

func checkIssue(issue integrationv1.CheckIssue) string {
	switch issue {
	case integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return ""
	case integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return "unsupported"
	case integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS:
		return "invalidCredentials"
	case integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return "permissionDenied"
	case integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED:
		return "setupRequired"
	default:
		return "temporarilyUnavailable"
	}
}

func (m *Module) checkOAuth(ctx context.Context, s *ent.Scoped, id int64) (CheckReport, error) {
	row, auth, err := m.currentOAuth(ctx, s, id, false)
	if errors.Is(err, errOAuthRequired) || errors.Is(err, errReplacementRejected) {
		return CheckReport{Access: "unavailable", Issue: "invalidCredentials"}, nil
	}
	if err != nil {
		return CheckReport{}, err
	}
	config, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		// A missing catalog is a diagnostic result for this read-only check.
		report := CheckReport{Access: "unknown", Issue: "temporarilyUnavailable"}
		return report, ctx.Err()
	}
	manifest := config.Manifest
	report := m.catalog.CheckOAuth(ctx, &integrationv1.CheckConnectionRequest{
		ProviderId: row.ProviderID, SettingsVersion: narrow.Uint32(int64(row.SettingsVersion)), Credentials: shopifyCredentials(row, auth),
	})
	result := CheckReport{Access: checkState(report.GetAccess()), Issue: checkIssue(report.GetIssue())}
	if result.Access != accessAvailable {
		return result, nil
	}
	granted := report.GetGrantedScopes()
	for _, scope := range manifest.GetOauth().GetRequiredScopes() {
		availability := "unavailable"
		if slices.Contains(granted, scope) {
			availability = accessAvailable
		} else {
			result.Issue = "permissionDenied"
		}
		result.Permissions = append(result.Permissions, PermissionCheck{Permission: scope, Availability: availability})
	}
	for _, scope := range granted {
		if !slices.Contains(manifest.GetOauth().GetRequiredScopes(), scope) {
			result.Permissions = append(result.Permissions, PermissionCheck{Permission: scope, Availability: accessAvailable})
		}
	}
	return result, nil
}
