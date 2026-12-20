package connections

import (
	"context"
	"log/slog"
	"maps"
	"math"
	"slices"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	sharedses "github.com/getsphericon/integrations/providers/ses"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const migrationTimeout = 30 * time.Second

type SaveSenderSettings func(ctx context.Context, scope *ent.Scoped, row *ent.Integration, sealed string) error

// Compatibility checks the selected executor against every kept Connection and use across Workspaces.
type Compatibility struct {
	client     *ent.Unscoped
	cipher     *secrets.Cipher
	saveSender SaveSenderSettings
}

func NewCompatibility(client *ent.Unscoped, cipher *secrets.Cipher, save SaveSenderSettings) providerexecutor.CompatibilityCheck {
	return (&Compatibility{client: client, cipher: cipher, saveSender: save}).activate
}

// activate enables a manifest only after all of its stored configurations can be used.
// Changes to account settings and dependent sending settings commit together.
func (c *Compatibility) activate(ctx context.Context, executor providerexec.Executor, previous, candidate *v1.ProviderManifest) providerexecutor.Status {
	ctx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()
	status := c.check(ctx, executor, previous, candidate)
	if status != "" {
		slog.WarnContext(ctx, "provider executor compatibility check blocked activation",
			"provider", candidate.GetProviderId(), "settingsVersion", candidate.GetSettingsVersion(), "status", status)
	}
	return status
}

func (c *Compatibility) check(ctx context.Context, executor providerexec.Executor, previous, candidate *v1.ProviderManifest) providerexecutor.Status {
	setup, setupKind := providercatalog.ManifestSetup(candidate)
	if setupKind == providercatalog.SetupUpgradeRequired || candidate.GetSettingsVersion() == 0 || candidate.GetSettingsVersion() > math.MaxInt32 {
		return providerexecutor.UpgradeRequired
	}
	tx, err := c.client.Tx(ctx)
	if err != nil {
		return providerexecutor.Unavailable
	}
	defer func() { _ = tx.Rollback() }()
	client := c.client.InTx(tx)
	rows, err := client.Connection.Query().Where(connection.ProviderID(providercatalog.ManifestID(candidate)), connection.DiscardedAtIsNil()).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldWorkspaceID, connection.FieldSettingsVersion,
			connection.FieldAuthorizationEncrypted, connection.FieldCustomerImportMode, connection.FieldOrderSubscriptionState).
		WithIntegrations(func(q *ent.IntegrationQuery) {
			q.Where(integration.DiscardedAtIsNil()).Select(integration.FieldID, integration.FieldConnectionID,
				integration.FieldProvider, integration.FieldInboundAdapter, integration.FieldRevision, integration.FieldConfigEncrypted)
		}).All(ctx)
	if err != nil {
		return providerexecutor.Unavailable
	}
	check := candidateSettings{executor: executor, manifest: candidate, previous: previous, setup: setup, kind: setupKind}
	for _, row := range rows {
		if status := c.checkConnection(ctx, client.Scoped(row.WorkspaceID), check, row); status != "" {
			return status
		}
	}
	if err := tx.Commit(); err != nil {
		return providerexecutor.Unavailable
	}
	return ""
}

type candidateSettings struct {
	executor providerexec.Executor
	manifest *v1.ProviderManifest
	previous *v1.ProviderManifest
	setup    providercatalog.Setup
	kind     providercatalog.SetupStatus
}

func (c *Compatibility) checkConnection(ctx context.Context, scope *ent.Scoped, check candidateSettings, row *ent.Connection) providerexecutor.Status {
	if check.kind == providercatalog.SetupOAuth {
		if narrow.Uint32(int64(row.SettingsVersion)) != check.setup.Version ||
			(row.CustomerImportMode != customerimportmode.Disabled &&
				!slices.Contains(check.manifest.GetCapabilities(), v1.Capability_CAPABILITY_COMMERCE_SYNC)) ||
			(row.OrderSubscriptionState != ordersubscription.Inactive &&
				!slices.Contains(check.manifest.GetCapabilities(), v1.Capability_CAPABILITY_BUSINESS_EVENTS)) {
			return providerexecutor.SettingsIncompatible
		}
		// Revoked Connections remain inspectable. OAuth execution separately requires an access token.
		return ""
	}
	if !providercatalog.UsesAccountSettings(check.kind) {
		return providerexecutor.SettingsIncompatible
	}
	values, err := secrets.OpenJSON[map[string]string](c.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return providerexecutor.AuthorizationRequired
	}
	from := narrow.Uint32(int64(row.SettingsVersion))
	account, status := check.translate(ctx, from, v1.Capability_CAPABILITY_UNSPECIFIED, values)
	if status != "" {
		return status
	}
	if check.setup.ValidateAccount(account) != nil || (usesRoute(row, providers.SES) && !sharedses.ValidEndpoint(account["endpoint"])) {
		return providerexecutor.AuthorizationRequired
	}
	if !sameSettingsIdentity(check.previous, check.setup.Account, from, values, account) {
		return providerexecutor.SettingsIncompatible
	}
	for _, use := range row.Edges.Integrations {
		if status := c.checkUse(ctx, scope, check, from, use); status != "" {
			return status
		}
	}
	if from == check.setup.Version {
		return ""
	}
	sealed, err := secrets.SealJSON(c.cipher, account)
	if err != nil {
		return providerexecutor.Unavailable
	}
	if err := scope.Connection().UpdateOneID(row.ID).
		Where(connection.SettingsVersionEQ(row.SettingsVersion), connection.AuthorizationEncryptedEQ(row.AuthorizationEncrypted)).
		SetSettingsVersion(narrow.Int32(int64(check.setup.Version))).SetAuthorizationEncrypted(sealed).Exec(ctx); err != nil {
		return providerexecutor.Unavailable
	}
	return ""
}

