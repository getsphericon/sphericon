package integrations

import (
	"context"
	"errors"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/senderreading"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// What the provider says of one route alone (ADR 0403), a WhatsApp number's readings and refusals,
// lives in the Integration's provider state. Its Connection keeps what concerns the account: a
// refusal of the app's token, and the lowest daily limit read among its numbers.

// readsSenders reports whether the Provider of a sender on the Channel is asked about that sender
// alone, with its settings, for its limits and its standing.
func readsSenders(channel channels.Channel) bool {
	switch channel {
	case channels.WhatsApp:
		return true
	case channels.Email, channels.SMS, channels.Telegram:
		// An email account is read once for all its senders (EmailProvider.RefreshQuota); the
		// others report nothing.
		return false
	}
	return false
}

// CheckConnection is the check of the Connection id with what its Provider says of each sender
// read on its own (connections.Module.Check, ADR 0403). The readings and the refusals are stored as
// the periodic read stores them.
func (m *Module) CheckConnection(ctx context.Context, s *ent.Scoped, id int64) (connections.CheckReport, error) {
	report, err := m.connections.Check(ctx, s, id)
	if err != nil {
		return report, err
	}
	report.Senders, err = m.ReadSenders(ctx, s, id)
	return report, err
}

// ReadSenders asks the Provider of the Connection id about each of its senders that is read on its
// own (readsSenders), and stores the answers: the sender's limits and a refusal that is its own on
// the sender, a refusal of the account's credentials on the Connection, and the lowest daily limit
// among the senders as the Connection's. A Connection with no such sender is left alone. An answer
// the Provider could not give keeps what was read before.
func (m *Module) ReadSenders(ctx context.Context, s *ent.Scoped, id int64) ([]connections.SenderCheck, error) {
	rows, err := s.Integration().Query().Where(integration.ConnectionID(id)).WithProviderState().
		Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	var senders []*ent.Integration
	for _, row := range rows {
		if readsSenders(row.Channel) {
			senders = append(senders, row)
		}
	}
	if len(senders) == 0 {
		return nil, nil
	}
	// Read before the credentials are, so that a limit read with replaced ones is dropped.
	began, err := s.Connection().QueryWithDiscarded().Where(entconnection.ID(id)).Only(ctx)
	if err != nil {
		return nil, err
	}
	account, err := m.connections.Authorize(ctx, s, id)
	if errors.Is(err, connections.ErrNotFound) || errors.Is(err, connections.ErrSettingsUnopened) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Read before the Provider is asked: a refusal is of the credentials it was asked with.
	state, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).Only(ctx)
	if err != nil {
		return nil, err
	}

	checks := make([]connections.SenderCheck, 0, len(senders))
	answered, accountRefused := false, false
	for _, row := range senders {
		values, err := m.valuesOf(row.ConfigEncrypted)
		if err != nil {
			return nil, err
		}
		reading := m.readSender(ctx, account, values)
		check := checkOf(row, reading)
		checks = append(checks, check)
		if reading.AccountRefused {
			if err := m.connections.RecordRefused(ctx, s, state, m.now()); err != nil {
				return nil, err
			}
			accountRefused = true
			// The other senders would get the same answer of the same credentials.
			break
		}
		answered = answered || reading.Answered
		if err := m.recordSender(ctx, s, row, reading); err != nil {
			return nil, err
		}
	}
	return checks, m.recordAccountLimit(ctx, s, began, answered && !accountRefused)
}

// checkOf is the check of the sender row as it was read.
func checkOf(row *ent.Integration, r senderreading.Reading) connections.SenderCheck {
	return connections.SenderCheck{
		IntegrationID: row.ID, Name: row.Name, Availability: r.Availability, Issue: r.Issue,
		PerSecond: r.PerSecond, PerDay: r.PerDay,
	}
}

