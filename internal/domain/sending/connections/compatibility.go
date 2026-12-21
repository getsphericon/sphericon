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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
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
	// A Built-in provider has no account and no Connection (ADR 0319), so a sending manifest without
	// an account schema is no upgrade to wait for.
	upgrade := setupKind == providercatalog.SetupUpgradeRequired && !candidate.GetBuiltIn()
	if upgrade || candidate.GetSettingsVersion() == 0 || candidate.GetSettingsVersion() > math.MaxInt32 {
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
			connection.FieldAuthorizationEncrypted, connection.FieldImportStreams,
			connection.FieldTopicSubscriptionsEncrypted).
		WithIntegrations(func(q *ent.IntegrationQuery) {
			q.Where(integration.DiscardedAtIsNil()).Select(integration.FieldID, integration.FieldConnectionID,
				integration.FieldChannel, integration.FieldInboundAdapter, integration.FieldRevision, integration.FieldConfigEncrypted)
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
	for id := range row.ImportStreams {
		settings := row.ImportStreams[id].Settings
		if settings.Mode == customerimportmode.Disabled {
			continue
		}
		if !slices.ContainsFunc(check.manifest.GetDataSource().GetImportStreams(), func(declaration *v1.ImportStream) bool {
			return declaration.GetId() == id && slices.Contains(declaration.GetSyncModes(), settings.SyncMode)
		}) {
			return providerexecutor.SettingsIncompatible
		}
	}
	if !topicSubscriptionsCompatible(c.cipher, row, check.manifest) {
		return providerexecutor.SettingsIncompatible
	}
	if check.setup.AccountFree && row.AuthorizationEncrypted != "" {
		return providerexecutor.SettingsIncompatible
	}
	if check.kind == providercatalog.SetupOAuth || check.setup.AccountFree {
		if narrow.Uint32(int64(row.SettingsVersion)) != check.setup.Version || len(row.Edges.Integrations) != 0 {
			return providerexecutor.SettingsIncompatible
		}
		// Neither setup uses account settings. OAuth execution separately requires an access token.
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
	if check.setup.ValidateAccount(account) != nil {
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

func sameSettingsIdentity(previous *v1.ProviderManifest, target *providercatalog.Schema, from uint32, before, after map[string]string) bool {
	source := target
	if previous.GetSettingsVersion() == from {
		setup, _ := providercatalog.ManifestSetup(previous)
		if setup.Account == nil {
			return false
		}
		source = setup.Account
	}
	if len(source.Identity) != len(target.Identity) {
		return false
	}
	for i, field := range source.Identity {
		if value, present := before[field]; present && source.IdentityOf(field, value) != target.IdentityOf(target.Identity[i], after[target.Identity[i]]) {
			return false
		}
	}
	return true
}

func (c *Compatibility) checkUse(ctx context.Context, scope *ent.Scoped, check candidateSettings, from uint32, row *ent.Integration) providerexecutor.Status {
	schema, capability := providercatalog.ManifestSenderSchema(check.manifest, row.Channel)
	if schema == nil || (row.InboundAdapter != nil && !slices.ContainsFunc(check.manifest.GetInboundAdapters(), func(adapter *v1.InboundAdapter) bool {
		return adapter.GetName() == string(*row.InboundAdapter)
	})) {
		return providerexecutor.SettingsIncompatible
	}
	stored, err := secrets.OpenJSON[messaging.GenericSenderConfig](c.cipher, row.ConfigEncrypted)
	if err != nil {
		return providerexecutor.SettingsIncompatible
	}
	selected, issue := check.translate(ctx, from, capability, stored.Values)
	if issue != "" {
		return issue
	}
	if schema.Validate(selected) != nil || schema.Address(selected) != stored.Address ||
		selected[schema.SenderName] != stored.FromName {
		return providerexecutor.SettingsIncompatible
	}
	switch row.Channel {
	case channels.Email, channels.Telegram:
	case channels.SMS:
		options := schema.Properties[schema.AddressField(selected)].Options
		exclusive := options != nil && options.Exclusive
		if exclusive != stored.Claimed || (exclusive && !maps.Equal(stored.Values, selected)) {
			return providerexecutor.SettingsIncompatible
		}
	}
	if from == check.setup.Version {
		return ""
	}
	stored.Values = selected
	sealed, err := secrets.SealJSON(c.cipher, stored)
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

func topicSubscriptionsCompatible(cipher *secrets.Cipher, row *ent.Connection, candidate *v1.ProviderManifest) bool {
	saved, err := openTopicSubscriptions(cipher, row)
	if err != nil {
		return false
	}
	for id, state := range saved {
		definitions := candidate.GetDataSource().GetSubscriptionTopics()
		i := slices.IndexFunc(definitions, func(topic *v1.SubscriptionTopic) bool { return topic.GetId() == id })
		if i < 0 {
			return false
		}
		if state.DesiredActive && providercatalog.ValidateTopicParameters(definitions[i].GetParametersSchemaJson(), state.Parameters) != nil {
			return false
		}
	}
	return true
}
