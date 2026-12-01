// Package mailboxproviders owns the Mailbox providers of the recipient domains (GLOSSARY "Mailbox
// provider", ADR 0185): who runs a domain's mail, read from its MX hosts against a fixed table
// (table.go), and whether that provider reports complaints. The provider is kept in an
// Instance-wide record per recipient domain, which two jobs keep: the sweep (Sweep) records every
// domain that the delivery Events of the Event retention window or the retained sent email
// messages name, and deletes the records of the others, and the lookup (LookUp) reads the MX of
// the domains due one through the host's resolver. No send and no Ingest hook call waits on DNS:
// only these jobs look a domain up, and a read joins an Event or a message to its domain's record
// when it is made (reads.go), so a domain not yet looked up is at no provider until the job has
// run.
//
// The records belong to no Workspace and hold no person, and the sweep reads the delivery Events
// and the sent email messages of every Workspace, so the package holds the raw ent client.
package mailboxproviders

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/recipientdomain"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/domainname"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

const (
	// RefreshAfter is the period after which a domain is looked up again, so a domain that moves
	// to another provider is reclassified (user story 17).
	RefreshAfter = 7 * 24 * time.Hour
	// retryAfter is how long after a lookup that got no answer a domain never answered for is
	// tried again: after the next hourly run, behind the domains not tried yet.
	retryAfter = 30 * time.Minute
	// recentWindow is how far back the lookup looks for domains new delivery Events name, so a
	// new domain is looked up within the hour; the daily sweep finds any it missed (a late
	// notice, an import of history).
	recentWindow = 3 * time.Hour
	// lookupBatch bounds the domains one lookup run resolves; the next run takes the rest.
	lookupBatch = 500
	// lookupConcurrency bounds the MX queries in flight at once.
	lookupConcurrency = 16
	// lookupTimeout bounds one domain's MX query, so a batch of queries that all time out
	// (lookupBatch / lookupConcurrency * lookupTimeout) still fits the job's timeout.
	lookupTimeout = 5 * time.Second
	// writeBatch bounds the rows one statement inserts or deletes.
	writeBatch = 1000
)

// MXLookup resolves the mail exchangers of a domain: the host's resolver, as the address check's
// (addresscheck.Resolver).
type MXLookup func(ctx context.Context, domain string) ([]*net.MX, error)

// Module keeps the recipient domains' records.
type Module struct {
	client    *ent.Client
	lookup    MXLookup
	retention time.Duration
	now       func() time.Time
}

// New builds the module over the raw client and the host's resolver; retention is the Event
// retention window (0: Events never expire, so a record lasts while any delivery Event names its
// domain), now the Instance clock. The Outbound messages follow a retention of their own: the
// sweep keeps the domain of every sent email message still kept, whatever its age.
func New(client *ent.Client, lookup MXLookup, retention time.Duration, now func() time.Time) *Module {
	return &Module{client: client, lookup: lookup, retention: retention, now: now}
}

// The unique constraint of the records (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("recipient_domains_domain_key",
		"a domain is inserted only ON CONFLICT (domain) DO NOTHING, and a lookup updates rows by id"),
)

// Swept is what one sweep did.
type Swept struct {
	// Named is the domains the delivery Events of the window or the retained messages name.
	Named int
	// Deleted is the records of the domains neither names.
	Deleted int
}

// Sweep records every domain that a delivery Event of the Event retention window or a retained
// sent email message names, to be looked up, and deletes the records of the domains none of them
// names (ADR 0185): the records then never outlive the Events and the messages that make them
// matter. The messages count because they follow a retention of their own, which can outlast the
// Events', and the split by Mailbox provider (Split) reads them: a domain only they name keeps its
// provider while they last.
func (m *Module) Sweep(ctx context.Context) (Swept, error) {
	now := m.now()
	byEvents, err := m.named(ctx, m.windowStart(now))
	if err != nil {
		return Swept{}, err
	}
	byMessages, err := m.sentTo(ctx)
	if err != nil {
		return Swept{}, err
	}
	named := slices.Compact(slices.Sorted(slices.Values(slices.Concat(byEvents, byMessages))))
	if err := m.add(ctx, named); err != nil {
		return Swept{}, err
	}
	deleted, err := m.deleteUnnamed(ctx, named)
	if err != nil {
		return Swept{}, err
	}
	return Swept{Named: len(named), Deleted: deleted}, nil
}