func (m *Module) readSender(ctx context.Context, account connections.OpenedAccount, values map[string]string) senderreading.Reading {
	ctx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	report := m.providerCatalog.CheckAccount(ctx, account.Setup, providercatalog.CheckAccountInput{
		Version: account.Version, Credentials: account.SendCredentials(), AccountID: account.AccountID, UseSettings: values,
	})
	return senderreading.Read(answerOf(report))
}

// answerOf is the report of a check made with a sender's settings, in the app's words.
func answerOf(report *integrationv1.CheckConnectionResponse) senderreading.Answer {
	answer := senderreading.Answer{
		Access: connections.CheckStateOf(report.GetAccess()), Issue: connections.IssueOf(report.GetIssue()),
		PerDay: report.GetSendQuota().GetPerDay(),
	}
	for _, feature := range report.GetFeatures() {
		if feature.GetCapability() != integrationv1.Capability_CAPABILITY_WHATSAPP_SEND {
			continue
		}
		quota := feature.GetSendQuota()
		answer.Feature = &senderreading.Feature{
			Availability: connections.CheckStateOf(feature.GetAvailability()), Issue: connections.IssueOf(feature.GetIssue()),
			Quota: quota != nil, PerSecond: quota.GetPerSecond(),
		}
	}
	return answer
}

// recordSender stores what was read of one sender; row is the sender, with its provider state, as
// read before the Provider was asked.
func (m *Module) recordSender(ctx context.Context, s *ent.Scoped, row *ent.Integration, reading senderreading.Reading) error {
	state := row.Edges.ProviderState
	if reading.SenderRefused {
		if err := recordSenderRefused(ctx, sendersStop{accounts: m.connections, bus: m.bus}, s, row, m.now()); err != nil {
			return err
		}
	}
	if !reading.Limits {
		return nil
	}
	update := senderStateOf(s, state.IntegrationID)
	if reading.PerSecond == nil {
		update.ClearProviderMaxPerSecond()
	} else {
		update.SetProviderMaxPerSecond(*reading.PerSecond)
	}
	if reading.PerDay == nil {
		update.ClearProviderMaxPerDay()
	} else {
		update.SetProviderMaxPerDay(*reading.PerDay)
	}
	_, err := update.Save(ctx)
	return err
}

// recordAccountLimit stores on the Connection id the lowest daily limit its senders were read with
// (ADR 0403), or, when the Provider did not answer for the account, that the read failed.
func (m *Module) recordAccountLimit(ctx context.Context, s *ent.Scoped, began *ent.Connection, answered bool) error {
	id := began.ID
	if !answered {
		_, err := m.connections.RecordQuotaUnavailable(ctx, s, id, m.now())
		return err
	}
	states, err := s.IntegrationProviderState().Query().
		Where(integrationproviderstate.HasIntegrationWith(integration.ConnectionID(id), integration.DiscardedAtIsNil()),
			integrationproviderstate.ProviderMaxPerDayNotNil()).
		All(ctx)
	if err != nil {
		return err
	}
	var quota messaging.Quota
	for _, state := range states {
		if quota.PerDay == nil || *state.ProviderMaxPerDay < *quota.PerDay {
			quota.PerDay = state.ProviderMaxPerDay
		}
	}
	return m.connections.RecordQuota(ctx, s, id, connections.RecordQuotaInput{Quota: quota, At: m.now(), Authorization: began.AuthorizationEncrypted})
}

