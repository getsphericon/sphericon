package integrations

import (
	"context"
	"maps"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// identifySender fills read-only sender fields from the account's available Capability.
func (m *Module) identifySender(ctx context.Context, s *ent.Scoped, in GenericConfig, use providercatalog.SenderUse, values map[string]string) error {
	if !slices.ContainsFunc(slices.Collect(maps.Values(use.Schema.Properties)), func(f providercatalog.Field) bool { return f.ReadOnly }) {
		return nil
	}
	if use.BuiltIn {
		return identifyRefusal(nil, use)
	}
	account, err := m.senderAccount(ctx, s, in)
	if err != nil {
		return err
	}
	// Only caller-owned settings can inform the Provider's read of the account.
	input := maps.Clone(values)
	for name, field := range use.Schema.Properties {
		if field.ReadOnly {
			delete(input, name)
			delete(values, name)
		}
	}
	report := m.providerCatalog.CheckAccount(ctx, account.Setup, providercatalog.CheckAccountInput{
		Version: account.Version, Credentials: account.SendCredentials(), AccountID: account.AccountID, UseSettings: input,
	})
	if report.GetAccess() != v1.CheckState_CHECK_STATE_AVAILABLE {
		return identifyRefusal(report.GetIssue(), use)
	}
	for _, feature := range report.GetFeatures() {
		if feature.GetCapability() == providercatalog.ContractSenderCapability(in.Channel) {
			if feature.GetAvailability() != v1.CheckState_CHECK_STATE_AVAILABLE {
				return identifyRefusal(feature.GetIssue(), use)
			}
			for name, value := range feature.GetUseSettings() {
				if use.Schema.Properties[name].ReadOnly {
					values[name] = value
				}
			}
			return nil
		}
	}
	return identifyRefusal(report.GetIssue(), use)
}

// senderAccount is the account a sender is written for: the one its own transaction inserts, or the
// Connection it names.
func (m *Module) senderAccount(ctx context.Context, s *ent.Scoped, in GenericConfig) (connections.SMSAccount, error) {
	if in.pending != nil {
		return in.pending.SMSAccount(), nil
	}
	return m.connections.Authorize(ctx, s, *in.ConnectionID, false)
}

// identifyRefusal points rejected authorization at the Connection and other failures at the sender.
func identifyRefusal(issue *v1.Issue, use providercatalog.SenderUse) error {
	provider := map[string]any{providerKey: use.DisplayName}
	switch issue.GetKind() {
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationHookCredentialsRefused, provider)
	case v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:
		return refuse(fieldname.Config, i18n.ErrorsConnectionRequestRefused, nil)
	default:
		return refuse(fieldname.Config, i18n.ErrorsIntegrationIdentifyUnreachable, provider)
	}
}