// Looked is what one lookup run did.
type Looked struct {
	// Answered is the domains whose provider the run recorded.
	Answered int
	// Unanswered is the domains whose lookup got no answer, tried again by a later run.
	Unanswered int
}

// LookUp records the domains delivery Events named in the last hours, then reads the MX of the
// domains due a lookup, at most a batch of them: those never looked up first, then those whose
// lookup got no answer, then those looked up longer than RefreshAfter ago. A definite answer,
// "no such domain" or "no exchanger" included, records the provider; a lookup that gets none (a
// server failure, a timeout) records nothing of the domain but the try, so a known provider stays.
func (m *Module) LookUp(ctx context.Context) (Looked, error) {
	now := m.now()
	since := now.Add(-recentWindow)
	if start := m.windowStart(now); start.After(since) {
		since = start
	}
	recent, err := m.named(ctx, since)
	if err != nil {
		return Looked{}, err
	}
	if err := m.add(ctx, recent); err != nil {
		return Looked{}, err
	}
	due, err := m.due(ctx, now)
	if err != nil {
		return Looked{}, err
	}
	answers, err := m.resolveAll(ctx, due)
	if err != nil {
		return Looked{}, err
	}
	if err := m.record(ctx, answers, now); err != nil {
		return Looked{}, err
	}
	return Looked{Answered: len(due) - len(answers.unanswered), Unanswered: len(answers.unanswered)}, nil
}

// windowStart is where the Event retention window starts at now; the zero time when Events never
// expire.
func (m *Module) windowStart(now time.Time) time.Time {
	if m.retention <= 0 {
		return time.Time{}
	}
	return now.Add(-m.retention)
}

// named is the recipient domains of the delivery Events of every Workspace that happened since
// since, as the reads join them (recipientDomain): the mail kept in a Test inbox reached no
// mailbox, so it names none.
func (m *Module) named(ctx context.Context, since time.Time) ([]string, error) {
	var rows []namedDomain
	err := m.client.Event.Query().
		Where(
			event.ActionIn(systemevent.EmailDeliveryActions...),
			event.OccurredAtGTE(since),
			event.EmailNotNil(),
			events.NotCaptured(),
		).
		Modify(func(s *sql.Selector) {
			s.Select(sql.As(recipientDomain(s.C(event.FieldEmail)), "domain")).Distinct()
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("mailbox providers: read the named domains: %w", err)
	}
	return domainsOf(rows), nil
}

// sentTo is the recipient domains of the sent email messages of every Workspace still kept, as
// the split reads them (Split): captured messages included, since the split counts them.
func (m *Module) sentTo(ctx context.Context) ([]string, error) {
	var rows []namedDomain
	err := m.client.OutboundMessage.Query().
		Where(sentEmail(), outboundmessage.DestinationNotNil()).
		Modify(func(s *sql.Selector) {
			s.Select(sql.As(recipientDomain(s.C(outboundmessage.FieldDestination)), "domain")).Distinct()
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("mailbox providers: read the domains of the sent messages: %w", err)
	}
	return domainsOf(rows), nil
}

// namedDomain is a row of a read of recipient domains.
type namedDomain struct {
	Domain string `json:"domain"`
}

// domainsOf is the domains of rows, without the empty one of an address with no "@".
func domainsOf(rows []namedDomain) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Domain != "" {
			out = append(out, r.Domain)
		}
	}
	return out
}

// add inserts a record, not looked up yet, for each domain that has none.
func (m *Module) add(ctx context.Context, domains []string) error {
	for batch := range slices.Chunk(domains, writeBatch) {
		builders := make([]*ent.RecipientDomainCreate, len(batch))
		for i, d := range batch {
			builders[i] = m.client.RecipientDomain.Create().SetDomain(d)
		}
		err := m.client.RecipientDomain.CreateBulk(builders...).
			OnConflictColumns(recipientdomain.FieldDomain).DoNothing().
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("mailbox providers: add domains: %w", err)
		}
	}
	return nil
}

