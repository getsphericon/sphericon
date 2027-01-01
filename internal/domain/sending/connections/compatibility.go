package connections

import (
	"context"
	"errors"
	"math"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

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

// AccountJudgment is what a manifest makes of the account of one Connection: the fault that stops it,
// else the rewrite that brings it to the version the manifest writes. Its senders are judged by their
// owner (integrations.Module), whose fault stops the Connection too (StoppedBy).
type AccountJudgment struct {
	fault providers.SettingsFault
	// sealed is the rewritten account in version, blank when it stays as it is.
	sealed  string
	version uint32
	asSaved bool
}

// StoppedBy is the judgment of an account that the fault stops, its own or a sender's.
func StoppedBy(fault providers.SettingsFault) AccountJudgment { return AccountJudgment{fault: fault} }

// Refusal is the refusal of a write that needs the settings when they cannot be used, nil when they can.
func (j AccountJudgment) Refusal() error {
	if j.fault != "" {
		return errSettingsUnusable
	}
	return nil
}

// AsSaved reports whether the account is of a newer version and used as it is, so that its senders are
// not translated either.
func (j AccountJudgment) AsSaved() bool { return j.asSaved }

// Rewrites reports whether recording the judgment moves the account to another version, which a sender
// left behind would no longer match.
func (j AccountJudgment) Rewrites() bool { return j.sealed != "" }

// stops and restores are what the judgment changes of the standing the Connection has.
func (j AccountJudgment) stops(state *ent.ConnectionProviderState) bool {
	return j.fault != "" && (state.SettingsFault == nil || *state.SettingsFault != j.fault)
}

func (j AccountJudgment) restores(state *ent.ConnectionProviderState) bool {
	return j.fault == "" && state.SettingsStoppedAt != nil
}

// Changes reports whether recording the judgment of the row changes anything of it.
func (j AccountJudgment) Changes(row *ent.Connection) (bool, error) {
	state, err := row.Edges.ProviderStateOrErr()
	if err != nil {
		return false, err
	}
	return j.stops(state) || j.restores(state) || j.Rewrites(), nil
}

// LockJudged locks the judged row on the transaction s, and says whether it still has the
// authorization it was judged with. A sender's insert waits for the lock: its foreign key takes the
// row. A judgment that changes nothing is not to be recorded: a write of the standing would move the
// state a send's refusal is conditioned on (RecordRefused).
func (*Module) LockJudged(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (bool, error) {
	_, err := s.Connection().Query().
		Where(connection.ID(row.ID), connection.AuthorizationEncryptedEQ(row.AuthorizationEncrypted)).
		ForUpdate().OnlyID(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// RecordJudgment stores the judgment of the Connection id, which LockJudged holds on the
// bus transaction s: settings that stop it, or are read again, are published
// (announce).
func (m *Module) RecordJudgment(ctx context.Context, s *scoped.Scoped, id int64, j AccountJudgment) error {
	return m.changeStanding(ctx, s, id, func(*ent.ConnectionProviderState) (bool, error) {
		return true, m.writeJudgment(ctx, s, id, j)
	})
}

func (m *Module) writeJudgment(ctx context.Context, s *scoped.Scoped, id int64, j AccountJudgment) error {
	if j.fault != "" {
		return stopSettings(ctx, s, id, j.fault, m.now())
	}
	if err := restoreSettings(ctx, s, id); err != nil || !j.Rewrites() {
		return err
	}
	return s.Connection().UpdateOneID(id).
		SetSettingsVersion(narrow.Int32(int64(j.version))).SetAuthorizationEncrypted(j.sealed).Exec(ctx)
}

// SettingsTarget is the manifest stored settings are judged against and translated to.
type SettingsTarget struct {
	Manifest *v1.ProviderManifest

	setup providercatalog.Setup
	kind  providercatalog.SetupStatus
	// trustNewer takes settings of a newer version the manifest reads as they are: the release that
	// wrote them judged them, and only the edit of one translates it down.
	trustNewer bool
}

// Version is the settings version the target writes.
func (t SettingsTarget) Version() uint32 { return t.setup.Version }

// JudgeAccountInput is a Connection read with its sealed account, and whether it has senders.
type JudgeAccountInput struct {
	Target     SettingsTarget
	Row        *ent.Connection
	HasSenders bool
}

// JudgeAccount judges the account of one Connection. A stream or a topic the manifest no longer offers
// is no fault of the Connection (NotOffered). ErrVerificationUnavailable is an executor that could not
// be asked, which says nothing of the row.
func (m *Module) JudgeAccount(ctx context.Context, in JudgeAccountInput) (AccountJudgment, error) {
	target, row := in.Target, in.Row
	if target.setup.AccountFree && row.AuthorizationEncrypted != "" {
		return StoppedBy(providers.SettingsInvalid), nil
	}
	from := narrow.Uint32(int64(row.SettingsVersion))
	if target.kind == providercatalog.SetupOAuth || target.setup.AccountFree {
		// Neither setup uses account settings. OAuth execution separately requires an access token.
		if !providerexec.ReadsSettings(target.Manifest, from) {
			return StoppedBy(providers.SettingsUnsupportedVersion), nil
		}
		if in.HasSenders {
			return StoppedBy(providers.SettingsInvalid), nil
		}
		if row.AuthorizationEncrypted != "" {
			if _, err := m.cipher.Decrypt(row.AuthorizationEncrypted); err != nil {
				return StoppedBy(providers.SettingsUnreadable), nil //nolint:nilerr // the fault is the answer
			}
		}
		return AccountJudgment{}, nil
	}
	if target.kind != providercatalog.SetupAccountSchema {
		return StoppedBy(providers.SettingsInvalid), nil
	}
	values, err := secrets.OpenJSON[map[string]string](m.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return StoppedBy(providers.SettingsUnreadable), nil //nolint:nilerr // the fault is the answer
	}
	if target.trustNewer && from > target.Version() && providerexec.ReadsSettings(target.Manifest, from) {
		return AccountJudgment{asSaved: true}, nil
	}
	account, err := m.TranslateSettings(ctx, TranslateSettingsInput{Target: target, From: from, Values: values})
	if err != nil {
		return AccountJudgment{}, err
	}
	if account.Fault != "" {
		return StoppedBy(account.Fault), nil
	}
	if target.setup.ValidateAccount(target.setup.Account.Known(account.Values)) != nil || !target.setup.Account.SameIdentity(values, account.Values) {
		return StoppedBy(providers.SettingsInvalid), nil //nolint:nilerr // the fault is the answer
	}
	if from == target.Version() {
		return AccountJudgment{}, nil
	}
	sealed, err := secrets.SealJSON(m.cipher, account.Values)
	return AccountJudgment{sealed: sealed, version: target.Version()}, err
}

// TranslateSettingsInput is settings of version From: a sender's, of its Capability, or an account's,
// of none.
type TranslateSettingsInput struct {
	Target     SettingsTarget
	From       uint32
	Capability v1.Capability
	Values     map[string]string
}

// TranslatedSettings is settings in the version of their target, or the fault that keeps them from it.
type TranslatedSettings struct {
	Values map[string]string
	Fault  providers.SettingsFault
}

// TranslateSettings brings settings to the version of their target. ErrVerificationUnavailable is an
// executor that could not be asked.
func (m *Module) TranslateSettings(ctx context.Context, in TranslateSettingsInput) (TranslatedSettings, error) {
	manifest, to := in.Target.Manifest, in.Target.Version()
	if in.From == to {
		return TranslatedSettings{Values: in.Values}, nil
	}
	if !providerexec.ReadsSettings(manifest, in.From) {
		return TranslatedSettings{Fault: providers.SettingsUnsupportedVersion}, nil
	}
	result, err := m.executor.MigrateSettings(ctx, &v1.MigrateSettingsRequest{
		ProviderId: manifest.GetProviderId(), SettingsVersion: in.From, ToVersion: to, Capability: in.Capability, Settings: in.Values,
	})
	switch {
	case unreached(ctx, err) || providerexecutor.Busy(result.GetIssue()):
		return TranslatedSettings{}, errors.Join(ErrVerificationUnavailable, err)
	case err != nil || result == nil || result.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return TranslatedSettings{Fault: providers.SettingsInvalid}, nil //nolint:nilerr // the fault is the answer
	default:
		return TranslatedSettings{Values: result.GetSettings()}, nil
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
