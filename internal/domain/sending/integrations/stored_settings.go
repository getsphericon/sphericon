package integrations

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// An account and its senders are judged and rewritten as one (ADR 0349): a sender's fault stops the
// Connection, and both reach the version the manifest writes in one transaction. The connections module
// judges and records the account, this one its senders.

// judgedFields are what a judgment reads of a sender.
var judgedFields = []string{
	integration.FieldID, integration.FieldConnectionID, integration.FieldChannel,
	integration.FieldInboundAdapter, integration.FieldRevision, integration.FieldConfigEncrypted,
}

// senderRewrite is the settings of a sender in the version the manifest writes.
type senderRewrite struct {
	row    *ent.Integration
	sealed string
}

// save stores the rewrite over the settings it was made from: a sender edited or deleted since is
// not found.
func (r senderRewrite) save(ctx context.Context, s *ent.Scoped) error {
	return s.Integration().UpdateOneID(r.row.ID).
		Where(integration.RevisionEQ(r.row.Revision), integration.ConfigEncryptedEQ(r.row.ConfigEncrypted)).
		SetConfigEncrypted(r.sealed).Exec(ctx)
}

func saveRewrites(ctx context.Context, s *ent.Scoped, rewrites []senderRewrite) error {
	for _, rewrite := range rewrites {
		if err := rewrite.save(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// ReviewSettings judges the stored settings of every kept Connection, across Workspaces, one at a
// time (ADR 0349): an account of an older version than the manifest writes is rewritten with its
// senders, and one whose settings cannot be used is stopped. Each row has a transaction of its own,
// which changes nothing where the row was edited meanwhile, so a review cut short leaves the rest to
// the next one. It returns ctx's error when cut short; a row that fails is logged and left for the
// next.
func (m *Module) ReviewSettings(ctx context.Context, u *ent.Unscoped) error {
	targets, err := m.connections.SettingsTargets(ctx)
	if err != nil || len(targets) == 0 {
		return err
	}
	for after := int64(0); ; {
		rows, err := m.connections.SettingsPage(ctx, u, targets, after)
		if err != nil || len(rows) == 0 {
			return err
		}
		ids := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
		kept, err := u.Integration.Query().Where(integration.ConnectionIDIn(ids...), integration.DiscardedAtIsNil()).
			Select(judgedFields...).All(ctx)
		if err != nil {
			return err
		}
		senders := lo.GroupBy(kept, func(row *ent.Integration) int64 { return *row.ConnectionID })
		for _, row := range rows {
			after = row.ID
			err := m.reviewAccount(ctx, u.Scoped(row.WorkspaceID), storedSettings{target: targets[row.ProviderID], account: row, senders: senders[row.ID]})
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				slog.ErrorContext(ctx, "cannot review the stored settings of a connection", "connection", row.ID, "err", err)
			}
		}
	}
}

func (m *Module) reviewAccount(ctx context.Context, s *ent.Scoped, stored storedSettings) error {
	found, err := m.judgeSettings(ctx, stored)
	// An executor that did not answer says nothing about the row.
	if errors.Is(err, connections.ErrVerificationUnavailable) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = m.recordSettings(ctx, s, stored, found)
	// A sender saved or removed meanwhile rolls the whole row back.
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

// rewriteAccount brings the account a sender is about to be saved through, and its senders, to the
// version the manifest writes, so that the sender has an account beside it that reads the same. The
// Provider is asked only to translate. It names the senders it rewrote, whose revision the rewrite
// moved; nil is a sender with no account.
func (m *Module) rewriteAccount(ctx context.Context, s *ent.Scoped, connectionID *int64) ([]int64, error) {
	if connectionID == nil {
		return nil, nil
	}
	account, err := m.connections.OutdatedAccount(ctx, s, *connectionID)
	if err != nil || account == nil {
		return nil, err
	}
	senders, err := sendersOf(ctx, s, *connectionID)
	if err != nil {
		return nil, err
	}
	stored := storedSettings{target: account.Target, account: account.Row, senders: senders}
	found, err := m.judgeSettings(ctx, stored)
	if err != nil {
		return nil, err
	}
	if err := found.account.Refusal(); err != nil {
		return nil, err
	}
	recorded, err := m.recordSettings(ctx, s, stored, found)
	if err != nil || !recorded {
		return nil, err
	}
	return lo.Map(found.senders, func(rewrite senderRewrite, _ int) int64 { return rewrite.row.ID }), nil
}

// sendersOf reads the kept senders of the account id for a judgment.
func sendersOf(ctx context.Context, s *ent.Scoped, id int64) ([]*ent.Integration, error) {
	return s.Integration().Query().Where(integration.ConnectionIDEQ(id)).
		Order(ent.Asc(integration.FieldID)).Select(judgedFields...).All(ctx)
}

// storedSettings is a Connection and its senders, read to be judged against the target.
type storedSettings struct {
	target  connections.SettingsTarget
	account *ent.Connection
	senders []*ent.Integration
}

// settingsJudgment is what a manifest makes of one Connection: the judgment of its account, which a
// sender's fault stops, and the rewrites of its senders.
type settingsJudgment struct {
	account connections.AccountJudgment
	senders []senderRewrite
}

func stoppedBy(fault providers.SettingsFault) settingsJudgment {
	return settingsJudgment{account: connections.StoppedBy(fault)}
}

// judgeSettings judges an account and then its senders. connections.ErrVerificationUnavailable is an
// executor that could not be asked, which says nothing of the row.
func (m *Module) judgeSettings(ctx context.Context, stored storedSettings) (settingsJudgment, error) {
	account, err := m.connections.JudgeAccount(ctx, connections.JudgeAccountInput{
		Target: stored.target, Row: stored.account, HasSenders: len(stored.senders) != 0,
	})
	found := settingsJudgment{account: account}
	if err != nil || account.Refusal() != nil {
		return found, err
	}
	if account.AsSaved() {
		// The senders of an account that is not translated must still open.
		for _, sender := range stored.senders {
			if _, err := storedGeneric(m.cipher, sender); err != nil {
				return stoppedBy(providers.SettingsUnreadable), nil //nolint:nilerr // the fault is the answer
			}
		}
		return found, nil
	}
	judge := senderJudge{target: stored.target, from: narrow.Uint32(int64(stored.account.SettingsVersion))}
	for _, sender := range stored.senders {
		use, err := m.judgeSender(ctx, judge, sender)
		switch {
		case err != nil:
			return settingsJudgment{}, err
		case use.fault != "" && use.apart:
			// A sender of another version than its account is not sent through, whatever its account
			// does, so one that cannot be translated stops nothing else.
		case use.fault != "":
			return stoppedBy(use.fault), nil
		case use.sealed != "":
			found.senders = append(found.senders, senderRewrite{row: sender, sealed: use.sealed})
		}
	}
	return found, nil
}

// recordSettings stores the judgment in a transaction of its own, and says whether it did. A
// Connection whose authorization changed since it was read, or one that gained a sender a rewrite of
// the account would leave behind, is left alone: the judgment is of settings it no longer has. Most
// rows of most reviews are as they were: they cost no transaction.
func (m *Module) recordSettings(ctx context.Context, s *ent.Scoped, stored storedSettings, found settingsJudgment) (recorded bool, err error) {
	changes, err := found.account.Changes(stored.account)
	if err != nil || !changes && len(found.senders) == 0 {
		return false, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		locked, err := m.connections.LockJudged(ctx, ts, stored.account)
		if err != nil || !locked {
			return err
		}
		if found.account.Rewrites() {
			// Read under the lock, which a sender's insert waits for.
			gained, err := ts.Integration().Query().Where(
				integration.ConnectionIDEQ(stored.account.ID),
				integration.IDNotIn(lo.Map(stored.senders, func(sender *ent.Integration, _ int) int64 { return sender.ID })...),
			).Exist(ctx)
			if err != nil || gained {
				return err
			}
		}
		if err := saveRewrites(ctx, ts, found.senders); err != nil {
			return err
		}
		recorded = true
		return m.connections.RecordJudgment(ctx, ts, stored.account.ID, found.account)
	})
	return recorded && err == nil, err
}

// translateSenders brings the senders of the account id to the version its new authorization is made
// in. One the adapter cannot translate stays as it is, labelled with its own version: nothing is sent
// through it until its Member saves it again.
func (m *Module) translateSenders(ctx context.Context, s *ent.Scoped, id int64, outdated *connections.OutdatedSenders) ([]senderRewrite, error) {
	if outdated == nil {
		return nil, nil
	}
	rows, err := sendersOf(ctx, s, id)
	if err != nil {
		return nil, err
	}
	var rewrites []senderRewrite
	for _, row := range rows {
		use, err := m.judgeSender(ctx, senderJudge{target: outdated.Target, from: outdated.From, adopt: true}, row)
		if err != nil {
			return nil, err
		}
		if use.sealed != "" {
			rewrites = append(rewrites, senderRewrite{row: row, sealed: use.sealed})
		}
	}
	return rewrites, nil
}

// senderJudge judges the senders of an account at version from.
type senderJudge struct {
	target connections.SettingsTarget
	from   uint32
	// adopt takes sender values of a version no longer read as they are, where the written schema
	// accepts them whole: what a new authorization does, which has nothing to translate them with.
	adopt bool
}

type senderJudgment struct {
	// sealed is the rewrite in the version the manifest writes, blank when the settings stay.
	sealed string
	// apart marks values saved in another version than the account's, which are judged and translated
	// from their own.
	apart bool
	fault providers.SettingsFault
}

func (m *Module) judgeSender(ctx context.Context, judge senderJudge, row *ent.Integration) (senderJudgment, error) {
	manifest := judge.target.Manifest
	schema, capability := providercatalog.ManifestSenderSchema(manifest, row.Channel)
	if schema == nil || (row.InboundAdapter != nil && !slices.ContainsFunc(manifest.GetInboundAdapters(), func(adapter *v1.InboundAdapter) bool {
		return adapter.GetName() == string(*row.InboundAdapter)
	})) {
		return senderJudgment{fault: providers.SettingsInvalid}, nil
	}
	stored, err := storedGeneric(m.cipher, row)
	if err != nil {
		return senderJudgment{fault: providers.SettingsUnreadable}, nil //nolint:nilerr // the fault is the answer
	}
	version := cmp.Or(stored.SettingsVersion, judge.from)
	selected, err := m.connections.TranslateSettings(ctx, connections.TranslateSettingsInput{
		Target: judge.target, From: version, Capability: capability, Values: stored.Values,
	})
	if err != nil {
		return senderJudgment{}, err
	}
	if judge.adopt && selected.Fault == providers.SettingsUnsupportedVersion && len(schema.Unknown(stored.Values)) == 0 {
		// The check below refuses values the schema does not accept.
		selected = connections.TranslatedSettings{Values: stored.Values}
	}
	found := senderJudgment{apart: version != judge.from, fault: selected.Fault}
	if found.fault == "" && !keepsSender(schema, row.Channel, stored, selected.Values) {
		found.fault = providers.SettingsInvalid
	}
	if found.fault != "" || version == judge.target.Version() {
		return found, nil
	}
	stored.Values, stored.SettingsVersion = selected.Values, judge.target.Version()
	found.sealed, err = secrets.SealJSON(m.cipher, stored)
	return found, err
}

// keepsSender reports whether the translated values are valid and still name the sender that was
// saved: its address, its From name and, on SMS, the number it claimed.
func keepsSender(schema *providercatalog.Schema, channel channels.Channel, stored messaging.GenericSenderConfig, selected map[string]string) bool {
	if schema.Validate(schema.Known(selected)) != nil || schema.Address(selected) != stored.Address ||
		selected[schema.SenderName] != stored.FromName {
		return false
	}
	switch channel {
	case channels.Email, channels.Telegram, channels.WhatsApp:
	case channels.SMS:
		options := schema.Properties[schema.AddressField(selected)].Options
		exclusive := options != nil && options.Exclusive
		return exclusive == stored.Claimed && (!exclusive || maps.Equal(stored.Values, selected))
	}
	return true
}