// deleteUnnamed deletes the records of the domains not in named, and returns how many.
func (m *Module) deleteUnnamed(ctx context.Context, named []string) (int, error) {
	keep := make(map[string]struct{}, len(named))
	for _, d := range named {
		keep[d] = struct{}{}
	}
	records, err := m.client.RecipientDomain.Query().
		Select(recipientdomain.FieldID, recipientdomain.FieldDomain).
		All(ctx)
	if err != nil {
		return 0, fmt.Errorf("mailbox providers: read the records: %w", err)
	}
	var gone []int64
	for _, r := range records {
		if _, ok := keep[r.Domain]; !ok {
			gone = append(gone, r.ID)
		}
	}
	deleted := 0
	for batch := range slices.Chunk(gone, writeBatch) {
		n, err := m.client.RecipientDomain.Delete().Where(recipientdomain.IDIn(batch...)).Exec(ctx)
		if err != nil {
			return deleted, fmt.Errorf("mailbox providers: delete domains: %w", err)
		}
		deleted += n
	}
	return deleted, nil
}

// due is the records due a lookup at now, at most a batch, in the order LookUp gives.
func (m *Module) due(ctx context.Context, now time.Time) ([]*ent.RecipientDomain, error) {
	rows, err := m.client.RecipientDomain.Query().
		Where(recipientdomain.Or(
			recipientdomain.LookedUpAtIsNil(),
			recipientdomain.And(recipientdomain.ProviderIsNil(), recipientdomain.LookedUpAtLTE(now.Add(-retryAfter))),
			recipientdomain.LookedUpAtLTE(now.Add(-RefreshAfter)),
		)).
		Order(
			recipientdomain.ByLookedUpAt(sql.OrderNullsFirst()),
			recipientdomain.ByID(),
		).
		Limit(lookupBatch).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("mailbox providers: read the domains due: %w", err)
	}
	return rows, nil
}

// answers are the ids of the records a lookup run tried: by the provider their answer named, and
// those that got no answer.
type answers struct {
	byProvider map[Provider][]int64
	unanswered []int64
}

// resolveAll looks each record's domain up, a few at a time, and returns the ids of the records by
// their answer. It fails only when ctx ends first (the job's timeout), and then records nothing.
func (m *Module) resolveAll(ctx context.Context, records []*ent.RecipientDomain) (answers, error) {
	providers := make([]Provider, len(records))
	answered := make([]bool, len(records))
	var g errgroup.Group
	g.SetLimit(lookupConcurrency)
	for i, r := range records {
		g.Go(func() error {
			providers[i], answered[i] = m.resolve(ctx, r.Domain)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return answers{}, err
	}
	if err := ctx.Err(); err != nil {
		return answers{}, fmt.Errorf("mailbox providers: look the domains up: %w", err)
	}
	out := answers{byProvider: map[Provider][]int64{}}
	for i, r := range records {
		if !answered[i] {
			out.unanswered = append(out.unanswered, r.ID)
			continue
		}
		out.byProvider[providers[i]] = append(out.byProvider[providers[i]], r.ID)
	}
	return out, nil
}

// resolve is the provider of domain, and false when its lookup got no answer. A domain part that
// is no domain name takes no mail: it is other.
func (m *Module) resolve(ctx context.Context, domain string) (Provider, bool) {
	name, ok := domainname.Normalize(domain)
	if !ok {
		return Other, true
	}
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	mx, err := m.lookup(ctx, name)
	switch {
	case err == nil:
		return Classify(mx), true
	case domainname.NotFound(err):
		return Other, true
	default:
		slog.WarnContext(ctx, "mailbox providers: a domain's MX lookup got no answer, tried again later", "domain", domain, "err", err)
		return "", false
	}
}

// record writes the answers at now: each answered record gets its provider, and every record its
// moment, so one that got no answer goes behind the others.
func (m *Module) record(ctx context.Context, a answers, now time.Time) error {
	for provider, ids := range a.byProvider {
		err := m.client.RecipientDomain.Update().Where(recipientdomain.IDIn(ids...)).
			SetProvider(provider).SetLookedUpAt(now).Exec(ctx)
		if err != nil {
			return fmt.Errorf("mailbox providers: record the answers: %w", err)
		}
	}
	if len(a.unanswered) == 0 {
		return nil
	}
	err := m.client.RecipientDomain.Update().Where(recipientdomain.IDIn(a.unanswered...)).
		SetLookedUpAt(now).Exec(ctx)
	if err != nil {
		return fmt.Errorf("mailbox providers: record the unanswered lookups: %w", err)
	}
	return nil
}
