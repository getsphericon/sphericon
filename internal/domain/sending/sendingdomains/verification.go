package sendingdomains

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Verify runs the live DNS check of the domain now, when a person asks for it, and returns the
// domain as the check left it: `verified`, `lastCheckedAt`, `dmarcCheckedAt`, `dmarcFoundAt` and
// the envelopes are the outcome. It confirms the domain is in the Workspace and kept first: an unknown or a
// deleted domain is ErrNotFound.
func (m *Module) Verify(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	if _, err := m.editable(ctx, s, id); err != nil {
		return View{}, err
	}
	if err := m.Recheck(ctx, s, id); err != nil {
		return View{}, err
	}
	return m.Get(ctx, s, id)
}

// Recheck checks one Sending domain whole, for a person who waits for the answer: its records
// (RecheckRecords), then the envelope of each email Integration (ReadEnvelope), so a domain just
// verified shows its envelopes before any send. The envelopes never fail the check: one the Provider
// was not asked for now stays as last read.
func (m *Module) Recheck(ctx context.Context, s *scoped.Scoped, id int64) error {
	integrationIDs, err := m.RecheckRecords(ctx, s, id)
	if err != nil {
		return err
	}
	for _, integrationID := range integrationIDs {
		err := m.ReadEnvelope(ctx, s, id, integrationID)
		if _, held := providerexecutor.Postponed(err); err != nil && !held {
			slog.WarnContext(ctx, "sending domain envelope not read",
				"sending_domain_id", id, "integration_id", integrationID, "err", err)
		}
	}
	return nil
}

// RecheckRecords checks the DKIM of one Sending domain, then its DMARC record, and returns the email
// Integrations whose envelope is to be read next (ReadEnvelope, ADR 0184). A DKIM lookup error is
// returned so the job retries; DMARC and a failure to list the Integrations never fail the check nor
// change its DKIM result (ADR 0012).
// A deleted domain is not kept working (ADR 0099): a check queued before the deletion does nothing.
// An unknown id is ErrNotFound.
func (m *Module) RecheckRecords(ctx context.Context, s *scoped.Scoped, id int64) ([]int64, error) {
	dom, err := m.row(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if dom.DiscardedAt != nil {
		return nil, nil
	}
	if err := m.checkDKIM(ctx, s, dom); err != nil {
		return nil, err
	}
	m.checkDMARC(ctx, s, dom)
	return m.envelopesToRead(ctx, s, dom), nil
}

// checkDKIM looks the DKIM record of a kept domain already read up and stores the outcome
// (recordDKIM). The write lands only while the domain is still kept, so one deleted during the
// lookup is neither changed nor reported. A lookup the resolver failed is returned and only stamps
// the check time, which moves the domain to the back of RecheckSchedule.Due's order: domains whose
// DNS does not answer cannot hold back the re-check of the others.
func (m *Module) checkDKIM(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain) error {
	verified, err := m.dns.VerifyDKIM(ctx, dom)
	if err != nil {
		return errors.Join(err, stampCheck(ctx, events.Unaudited(s), dom, m.now()))
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.recordDKIM(ctx, ts, dom, verified, m.now())
	})
}

// checkDMARC looks the domain's DMARC record up and stores the answer (recordDMARC). A failed
// lookup or write is logged and changes nothing: the domain stays as the last answer left it.
func (m *Module) checkDMARC(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain) {
	found, err := m.dns.LookupDMARC(ctx, dom.Domain)
	if err != nil {
		slog.WarnContext(ctx, "sending domain DMARC lookup failed",
			"sending_domain_id", dom.ID, "workspace_id", dom.WorkspaceID, "domain", dom.Domain, "err", err)
		return
	}
	if err := recordDMARC(ctx, s, dom, found, m.now()); err != nil {
		slog.WarnContext(ctx, "sending domain DMARC result not stored",
			"sending_domain_id", dom.ID, "workspace_id", dom.WorkspaceID, "err", err)
	}
}

