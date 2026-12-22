package connections

import (
	"cmp"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type SaveSenderSettings func(ctx context.Context, scope *ent.Scoped, row *ent.Integration, sealed string) error

// CheckManifest judges a candidate manifest itself, the only thing its activation looks at beside the
// operator's policy and the executor's reach: no stored settings are read, which the background job
// judges and rewrites row by row (ADR 0349).
func CheckManifest(candidate *v1.ProviderManifest) providerexecutor.Status {
	_, setupKind := providercatalog.ManifestSetup(candidate)
	// A Built-in provider has no account and no Connection (ADR 0319), so a sending manifest without
	// an account schema is no upgrade to wait for.
	upgrade := setupKind == providercatalog.SetupUpgradeRequired && !candidate.GetBuiltIn()
	if upgrade || candidate.GetSettingsVersion() == 0 || candidate.GetSettingsVersion() > math.MaxInt32 ||
		!providerexec.ReadsSettings(candidate, candidate.GetSettingsVersion()) {
		return providerexecutor.UpgradeRequired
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

// stops and restores are what the judgment changes of the standing the Connection has.
func (j judgment) stops(state *ent.ConnectionProviderState) bool {
	return j.fault != "" && (state.SettingsFault == nil || *state.SettingsFault != j.fault)
}

func (j judgment) restores(state *ent.ConnectionProviderState) bool {
	return j.fault == "" && state.SettingsStoppedAt != nil
}

// writes reports whether recording the judgment of the row changes anything of it.
func (j judgment) writes(row *ent.Connection) (bool, error) {
	state, err := row.Edges.ProviderStateOrErr()
	if err != nil {
		return false, err
	}
	return j.stops(state) || j.restores(state) || j.account != "" || len(j.senders) != 0, nil
}

// record stores the judgment of the row, made at the moment at, on the transaction of s, and says
// whether it did. A Connection whose authorization changed since it was read, or one that gained a
// sender a rewrite of the account would leave behind, is left alone: the judgment is of settings it
// no longer has. A judgment that changes nothing takes no lock and writes nothing: a write of the
// standing would move the state a send's refusal is conditioned on (RecordRefused).
func (j judgment) record(ctx context.Context, s *ent.Scoped, row *ent.Connection, version uint32, at time.Time, save SaveSenderSettings) (bool, error) {
	writes, err := j.writes(row)
	if err != nil || !writes {
		return false, err
	}
	_, err = s.Connection().Query().
		Where(connection.ID(row.ID), connection.AuthorizationEncryptedEQ(row.AuthorizationEncrypted)).
		ForUpdate().OnlyID(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if j.fault != "" {
		return true, stopSettings(ctx, s, row.ID, j.fault, at)
	}
	if j.account != "" {
		// Read under the lock, which a sender's insert waits for: its foreign key takes the row.
		kept, err := senders(s, row.ID).IDs(ctx)
		if err != nil || slices.ContainsFunc(kept, func(id int64) bool {
			return !slices.ContainsFunc(row.Edges.Integrations, func(judged *ent.Integration) bool { return judged.ID == id })
		}) {
			return false, err
		}
	}
	if err := restoreSettings(ctx, s, row.ID); err != nil {
		return false, err
	}
	for _, sender := range j.senders {
		if err := save(ctx, s, sender.row, sender.sealed); err != nil {
			return false, err
		}
	}
	if j.account == "" {
		return true, nil
	}
	return true, s.Connection().UpdateOneID(row.ID).
		SetSettingsVersion(narrow.Int32(int64(version))).SetAuthorizationEncrypted(j.account).Exec(ctx)
}

type candidateSettings struct {
	executor providerexec.Executor
	cipher   *secrets.Cipher
	manifest *v1.ProviderManifest
	setup    providercatalog.Setup
	kind     providercatalog.SetupStatus
	// trustNewer takes settings of a newer version the manifest reads as they are: the release that
	// wrote them judged them, and only the edit of one translates it down.
	trustNewer bool
	// adopt takes sender values of a version no longer read as they are, where the written schema
	// accepts them whole: what a new authorization does, which has nothing to translate them with.
	adopt bool
}

// connection judges one Connection's account and senders. A stream or a topic the manifest no
// longer offers is no fault of the Connection (NotOffered). The Status is not blank when the executor could not be asked,
// which says nothing of the row.
func (c candidateSettings) connection(ctx context.Context, row *ent.Connection) (judgment, providerexecutor.Status) {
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
	if c.trustNewer && from > c.setup.Version && providerexec.ReadsSettings(c.manifest, from) {
		return c.sendersOpen(row), ""
	}
	account, fault, issue := c.translate(ctx, from, v1.Capability_CAPABILITY_UNSPECIFIED, values)
	if issue != "" || fault != "" {
		return judgment{fault: fault}, issue
	}
	if c.setup.ValidateAccount(c.setup.Account.Known(account)) != nil || !sameSettingsIdentity(c.setup.Account, values, account) {
		return stopped(providers.SettingsInvalid)
	}
	var found judgment
	for _, use := range row.Edges.Integrations {
		sealed, apart, fault, issue := c.use(ctx, from, use)
		// A sender of another version than its account is not sent through, whatever its account
		// does, so one that cannot be translated stops nothing else.
		if apart && fault != "" && issue == "" {
			continue
		}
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

// sendersOpen is the judgment of an account that is not translated: its senders must still open.
func (c candidateSettings) sendersOpen(row *ent.Connection) judgment {
	for _, use := range row.Edges.Integrations {
		if _, err := secrets.OpenJSON[messaging.GenericSenderConfig](c.cipher, use.ConfigEncrypted); err != nil {
			return judgment{fault: providers.SettingsUnreadable}
		}
	}
	return judgment{}
}

// sameSettingsIdentity is whether a translation left alone every identity field that both forms name.
func sameSettingsIdentity(target *providercatalog.Schema, before, after map[string]string) bool {
	for _, field := range target.Identity {
		if value, present := before[field]; present && target.IdentityOf(field, value) != target.IdentityOf(field, after[field]) {
			return false
		}
	}
	return true
}

// use judges the settings of one sender of an account at version from; sealed is their rewrite in
// the version the manifest writes, blank when they stay as they are. apart marks values saved in
// another version than the account's, which are judged and translated from their own.
func (c candidateSettings) use(ctx context.Context, from uint32, row *ent.Integration) (sealed string, apart bool, fault providers.SettingsFault, issue providerexecutor.Status) {
	schema, capability := providercatalog.ManifestSenderSchema(c.manifest, row.Channel)
	if schema == nil || (row.InboundAdapter != nil && !slices.ContainsFunc(c.manifest.GetInboundAdapters(), func(adapter *v1.InboundAdapter) bool {
		return adapter.GetName() == string(*row.InboundAdapter)
	})) {
		return "", false, providers.SettingsInvalid, ""
	}
	stored, err := secrets.OpenJSON[messaging.GenericSenderConfig](c.cipher, row.ConfigEncrypted)
	if err != nil {
		return "", false, providers.SettingsUnreadable, ""
	}
	version := cmp.Or(stored.SettingsVersion, from)
	apart = version != from
	selected, fault, issue := c.translate(ctx, version, capability, stored.Values)
	if c.adopt && fault == providers.SettingsUnsupportedVersion && len(schema.Unknown(stored.Values)) == 0 {
		// The checks below refuse values the schema does not accept.
		selected, fault = stored.Values, ""
	}
	if fault != "" || issue != "" {
		return "", apart, fault, issue
	}
	if schema.Validate(schema.Known(selected)) != nil || schema.Address(selected) != stored.Address ||
		selected[schema.SenderName] != stored.FromName {
		return "", apart, providers.SettingsInvalid, ""
	}
	switch row.Channel {
	case channels.Email, channels.Telegram:
	case channels.SMS:
		options := schema.Properties[schema.AddressField(selected)].Options
		exclusive := options != nil && options.Exclusive
		if exclusive != stored.Claimed || (exclusive && !maps.Equal(stored.Values, selected)) {
			return "", apart, providers.SettingsInvalid, ""
		}
	}
	if version == c.setup.Version {
		return "", apart, "", ""
	}
	stored.Values, stored.SettingsVersion = selected, c.setup.Version
	sealed, err = secrets.SealJSON(c.cipher, stored)
	if err != nil {
		return "", apart, "", providerexecutor.Unavailable
	}
	return sealed, apart, "", ""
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
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || providerexecutor.NotHandedOver(err) {
		return true
	}
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}