// saveSender ends what was said of a sender that was just saved (ADR 0403): its refusal, and, when
// its settings changed, the limits read with the old ones.
func saveSender(ctx context.Context, s *ent.Scoped, id int64, settingsChanged bool) error {
	if settingsChanged {
		if _, err := senderStateOf(s, id).ClearProviderMaxPerSecond().ClearProviderMaxPerDay().Save(ctx); err != nil {
			return err
		}
	}
	state, err := s.IntegrationProviderState().Query().Where(integrationproviderstate.IntegrationID(id)).Only(ctx)
	if err != nil {
		return err
	}
	return senderRefusalMachine(lifecycle.Storage[senderStanding]{
		Read: func(context.Context) (senderStanding, error) { return senderStandingOf(state), nil },
		Write: func(ctx context.Context, _, _ senderStanding) (bool, error) {
			n, err := senderStateOf(s, id).Where(integrationproviderstate.ProviderRefusedAtNotNil()).ClearProviderRefusedAt().Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerSave)
}

// recordSenderRefused stores, at the clock, that the Provider refused this sender alone, which holds
// its Integration until it is saved again. sent is the sender, with its provider state, as whoever
// was refused read it, so a refusal that lands after a save of it changes nothing. The state's own
// writes, a delivery notice's receipt among them, do not stand in its way. A refusal stored is
// published through stop, in its transaction.
func recordSenderRefused(ctx context.Context, stop sendersStop, s *ent.Scoped, sent *ent.Integration, at time.Time) error {
	return stop.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		stored, err := writeSenderRefusal(ctx, ts, sent, at)
		// A sender with no account has no Connection to name, and no page to send its Owners to.
		if err != nil || !stored || sent.ConnectionID == nil {
			return err
		}
		return stop.accounts.AnnounceStop(ctx, ts, connections.Stop{
			ConnectionID: *sent.ConnectionID, Reason: holdreason.ProviderRefused,
			IntegrationID: sent.ID, IntegrationName: sent.Name, Since: at,
		})
	})
}

// sendersStop is what publishes the stop of one sender: the module that publishes its Connection's
// stops, and the bus of the transaction.
type sendersStop struct {
	accounts *connections.Module
	bus      *events.Bus
}

// writeSenderRefusal stores the refusal; stored is false when one is already recorded, or the sender
// was saved since it was read.
func writeSenderRefusal(ctx context.Context, s *ent.Scoped, sent *ent.Integration, at time.Time) (stored bool, err error) {
	read := sent.Edges.ProviderState
	err = senderRefusalMachine(lifecycle.Storage[senderStanding]{
		Read: func(context.Context) (senderStanding, error) { return senderStandingOf(read), nil },
		Write: func(ctx context.Context, _, _ senderStanding) (bool, error) {
			n, err := senderStateOf(s, read.IntegrationID).
				Where(integrationproviderstate.HasIntegrationWith(integration.UpdatedAtEQ(sent.UpdatedAt)),
					integrationproviderstate.ProviderRefusedAtIsNil()).
				SetProviderRefusedAt(at).
				Save(ctx)
			stored = n == 1
			return stored, err
		},
	}).FireCtx(ctx, triggerSenderRefuse)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return false, nil
	}
	return stored, err
}

func senderStateOf(s *ent.Scoped, id int64) *ent.IntegrationProviderStateScopedUpdate {
	return s.IntegrationProviderState().Update().Where(integrationproviderstate.IntegrationID(id))
}

// senderStanding is the Provider's standing of one sender, kept as provider_refused_at: a machine
// (ADR 0109).
type senderStanding string

const (
	senderAccepted senderStanding = "accepted"
	senderRefused  senderStanding = "refused"
)

type senderTrigger string

const (
	// triggerSenderRefuse is a check or a send the Provider refused for the sender.
	triggerSenderRefuse senderTrigger = "refuse"
	// triggerSave is a save of the Integration.
	triggerSave senderTrigger = "save"
)

func senderStandingOf(state *ent.IntegrationProviderState) senderStanding {
	if state.ProviderRefusedAt != nil {
		return senderRefused
	}
	return senderAccepted
}

func senderRefusalMachine(storage lifecycle.Storage[senderStanding]) *stateless.StateMachine {
	m := lifecycle.New(storage)
	m.Configure(senderAccepted).
		Permit(triggerSenderRefuse, senderRefused).
		Ignore(triggerSave)
	m.Configure(senderRefused).
		Permit(triggerSave, senderAccepted).
		Ignore(triggerSenderRefuse)
	return m
}