// recordDKIM stores what a live DKIM check of dom found (ADR 0010): last_checked_at, verified_at
// when it becomes verified (clearing the loss) and verification_lost_at when it stops being. dom is
// the kept domain as the check read it before its lookup. The write is a compare-and-swap on the
// state the check read and lands only while the domain is still kept: a check that lost to another
// one, or a domain deleted during the lookup, stores nothing, and the stored state is the answer.
// A loss publishes sendingevents.SendingDomainVerificationLost in the transaction of s, so the Owners
// are told once per loss (ADR 0046, ADR 0105), and is no error of the application's to log. A check's outcome is not an edit by whoever asked
// for it: the write is left out of the Audit log (events.Unaudited), as is recordDMARC's.
func (m *Module) recordDKIM(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain, verified bool, now time.Time) error {
	actor := s.Actor()
	s = events.Unaudited(s)
	trigger := DKIMMissing
	if verified {
		trigger = DKIMFound
	}
	moved, err := moveDKIM(ctx, s, dom, trigger, now, func(u *scoped.SendingDomainScopedUpdate) { u.SetLastCheckedAt(now) })
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		// Lost the swap: another check moved the domain, its selector or key moved, or it is
		// deleted or gone. The stored state is the answer.
		return nil
	}
	if err != nil {
		return err
	}
	if !moved {
		// The check found what the state says: only the check time moves, while the domain is
		// still the one the check judged.
		return stampCheck(ctx, s, dom, now)
	}
	if verified {
		userID, err := events.UserOf(actor)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, s, &sendingevents.SendingDomainVerified{
			WorkspaceID: dom.WorkspaceID, SendingDomainID: dom.ID, UserID: userID, OccurredAt: now,
		})
	}
	host, _ := DKIMRecord(dom.DkimSelector, dom.Domain, dom.DkimPublicKey)
	return m.bus.PublishIn(ctx, s, &sendingevents.SendingDomainVerificationLost{
		WorkspaceID: dom.WorkspaceID, SendingDomainID: dom.ID, Domain: dom.Domain,
		Record: host,
	})
}

// stampCheck moves only the check time of dom, while it is still the domain the check judged.
func stampCheck(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain, now time.Time) error {
	_, err := s.SendingDomain().Update().Where(asJudged(dom)...).SetLastCheckedAt(now).Save(ctx)
	return err
}

// recordDMARC stores what a DMARC lookup of dom found (ADR 0012): dmarc_checked_at that a lookup
// answered, and dmarc_found_at when the record was first found, set when a lookup finds it and it
// was not yet, cleared when one finds none. dom is the kept domain as the check read it. The move
// of dmarc_found_at is a compare-and-swap on the state it leaves; the write is an update of its
// own, so it never touches the DKIM moments, and a check that loses the swap, or a domain deleted
// meanwhile, leaves the answer the stored row has and is no error.
func recordDMARC(ctx context.Context, s *scoped.Scoped, dom *ent.SendingDomain, found bool, now time.Time) error {
	upd := events.Unaudited(s).SendingDomain().UpdateOneID(dom.ID).
		Where(sendingdomain.DiscardedAtIsNil()).
		SetDmarcCheckedAt(now)
	switch {
	case found && dom.DmarcFoundAt == nil:
		upd.Where(sendingdomain.DmarcFoundAtIsNil()).SetDmarcFoundAt(now)
	case !found && dom.DmarcFoundAt != nil:
		upd.Where(sendingdomain.DmarcFoundAtNotNil()).ClearDmarcFoundAt()
	}
	return ent.MaskNotFound(upd.Exec(ctx))
}

// RecheckSchedule finds Sending domains to recheck across Workspaces.
type RecheckSchedule struct {
	client *scoped.Unscoped
}

func NewRecheckSchedule(client *scoped.Unscoped) *RecheckSchedule {
	return &RecheckSchedule{client: client}
}

// Due returns up to limit of the Sending domains of every Workspace whose DKIM is to be
// re-checked, each with only its id and its Workspace (the check job names both),
// least-recently-checked first with NULLS FIRST: a freshly added, never-checked domain
// is verified soonest rather than starved behind already-checked ones (plain ASC sorts NULLs last
// in Postgres). A deleted (discarded) domain is skipped (ADR 0099). It reads across Workspaces,
// before any scope exists, through the raw client.
func (m *RecheckSchedule) Due(ctx context.Context, limit int) ([]*ent.SendingDomain, error) {
	return m.client.SendingDomain.Query().
		Where(sendingdomain.DiscardedAtIsNil()).
		Order(sendingdomain.ByLastCheckedAt(sql.OrderAsc(), sql.OrderNullsFirst())).
		Limit(limit).
		Select(sendingdomain.FieldID, sendingdomain.FieldWorkspaceID).
		All(ctx)
}