// checkUse is whether one Integration that sends through the Connection still fits the candidate
// settings.
func (c *Compatibility) checkUse(ctx context.Context, scope *ent.Scoped, check candidateSettings, from uint32, use *ent.Integration) providerexecutor.Status {
	switch use.Provider {
	case providers.SMS:
		return c.checkSMSUse(ctx, scope, check, from, use)
	case providers.SES, providers.SMTP:
		// Email routes store their settings in fixed app-owned formats.
		if !check.sends(v1.Capability_CAPABILITY_EMAIL_SEND) || from != check.setup.Version ||
			(use.Provider == providers.SMTP && use.InboundAdapter != nil && !check.setup.DeliveryCallbacks) {
			return providerexecutor.SettingsIncompatible
		}
	case providers.Telegram:
		if !check.sends(v1.Capability_CAPABILITY_TELEGRAM_BOT) || from != check.setup.Version {
			return providerexecutor.SettingsIncompatible
		}
	case providers.Generic:
		// A generic sender keeps no setting of the account's, only its own values.
	}
	return ""
}

// sends is whether the candidate offers the Capability a typed route needs: the route's Channel
// is what it must fit, not the Provider that offers it.
func (c candidateSettings) sends(capability v1.Capability) bool {
	return slices.Contains(c.manifest.GetCapabilities(), capability)
}

// usesRoute is whether one of the Connection's senders sends through the typed route.
func usesRoute(row *ent.Connection, provider providers.Provider) bool {
	return slices.ContainsFunc(row.Edges.Integrations, func(use *ent.Integration) bool { return use.Provider == provider })
}

func sameSettingsIdentity(previous *v1.ProviderManifest, target *providercatalog.Schema, from uint32, before, after map[string]string) bool {
	oldIdentity := target.Identity
	if previous.GetSettingsVersion() == from {
		source, _ := providercatalog.ManifestSetup(previous)
		if source.Account == nil {
			return false
		}
		oldIdentity = source.Account.Identity
	}
	if len(oldIdentity) != len(target.Identity) {
		return false
	}
	for i, field := range oldIdentity {
		if value, present := before[field]; present && value != after[target.Identity[i]] {
			return false
		}
	}
	return true
}

func (c *Compatibility) checkSMSUse(ctx context.Context, scope *ent.Scoped, check candidateSettings, from uint32, row *ent.Integration) providerexecutor.Status {
	if check.setup.SMS == nil {
		return providerexecutor.SettingsIncompatible
	}
	config, err := secrets.OpenJSON[smsroute.Config](c.cipher, row.ConfigEncrypted)
	if err != nil {
		return providerexecutor.SettingsIncompatible
	}
	settings := config.Settings
	selected, issue := check.translate(ctx, from, v1.Capability_CAPABILITY_SMS_SEND, settings)
	if issue != "" {
		return issue
	}
	options := check.setup.SMS.Properties[providers.SMSSenderSetting].Options
	exclusive := options != nil && options.Exclusive
	if check.setup.SMS.Validate(selected) != nil ||
		exclusive != (config.ClaimProvider != "") || (exclusive && !maps.Equal(settings, selected)) {
		return providerexecutor.SettingsIncompatible
	}
	if from == check.setup.Version {
		return ""
	}
	config.Settings = maps.Clone(selected)
	sealed, err := secrets.SealJSON(c.cipher, config)
	if err != nil {
		return providerexecutor.Unavailable
	}
	if err := c.saveSender(ctx, scope, row, sealed); err != nil {
		return providerexecutor.Unavailable
	}
	return ""
}

func (c candidateSettings) translate(ctx context.Context, from uint32, capability v1.Capability, settings map[string]string) (translated map[string]string, status providerexecutor.Status) {
	if from == c.setup.Version {
		return settings, ""
	}
	migrator, ok := c.executor.(providerexec.SettingsMigrator)
	if !ok || !slices.Contains(c.manifest.GetSettingsMigrationFrom(), from) {
		return nil, providerexecutor.SettingsIncompatible
	}
	result, err := migrator.MigrateSettings(ctx, &v1.MigrateSettingsRequest{
		ProviderId: c.manifest.GetProviderId(), FromVersion: from, ToVersion: c.setup.Version, Capability: capability, Settings: settings,
	})
	switch {
	case err != nil || result == nil || result.GetIssue() == v1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE:
		return nil, providerexecutor.Unavailable
	case result.GetIssue() == v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED ||
		result.GetIssue() == v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS ||
		result.GetIssue() == v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return nil, providerexecutor.AuthorizationRequired
	case result.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return nil, providerexecutor.SettingsIncompatible
	default:
		return result.GetSettings(), ""
	}
}
