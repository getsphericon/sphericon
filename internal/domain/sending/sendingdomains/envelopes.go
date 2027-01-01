package sendingdomains

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingenvelope"
)

// EnvelopeState is where an email Integration's envelope domain (MAIL FROM, Return-Path) is set
// for a Sending domain, and so where SPF is checked for its mail (ADR 0184).
type EnvelopeState string

const (
	// EnvelopeProviderDefault: The Provider sends the domain's mail with its own MAIL FROM domain.
	EnvelopeProviderDefault EnvelopeState = "provider_default"
	// EnvelopeCustom: the Provider uses its configured custom MAIL FROM.
	EnvelopeCustom EnvelopeState = "custom"
	// EnvelopeUnknown: the identity could not be read, or has not been read yet.
	EnvelopeUnknown EnvelopeState = "unknown"
	// EnvelopeSetAtProvider: its envelope is managed outside the app.
	EnvelopeSetAtProvider EnvelopeState = "set_at_provider"
)

// Envelope is the envelope one email Integration sends a Sending domain's mail with, as its last
// check read it.
type Envelope struct {
	IntegrationID   int64
	IntegrationName string
	Provider        providers.ID
	State           EnvelopeState
	Records         []MailFromRecord
	// MailFrom is the custom MAIL FROM; set only when State is EnvelopeCustom.
	MailFrom *messaging.MailFrom
	// PermissionNeeded is the permission its Provider names (the manifest) when State is EnvelopeUnknown, empty otherwise.
	PermissionNeeded string
	// CheckedAt is when the envelope was read; nil for an externally managed envelope and before the first read.
	CheckedAt *time.Time
}

// View is a Sending domain as its readers see it: the row, the DNS records its owner publishes for
// it, and the envelope of each email Integration of the Workspace (ADR 0184).
type View struct {
	Domain    *ent.SendingDomain
	Records   DNSRecords
	Envelopes []Envelope
}

// newView is the View of d with its envelopes.
func newView(d *ent.SendingDomain, envelopes []Envelope) View {
	return View{Domain: d, Records: recordsFor(d), Envelopes: envelopes}
}

// viewsOf is the View of each of doms, their envelopes read at once.
func (m *Module) viewsOf(ctx context.Context, s *scoped.Scoped, doms []*ent.SendingDomain) ([]View, error) {
	envelopes, err := m.envelopes(ctx, s, doms)
	if err != nil {
		return nil, err
	}
	views := make([]View, len(doms))
	for i, d := range doms {
		views[i] = newView(d, envelopes[d.ID])
	}
	return views, nil
}

