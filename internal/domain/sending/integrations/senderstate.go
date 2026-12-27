package integrations

import (
	"context"
	"errors"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
	account, err := m.connections.Authorize(ctx, s, id, false)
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
		check := reading.check(row)
		checks = append(checks, check)
		if reading.accountRefused {
			if err := m.connections.RecordRefused(ctx, s, state, m.now()); err != nil {
				return nil, err
			}
			accountRefused = true
			// The other senders would get the same answer of the same credentials.
			break
		}
		answered = answered || reading.answered
		if err := m.recordSender(ctx, s, row.Edges.ProviderState, reading); err != nil {
			return nil, err
		}
	}
	return checks, m.recordAccountLimit(ctx, s, id, answered && !accountRefused)
}

// senderReading is what a Provider's answer about one sender means to the app.
type senderReading struct {
	availability connections.CheckState
	issue        connections.CheckIssue
	// answered says the Provider answered for the account, whatever it said of the sender.
	answered bool
	// accountRefused is a refusal of the app's token or its permissions, the Connection's.
	accountRefused bool
	// senderRefused is a refusal of this sender alone: a locked number or account of it, its
	// payment, or a number not connected.
	senderRefused bool
	// limits says the sender's limits were read; a nil one is a window the Provider does not bound.
	limits            bool
	perSecond, perDay *int
}

func (r senderReading) check(row *ent.Integration) connections.SenderCheck {
	return connections.SenderCheck{
		IntegrationID: row.ID, Name: row.Name, Availability: r.availability, Issue: r.issue,
		PerSecond: r.perSecond, PerDay: r.perDay,
	}
}

func (m *Module) readSender(ctx context.Context, account connections.SMSAccount, values map[string]string) senderReading {
	ctx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	report := m.providerCatalog.CheckAccount(ctx, account.Setup, providercatalog.CheckAccountInput{
		Version: account.Version, Credentials: account.SendCredentials(), AccountID: account.AccountID, UseSettings: values,
	})
	return readingOf(report)
}

// readingOf reads the answer of a check made with a sender's settings: access is the account's, and
// the sending feature is the sender's.
func readingOf(report *integrationv1.CheckConnectionResponse) senderReading {
	reading := senderReading{availability: connections.CheckUnknown, issue: connections.IssueOf(report.GetIssue())}
	switch report.GetAccess() {
	case integrationv1.CheckState_CHECK_STATE_UNAVAILABLE:
		reading.availability, reading.answered = connections.CheckUnavailable, true
		reading.accountRefused = refusedIssue(report.GetIssue())
		return reading
	case integrationv1.CheckState_CHECK_STATE_AVAILABLE:
		reading.answered = true
	case integrationv1.CheckState_CHECK_STATE_UNSPECIFIED, integrationv1.CheckState_CHECK_STATE_UNKNOWN:
		return reading
	}
	for _, feature := range report.GetFeatures() {
		if feature.GetCapability() != integrationv1.Capability_CAPABILITY_WHATSAPP_SEND {
			continue
		}
		reading.issue = connections.IssueOf(feature.GetIssue())
		switch feature.GetAvailability() {
		case integrationv1.CheckState_CHECK_STATE_AVAILABLE:
			reading.availability = connections.CheckAvailable
		case integrationv1.CheckState_CHECK_STATE_UNAVAILABLE:
			reading.availability = connections.CheckUnavailable
			reading.senderRefused = refusedIssue(feature.GetIssue()) ||
				feature.GetIssue() == integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED
		case integrationv1.CheckState_CHECK_STATE_UNSPECIFIED, integrationv1.CheckState_CHECK_STATE_UNKNOWN:
		}
		if quota := feature.GetSendQuota(); quota != nil {
			reading.limits = true
			reading.perSecond = limitOf(quota.GetPerSecond())
			// An account with no 24-hour limit reports no quota of its own.
			reading.perDay = limitOf(report.GetSendQuota().GetPerDay())
		}
	}
	return reading
}

func refusedIssue(issue integrationv1.CheckIssue) bool {
	return issue == integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS ||
		issue == integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED
}

// limitOf is a reported limit as it is stored; nil for none (0), and for one the app cannot hold to.
func limitOf(reported int64) *int {
	if reported <= 0 {
		return nil
	}
	return new(int(reported))
}

// recordSender stores what was read of one sender; state is its provider state as read before the
// Provider was asked.
func (m *Module) recordSender(ctx context.Context, s *ent.Scoped, state *ent.IntegrationProviderState, reading senderReading) error {
	if reading.senderRefused {
		if err := recordSenderRefused(ctx, s, state, m.now()); err != nil {
			return err
		}
	}
	if !reading.limits {
		return nil
	}
	update := senderStateOf(s, state.IntegrationID)
	if reading.perSecond == nil {
		update.ClearProviderMaxPerSecond()
	} else {
		update.SetProviderMaxPerSecond(*reading.perSecond)
	}
	if reading.perDay == nil {
		update.ClearProviderMaxPerDay()
	} else {
		update.SetProviderMaxPerDay(*reading.perDay)
	}
	_, err := update.Save(ctx)
	return err
}

// recordAccountLimit stores on the Connection id the lowest daily limit its senders were read with
// (ADR 0403), or, when the Provider did not answer for the account, that the read failed.
func (m *Module) recordAccountLimit(ctx context.Context, s *ent.Scoped, id int64, answered bool) error {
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
	return m.connections.RecordQuota(ctx, s, id, connections.RecordQuotaInput{Quota: quota, At: m.now()})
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
// its Integration until it is saved again. read is its state as whoever was refused read it, so a
// refusal that lands after any other write of the state, a save among them, changes nothing.
func recordSenderRefused(ctx context.Context, s *ent.Scoped, read *ent.IntegrationProviderState, at time.Time) error {
	err := senderRefusalMachine(lifecycle.Storage[senderStanding]{
		Read: func(context.Context) (senderStanding, error) { return senderStandingOf(read), nil },
		Write: func(ctx context.Context, _, _ senderStanding) (bool, error) {
			n, err := senderStateOf(s, read.IntegrationID).
				Where(integrationproviderstate.UpdatedAtEQ(read.UpdatedAt), integrationproviderstate.ProviderRefusedAtIsNil()).
				SetProviderRefusedAt(at).
				Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerSenderRefuse)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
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
