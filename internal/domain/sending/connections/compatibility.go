package connections

import (
	"context"
	"errors"
	"maps"
	"math"
	"slices"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const migrationTimeout = 30 * time.Second

type SaveSenderSettings func(ctx context.Context, scope *ent.Scoped, row *ent.Integration, sealed string) error

// Compatibility judges the stored settings of every kept Connection, across Workspaces, against the
// selected executor. What it finds wrong stops that Connection and no other (ADR 0349).
type Compatibility struct {
	client     *ent.Unscoped
	cipher     *secrets.Cipher
	saveSender SaveSenderSettings
	now        func() time.Time
}

func NewCompatibility(client *ent.Unscoped, cipher *secrets.Cipher, now func() time.Time, save SaveSenderSettings) providerexecutor.CompatibilityCheck {
	return (&Compatibility{client: client, cipher: cipher, saveSender: save, now: now}).activate
}

// activate enables a manifest after judging the stored configurations that go with it.
// Changes to account settings and dependent sending settings commit together.
func (c *Compatibility) activate(ctx context.Context, executor providerexec.Executor, previous, candidate *v1.ProviderManifest) providerexecutor.Status {
	ctx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()
	return c.check(ctx, executor, previous, candidate)
}

func (c *Compatibility) check(ctx context.Context, executor providerexec.Executor, previous, candidate *v1.ProviderManifest) providerexecutor.Status {
	setup, setupKind := providercatalog.ManifestSetup(candidate)
	// A Built-in provider has no account and no Connection (ADR 0319), so a sending manifest without
	// an account schema is no upgrade to wait for.
	upgrade := setupKind == providercatalog.SetupUpgradeRequired && !candidate.GetBuiltIn()
	if upgrade || candidate.GetSettingsVersion() == 0 || candidate.GetSettingsVersion() > math.MaxInt32 ||
		!providerexec.ReadsSettings(candidate, candidate.GetSettingsVersion()) {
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
			connection.FieldAuthorizationEncrypted).
		WithImportStreams().WithTopicSubscriptions().
		WithIntegrations(func(q *ent.IntegrationQuery) {
			q.Where(integration.DiscardedAtIsNil()).Select(senderFields...)
		}).WithProviderState().All(ctx)
	if err != nil {
		return providerexecutor.Unavailable
	}
	check := candidateSettings{executor: executor, cipher: c.cipher, manifest: candidate, previous: previous, setup: setup, kind: setupKind}
	for _, row := range rows {
		found, issue := check.connection(ctx, row)
		if issue != "" {
			return issue
		}
		if err := c.record(ctx, client.Scoped(row.WorkspaceID), row, setup.Version, found); err != nil {
			return providerexecutor.Unavailable
		}
	}
	if err := tx.Commit(); err != nil {
		return providerexecutor.Unavailable
	}
	return ""
}

var senderFields = []string{
	integration.FieldID, integration.FieldConnectionID, integration.FieldChannel,
	integration.FieldInboundAdapter, integration.FieldRevision, integration.FieldConfigEncrypted,
}

// judgment is what a manifest makes of one Connection: the fault that stops it, else the rewrites
// that bring its account (blank when it stays) and senders to the version the manifest writes.
type judgment struct {
	fault   providers.SettingsFault
	account string
	senders []senderRewrite
}

type senderRewrite struct {
	row    *ent.Integration
	sealed string
}

func stopped(fault providers.SettingsFault) (judgment, providerexecutor.Status) {
	return judgment{fault: fault}, ""
}

// record stores the judgment of the row on the transaction of s. A Connection whose authorization
// changed since it was read is left alone: the judgment is of settings it no longer has. A judgment
// that changes nothing takes no lock on the row.
func (c *Compatibility) record(ctx context.Context, s *ent.Scoped, row *ent.Connection, version uint32, found judgment) error {
	state, err := row.Edges.ProviderStateOrErr()
	if err != nil {
		return err
	}
	if found.fault == "" && found.account == "" && len(found.senders) == 0 && state.SettingsStoppedAt == nil {
		return nil
	}
	_, err = s.Connection().Query().
		Where(connection.ID(row.ID), connection.AuthorizationEncryptedEQ(row.AuthorizationEncrypted)).
		ForUpdate().OnlyID(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if found.fault != "" {
		return stopSettings(ctx, s, row.ID, found.fault, c.now())
	}
	if err := restoreSettings(ctx, s, row.ID); err != nil {
		return err
	}
	for _, sender := range found.senders {
		if err := c.saveSender(ctx, s, sender.row, sender.sealed); err != nil {
			return err
		}
	}
	if found.account == "" {
		return nil
	}
	return s.Connection().UpdateOneID(row.ID).
		SetSettingsVersion(narrow.Int32(int64(version))).SetAuthorizationEncrypted(found.account).Exec(ctx)
}

type candidateSettings struct {
	executor providerexec.Executor
	cipher   *secrets.Cipher
	manifest *v1.ProviderManifest
	previous *v1.ProviderManifest
	setup    providercatalog.Setup
	kind     providercatalog.SetupStatus
}

// connection judges one Connection. The Status is not blank when the executor could not be asked,
// which says nothing of the row.
func (c candidateSettings) connection(ctx context.Context, row *ent.Connection) (judgment, providerexecutor.Status) {
	for _, saved := range row.Edges.ImportStreams {
		id, settings := saved.StreamID, streamState(saved).Settings
		if settings.Mode == customerimportmode.Disabled {
			continue
		}
		if !slices.ContainsFunc(c.manifest.GetDataSource().GetImportStreams(), func(declaration *v1.ImportStream) bool {
			return declaration.GetId() == id && slices.Contains(declaration.GetSyncModes(), settings.SyncMode)
		}) {
			return stopped(providers.SettingsNotOffered)
		}
	}
	if fault := c.topicsFault(row); fault != "" {
		return stopped(fault)
	}
	if c.setup.AccountFree && row.AuthorizationEncrypted != "" {
		return stopped(providers.SettingsInvalid)
	}
	from := narrow.Uint32(int64(row.SettingsVersion))
	if c.kind == providercatalog.SetupOAuth || c.setup.AccountFree {
		// Neither setup uses account settings. OAuth execution separately requires an access token.
		if !providerexec.ReadsSettings(c.manifest, from) {
			return stopped(providers.SettingsUnsupportedVersion)
		}
		if len(row.Edges.Integrations) != 0 {
			return stopped(providers.SettingsInvalid)
		}
		if row.AuthorizationEncrypted != "" {
			if _, err := c.cipher.Decrypt(row.AuthorizationEncrypted); err != nil {
				return stopped(providers.SettingsUnreadable)
			}
		}
		return judgment{}, ""
	}
	if !providercatalog.UsesAccountSettings(c.kind) {
		return stopped(providers.SettingsInvalid)
	}
	values, err := secrets.OpenJSON[map[string]string](c.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return stopped(providers.SettingsUnreadable)
	}
	account, fault, issue := c.translate(ctx, from, v1.Capability_CAPABILITY_UNSPECIFIED, values)
	if issue != "" || fault != "" {
		return judgment{fault: fault}, issue
	}
	if c.setup.ValidateAccount(account) != nil || !sameSettingsIdentity(c.previous, c.setup.Account, from, values, account) {
		return stopped(providers.SettingsInvalid)
	}
	var found judgment
	for _, use := range row.Edges.Integrations {
		sealed, fault, issue := c.use(ctx, from, use)
		if issue != "" || fault != "" {
			return judgment{fault: fault}, issue
		}
		if sealed != "" {
			found.senders = append(found.senders, senderRewrite{row: use, sealed: sealed})
		}
	}
	if from != c.setup.Version {
		if found.account, err = secrets.SealJSON(c.cipher, account); err != nil {
			return judgment{}, providerexecutor.Unavailable
		}
	}
	return found, ""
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

// use judges the settings of one sender of an account at version from; sealed is their rewrite in
// the version the manifest writes, blank when they stay as they are.
func (c candidateSettings) use(ctx context.Context, from uint32, row *ent.Integration) (sealed string, fault providers.SettingsFault, issue providerexecutor.Status) {
	schema, capability := providercatalog.ManifestSenderSchema(c.manifest, row.Channel)
	if schema == nil || (row.InboundAdapter != nil && !slices.ContainsFunc(c.manifest.GetInboundAdapters(), func(adapter *v1.InboundAdapter) bool {
		return adapter.GetName() == string(*row.InboundAdapter)
	})) {
		return "", providers.SettingsInvalid, ""
	}
	stored, err := secrets.OpenJSON[messaging.GenericSenderConfig](c.cipher, row.ConfigEncrypted)
	if err != nil {
		return "", providers.SettingsUnreadable, ""
	}
	selected, fault, issue := c.translate(ctx, from, capability, stored.Values)
	if fault != "" || issue != "" {
		return "", fault, issue
	}
	if schema.Validate(selected) != nil || schema.Address(selected) != stored.Address ||
		selected[schema.SenderName] != stored.FromName {
		return "", providers.SettingsInvalid, ""
	}
	switch row.Channel {
	case channels.Email, channels.Telegram:
	case channels.SMS:
		options := schema.Properties[schema.AddressField(selected)].Options
		exclusive := options != nil && options.Exclusive
		if exclusive != stored.Claimed || (exclusive && !maps.Equal(stored.Values, selected)) {
			return "", providers.SettingsInvalid, ""
		}
	}
	if from == c.setup.Version {
		return "", "", ""
	}
	stored.Values = selected
	sealed, err = secrets.SealJSON(c.cipher, stored)
	if err != nil {
		return "", "", providerexecutor.Unavailable
	}
	return sealed, "", ""
}

func (c candidateSettings) translate(ctx context.Context, from uint32, capability v1.Capability, settings map[string]string) (map[string]string, providers.SettingsFault, providerexecutor.Status) {
	if from == c.setup.Version {
		return settings, "", ""
	}
	migrator, ok := c.executor.(providerexec.SettingsMigrator)
	if !ok || !providerexec.ReadsSettings(c.manifest, from) {
		return nil, providers.SettingsUnsupportedVersion, ""
	}
	result, err := migrator.MigrateSettings(ctx, &v1.MigrateSettingsRequest{
		ProviderId: c.manifest.GetProviderId(), FromVersion: from, ToVersion: c.setup.Version, Capability: capability, Settings: settings,
	})
	switch {
	case unreached(ctx, err) || result.GetIssue() == v1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE:
		return nil, "", providerexecutor.Unavailable
	case err != nil || result == nil || result.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return nil, providers.SettingsInvalid, ""
	default:
		return result.GetSettings(), "", ""
	}
}

// unreached is whether a call failed for the executor's reach rather than for what it was asked.
func unreached(ctx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}

// topicsFault judges the topic subscriptions saved with the Connection.
func (c candidateSettings) topicsFault(row *ent.Connection) providers.SettingsFault {
	definitions := c.manifest.GetDataSource().GetSubscriptionTopics()
	for _, saved := range row.Edges.TopicSubscriptions {
		if _, err := openTopicCallback(c.cipher, saved); err != nil {
			return providers.SettingsUnreadable
		}
		i := slices.IndexFunc(definitions, func(topic *v1.SubscriptionTopic) bool { return topic.GetId() == saved.TopicID })
		if i < 0 {
			return providers.SettingsNotOffered
		}
		if saved.DesiredActive && providercatalog.ValidateTopicParameters(definitions[i].GetParametersSchemaJson(), saved.Parameters) != nil {
			return providers.SettingsInvalid
		}
	}
	return ""
}