// viewOf is the View of dom.
func (m *Module) viewOf(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain) (View, error) {
	views, err := m.viewsOf(ctx, s, []*ent.SendingDomain{dom})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

// envelopes returns the envelopes of each of doms, keyed by Sending domain id: one per email
// Integration of the Workspace, the Test inbox excepted, in the order of their ids.
func (m *Module) envelopes(ctx context.Context, s *scoped.Scoped, doms []*ent.SendingDomain) (map[int64][]Envelope, error) {
	out := make(map[int64][]Envelope, len(doms))
	if len(doms) == 0 {
		return out, nil
	}
	integs, err := m.integrations.EnvelopeIntegrations(ctx, s)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(doms))
	for i, d := range doms {
		ids[i] = d.ID
	}
	rows, err := s.SendingDomainEnvelope().Query().
		Where(sendingdomainenvelope.SendingDomainIDIn(ids...)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	type key struct{ domain, integration int64 }
	read := make(map[key]*ent.SendingDomainEnvelope, len(rows))
	for _, r := range rows {
		read[key{r.SendingDomainID, r.IntegrationID}] = r
	}
	for _, d := range doms {
		envs := make([]Envelope, 0, len(integs))
		for _, integ := range integs {
			envs = append(envs, envelopeOf(integ, read[key{d.ID, integ.Row.ID}]))
		}
		out[d.ID] = envs
	}
	return out, nil
}

// envelopeStateOf is the state of a stored read of the envelope.
func envelopeStateOf(s sendingenvelope.State) EnvelopeState {
	switch s {
	case sendingenvelope.ProviderDefault:
		return EnvelopeProviderDefault
	case sendingenvelope.Custom:
		return EnvelopeCustom
	case sendingenvelope.Unknown:
		return EnvelopeUnknown
	}
	panic("sendingdomains: unknown envelope state " + string(s))
}

// envelopeOf is the envelope of integ as row, the last read of it for the domain (nil when none
// was made), says.
func envelopeOf(integ integrations.EnvelopeIntegration, row *ent.SendingDomainEnvelope) Envelope {
	env := Envelope{IntegrationID: integ.Row.ID, IntegrationName: integ.Row.Name, Provider: integ.ProviderID}
	switch {
	case row == nil && !integ.KeepsEnvelope:
		env.State = EnvelopeSetAtProvider
	case row == nil:
		env.State, env.PermissionNeeded = EnvelopeUnknown, integ.PermissionNeeded
	default:
		env.State, env.CheckedAt = envelopeStateOf(row.State), &row.CheckedAt
		env.Records = recordsOf(row)
		switch env.State {
		case EnvelopeCustom:
			env.MailFrom = &messaging.MailFrom{
				Domain: *row.MailFromDomain, Status: *row.MailFromStatus, OnMXFailure: *row.MailFromOnMxFailure,
			}
		case EnvelopeUnknown:
			env.PermissionNeeded = integ.PermissionNeeded
		case EnvelopeProviderDefault, EnvelopeSetAtProvider:
		}
	}
	return env
}

// envelopesToRead returns the email Integrations of the domain's Workspace whose provider keeps an
// envelope to read (ADR 0184). A failure to list them is logged and leaves none.
func (m *Module) envelopesToRead(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain) []int64 {
	integs, err := m.integrations.EnvelopeIntegrations(ctx, s)
	if err != nil {
		slog.WarnContext(ctx, "sending domain envelopes not read",
			"sending_domain_id", dom.ID, "workspace_id", dom.WorkspaceID, "err", err)
		return nil
	}
	return lo.FilterMap(integs, func(integ integrations.EnvelopeIntegration, _ int) (int64, bool) {
		return integ.Row.ID, integ.KeepsEnvelope
	})
}

// ReadEnvelope reads the envelope of a Sending domain at one email Integration (ADR 0184) and stores
// what it found. A read without an answer is stored as unknown. A read held back for now
// (providerexecutor.Postponed) says nothing of the envelope: the last read stays and the error is
// returned, so the job is put off (ADR 0351). A domain deleted meanwhile, and an Integration that is
// gone or keeps no envelope, are left alone; an unknown domain is ErrNotFound.
func (m *Module) ReadEnvelope(ctx context.Context, s *scoped.Scoped, domainID, integrationID int64) error {
	dom, err := m.row(ctx, s, domainID)
	if err != nil {
		return err
	}
	if dom.DiscardedAt != nil {
		return nil
	}
	integs, err := m.integrations.EnvelopeIntegrations(ctx, s)
	if err != nil {
		return err
	}
	integ, ok := lo.Find(integs, func(integ integrations.EnvelopeIntegration) bool { return integ.Row.ID == integrationID })
	if !ok || !integ.KeepsEnvelope {
		return nil
	}
	mailFrom, err := m.integrations.ReadMailFrom(ctx, s, integ.Row, dom.Domain)
	if _, held := providerexecutor.Postponed(err); held {
		return err
	}
	state := sendingenvelope.ProviderDefault
	switch {
	case err != nil:
		// A provider that answers the account is unavailable is the account's standing, which
		// the Connection's check reports; any other failure to read is the application's.
		if !errors.Is(err, messaging.ErrAccountUnavailable) {
			slog.WarnContext(ctx, "sending domain envelope unknown",
				"sending_domain_id", dom.ID, "workspace_id", dom.WorkspaceID, "integration_id", integ.Row.ID, "err", err)
		}
		state, mailFrom = sendingenvelope.Unknown, messaging.MailFrom{}
	case mailFrom.HasRecords() && !validMailFromRecords(mailFrom):
		state = sendingenvelope.Unknown
	case mailFrom.Domain != "":
		owner, ok := domainname.Normalize(mailFrom.Domain)
		if !ok || !strings.HasSuffix(owner, "."+dom.Domain) {
			state = sendingenvelope.Unknown
			break
		}
		mailFrom.Domain = owner
		state = sendingenvelope.Custom
	}
	var records envelopeDNS
	// With no records recommended there is nothing to look up in DNS.
	if state != sendingenvelope.Unknown && mailFrom.HasRecords() {
		host := mailFrom.Domain
		if host == "" {
			host, err = recommendedHost(ctx, s, dom.Domain)
			if err != nil {
				return fmt.Errorf("read the tracking hosts of the sending domain: %w", err)
			}
		}
		if _, ok := domainname.Normalize(host); ok {
			records = m.checkMailFromDNS(ctx, host, mailFrom)
		}
	}
	reading := envelopeReading{state: state, mailFrom: mailFrom, records: records}
	if err := reading.record(ctx, s, dom.ID, integ.Row.ID, m.now()); err != nil {
		return fmt.Errorf("store the envelope of the sending domain: %w", err)
	}
	return nil
}

type envelopeReading struct {
	state    sendingenvelope.State
	mailFrom messaging.MailFrom
	records  envelopeDNS
}

// record stores what a read of the domain's envelope at the Integration found, replacing
// the last read whole: a custom MAIL FROM's columns are cleared by a read that found none.
func (e envelopeReading) record(ctx context.Context, s *scoped.Scoped, domainID, integrationID int64, now time.Time) error {
	create := s.SendingDomainEnvelope().Create().
		SetSendingDomainID(domainID).
		SetIntegrationID(integrationID).
		SetState(e.state).
		SetCheckedAt(now)
	if e.records.host != "" {
		create.SetRecordHost(e.records.host).
			SetMxExchanger(e.mailFrom.MXTarget).
			SetMxPreference(e.mailFrom.MXPreference).
			SetRecommendedTxt(e.mailFrom.RecommendedTXT).
			SetMailFromMxStatus(e.records.mxStatus).
			SetMailFromSpfStatus(e.records.spfStatus)
	}
	if e.state == sendingenvelope.Custom {
		create.SetMailFromDomain(e.mailFrom.Domain).
			SetMailFromStatus(e.mailFrom.Status).
			SetMailFromOnMxFailure(e.mailFrom.OnMXFailure)
	}
	return create.
		OnConflictColumns(sendingdomainenvelope.FieldWorkspaceID, sendingdomainenvelope.FieldSendingDomainID, sendingdomainenvelope.FieldIntegrationID).
		Update(func(u *scoped.SendingDomainEnvelopeScopedUpsert) {
			u.UpdateState().
				UpdateRecordHost().
				UpdateMxExchanger().
				UpdateMxPreference().
				UpdateRecommendedTxt().
				UpdateMailFromMxStatus().
				UpdateMailFromSpfStatus().
				UpdateMailFromDomain().
				UpdateMailFromStatus().
				UpdateMailFromOnMxFailure().
				UpdateCheckedAt().
				UpdateUpdatedAt()
		}).
		Exec(ctx)
}
