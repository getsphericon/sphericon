package integrations

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/silence"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// quotaTimeout bounds one provider quota lookup, so a hung endpoint cannot stall a
// save or a job.
const quotaTimeout = 15 * time.Second

// RefreshQuota asks the Connection's provider for the account's send quota and standing and stores
// the answer in the Connection's provider state (ADR 0327, ADR 0168): providerlimit.EffectiveOf
// folds the quota into every sender's ceiling by the minimum rule, and a stopped account holds every
// Integration through the Connection. It runs after a sender is saved and after new credentials,
// and hourly from the periodic job, because provider limits and account standing can change
// independently of a save.
//
// A failed lookup (missing permission or a timeout) never blocks sending and is not returned: it is
// recorded as the moment it first failed (provider_quota_failed_at), which the UI shows as a
// warning, and the last known provider values and standing stay, so a transient blip neither lifts
// a ceiling nor sends into a stopped account, and never lifts an earlier stop. A later success
// clears the warning. Providers that cannot report a quota (SMTP) are left untouched.
// An error is returned only when the stored config cannot be read or the row cannot be written. A
// Connection that is gone or has no kept sender (ADR 0099) since the job was queued is nothing to
// do.
func (m *EmailProvider) RefreshQuota(ctx context.Context, s *ent.Scoped, id int64) error {
	senders, err := s.Integration().Query().Where(integration.ConnectionID(id)).Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	if len(senders) == 0 {
		return nil
	}
	// Read before the credentials are, so that an answer about replaced ones is dropped.
	began, err := s.Connection().QueryWithDiscarded().Where(entconnection.ID(id)).Only(ctx)
	if err != nil {
		return err
	}
	// The account's quota is the account's: any sender that can read it reads it for all.
	var reader messaging.QuotaReader
	var read *ent.Integration
	for _, sender := range senders {
		r, ok, err := m.quotaReader(ctx, s, sender)
		if err != nil {
			return err
		}
		if ok {
			reader, read = r, sender
			break
		}
	}
	if reader == nil {
		return nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	quota, lookupErr := reader.SendQuota(lookupCtx)

	now := m.now()
	if _, held := providerexecutor.Postponed(lookupErr); held {
		// Not asked for now, which says nothing of the account: the job is put off.
		return lookupErr
	}
	if lookupErr != nil {
		started, err := m.connections.RecordQuotaUnavailable(ctx, s, id, connections.QuotaFailureInput{At: now, Authorization: began.AuthorizationEncrypted})
		if err != nil {
			return err
		}
		// A provider that answers the account is unavailable is the account's standing, which the UI
		// shows its owners; any other failure to read is the application's. The operator is told of
		// it once, when the lookups start failing: the hourly job retries it until one succeeds.
		if started && !errors.Is(lookupErr, messaging.ErrAccountUnavailable) {
			slog.WarnContext(ctx, "provider send quota unavailable",
				"connection_id", id, "workspace_id", read.WorkspaceID, "err", lookupErr)
		}
		return nil
	}
	return m.connections.RecordQuota(ctx, s, id, connections.RecordQuotaInput{
		Quota:         quota,
		At:            now,
		Authorization: began.AuthorizationEncrypted,
	})
}

// RefreshReadings reads what the Provider of the Connection id reports: about each sender that is
// read on its own (Module.ReadSenders), and the quota of an email account (RefreshQuota).
func (m *EmailProvider) RefreshReadings(ctx context.Context, s *ent.Scoped, id int64) error {
	if _, err := m.senders.ReadSenders(ctx, s, id); err != nil {
		return err
	}
	return m.RefreshQuota(ctx, s, id)
}

// quotaReader builds a sender when its provider reports quota.
func (m *EmailProvider) quotaReader(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (reader messaging.QuotaReader, ok bool, err error) {
	switch integ.Channel {
	case channels.Email:
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return nil, false, nil // Other senders are read on their own (Module.ReadSenders).
	}
	if reports, err := reportsQuota(ctx, m.cipher, m.providerCatalog, integ); err != nil || !reports {
		return nil, false, err
	}
	built, err := m.resolver.EmailSender(ctx, s, integ)
	// An account that is gone, paused or waits for new settings has no quota to read.
	if errors.Is(err, messaging.ErrNoProvider) || errors.Is(err, messaging.ErrSettingsUnusable) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	reader, ok = messaging.AsQuotaReader(built)
	return reader, ok, nil
}

// reportsQuota checks the manifest before building an adapter to read the account's quota.
func reportsQuota(ctx context.Context, cipher *secrets.Cipher, catalog *providercatalog.Module, integ *ent.Integration) (bool, error) {
	switch integ.Channel {
	case channels.Email, channels.WhatsApp:
	case channels.SMS, channels.Telegram:
		return false, nil // These Channels report no quota.
	}
	if integ.ConnectionID == nil {
		// A sender with no account has no standing to read (a Built-in provider's: ADR 0327).
		return false, nil
	}
	account, err := providerOf(cipher, integ)
	if err != nil {
		return false, fmt.Errorf("decrypt integration %d config: %w", integ.ID, err)
	}
	periodic := catalog.PeriodicQuotaProviders(ctx)
	return slices.Contains(periodic, account), nil
}

// Standing records what a send learns of the provider's standing on the account of an Integration's
// Connection (ADR 0327): the role of Outbound send, which holds the clock and no Integrations
// module.
type Standing struct {
	connections *connections.Module
	now         func() time.Time
}

// NewStanding builds the role. The accounts module keeps the Connection's provider state and now is the clock a
// refusal is dated by.
func NewStanding(accounts *connections.Module, now func() time.Time) *Standing {
	return &Standing{connections: accounts, now: now}
}

// RecordRefused stores, at the clock, that the provider refused the credentials integ was sent
// with, on its Connection: every Integration through it is held until new credentials are saved.
// integ is read with its Connection's provider state (providerlimit.StateOf), as the send judged
// it. The refusal is of those credentials only: one that lands after a save replaced them, or
// after another send recorded it, changes nothing.
func (p *Standing) RecordRefused(ctx context.Context, s *ent.Scoped, integ *ent.Integration) error {
	if integ.ConnectionID == nil {
		return nil // A sender with no account has no credentials to refuse.
	}
	return p.connections.RecordRefused(ctx, s, providerlimit.StateOf(integ), p.now())
}

// HeardInput is what one send heard of the account of its sender.
type HeardInput struct {
	// Integration is the sender, read with its Connection's provider state (providerlimit.StateOf), as
	// the send judged it.
	Integration *ent.Integration
	Heard       *providerexecutor.Heard
	// WaitingUntil is the moment the send was put off until, zero when nothing of it waits.
	WaitingUntil time.Time
}

// Heard stores what a send heard of its Connection's account (ADR 0327): an answer ends a silence,
// and a silence of the provider starts or continues one.
func (p *Standing) Heard(ctx context.Context, s *ent.Scoped, in HeardInput) error {
	integ, heard, waitingUntil := in.Integration, in.Heard, in.WaitingUntil
	if integ == nil || integ.ConnectionID == nil {
		return nil // A sender with no account.
	}
	read := providerlimit.StateOf(integ)
	switch {
	case read.ConnectionID == 0:
		return nil // Its Connection is deleted.
	case heard.Answered():
		return p.connections.HeardAnswer(ctx, s, read)
	case heard.Silent(), heard.Unreached():
		return p.connections.HeardSilence(ctx, s, read, silence.Hearing{
			Paused: heard.Paused(), Unreached: !heard.Silent(), WaitingUntil: waitingUntil,
		})
	}
	return nil
}

// RecordSenderRefused stores, at the clock, that the provider refused the sender integ alone, which
// holds its Integration and no other of its Connection until it is saved again (ADR 0403). integ is
// read with its provider state, as the send judged it.
func (p *Standing) RecordSenderRefused(ctx context.Context, s *ent.Scoped, integ *ent.Integration) error {
	if integ.Edges.ProviderState == nil {
		return fmt.Errorf("integrations: sender %d was read without its provider state", integ.ID)
	}
	return recordSenderRefused(ctx, p.connections, s, integ, p.now())
}
