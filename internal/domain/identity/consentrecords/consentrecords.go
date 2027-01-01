// Package consentrecords is the Consent records of the Users (ADR 0062): every decision a User made
// on a version of a Sign-up item's line, accepted, declined or withdrawn, or shown for a
// notice, with where it was made and the IP address and user agent it came from. Records are only
// ever added; the latest record of an item is the User's current answer.
//
// It answers a form's answers against the Sign-up items in effect (Module.Check over
// internal/domain/identity/signupitems, which gathers the items and calls consentanswers.Decide), writes the records in the transaction that makes the User or changes the
// answer (Module.Write), reads a User's current answers (Module.Current) and many Users' current consent
// to the operator's mailings (Module.Mailings, for the service feed of Users). The records belong to the
// User, not to a Workspace, so the package works on the raw *ent.Client (it is in the closed list
// of docs/architecture/workspace-scoping.md): the Consent record table and nothing else.
package consentrecords

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentrecord"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// latestFirst orders Consent records the latest first: records are only added, so the first of an
// item (or of a User) in that order is the current answer, which lo.UniqBy keeps.
var latestFirst = ent.Desc(consentrecord.FieldID)

// Consents is what a form's answers record, and where the form was answered, until the User they
// belong to is written.
type Consents struct {
	Source  consentdecision.Source
	Entries []consentanswers.Entry
}

// Module is the Consent records over the Instance's Sign-up items.
type Module struct {
	ent   *ent.Client
	bus   *events.Bus
	items *signupitems.Module
}

// New builds the module over the raw client, the bus, in whose transaction a change in account
// settings writes its record, and the Sign-up items.
func New(client *ent.Client, bus *events.Bus, items *signupitems.Module) *Module {
	return &Module{ent: client, bus: bus, items: items}
}

// Write adds the records of consents for the User in tx, the transaction that writes the User or
// its answer, with the client's address and user agent of the request in ctx (resolved as the
// rate limiter resolves them, internal/kernel/clientip).
func (m *Module) Write(ctx context.Context, tx *ent.Client, userID int64, consents Consents) error {
	if len(consents.Entries) == 0 {
		return nil
	}
	ip := lo.EmptyableToPtr(clientip.FromContext(ctx))
	userAgent := lo.EmptyableToPtr(clientip.UserAgentFromContext(ctx))
	builders := make([]*ent.ConsentRecordCreate, len(consents.Entries))
	for i, e := range consents.Entries {
		builders[i] = tx.ConsentRecord.Create().
			SetUserID(userID).
			SetVersionID(e.VersionID).
			SetDecision(e.Decision).
			SetSource(consents.Source).
			SetNillableIP(ip).
			SetNillableUserAgent(userAgent)
	}
	return tx.ConsentRecord.CreateBulk(builders...).Exec(ctx)
}

// Record is a User's current answer to one Sign-up item: its latest Consent record.
type Record struct {
	// Key is the item's key.
	Key string
	// VersionID, Version and Line are the version decided on: its id, its number and the words and
	// links the person saw.
	VersionID int64
	Version   int
	Line      string
	Decision  consentdecision.Decision
	Source    consentdecision.Source
	IP        string
	UserAgent string
	// DecidedAt is when the decision was made.
	DecidedAt time.Time
}

// Check answers a form against the Sign-up items in effect now (see consentanswers.Decide): the Consents it
// records, made at source, or the *validation.FieldsError that refuses it.
func (m *Module) Check(ctx context.Context, answers []consentanswers.Answer, source consentdecision.Source) (Consents, error) {
	return m.check(ctx, source, func([]consentanswers.Item) []consentanswers.Answer { return answers })
}

// CheckReplacing is Check for answers that replace ones the User's records already hold, given
// by somebody else or before the address was proven: an optional consent in effect the answers
// leave out is declined (consentanswers.DeclineUnanswered).
func (m *Module) CheckReplacing(ctx context.Context, answers []consentanswers.Answer, source consentdecision.Source) (Consents, error) {
	return m.check(ctx, source, func(inEffect []consentanswers.Item) []consentanswers.Answer {
		return consentanswers.DeclineUnanswered(inEffect, answers)
	})
}

// check decides the answers given makes of the Sign-up items in effect.
func (m *Module) check(ctx context.Context, source consentdecision.Source, given func([]consentanswers.Item) []consentanswers.Answer) (Consents, error) {
	inEffect, err := m.items.InEffect(ctx)
	if err != nil {
		return Consents{}, err
	}
	entries, err := consentanswers.Decide(inEffect, given(inEffect))
	if err != nil {
		return Consents{}, err
	}
	return Consents{Source: source, Entries: entries}, nil
}

// Asks reports whether any Sign-up item is in effect, so a form has something to ask
// (signupitems.Module.Asked).
func (m *Module) Asks(ctx context.Context) (bool, error) {
	return m.items.Asked(ctx)
}

// Current is the User's current answer to each Sign-up item they decided on, in the order of the
// sign-up form: the latest record of each item.
func (m *Module) Current(ctx context.Context, userID int64) ([]Record, error) {
	rows, err := m.ent.ConsentRecord.Query().
		Where(consentrecord.UserID(userID)).
		WithVersion(func(q *ent.SignupItemVersionQuery) { q.WithItem() }).
		Order(latestFirst).
		All(ctx)
	if err != nil {
		return nil, err
	}
	current := lo.UniqBy(rows, func(r *ent.ConsentRecord) int64 { return r.Edges.Version.ItemID })
	records := make([]Record, len(current))
	for i, r := range sortedByForm(current) {
		records[i] = recordOf(r)
	}
	return records, nil
}

// MailingAnswerIn is the User's current answer to the Sign-up item that stands for consent to the
// operator's mailings, read in tx, nil when they never answered it or no item stands for it.
func (m *Module) MailingAnswerIn(ctx context.Context, tx *ent.Client, userID int64) (*Record, error) {
	row, err := mailingAnswers(tx, userID).
		WithVersion(func(q *ent.SignupItemVersionQuery) { q.WithItem() }).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return new(recordOf(row)), nil
}

// mailingAnswers are the Users' records on the Sign-up item that stands for consent to the operator's
// mailings, the latest first.
func mailingAnswers(client *ent.Client, userIDs ...int64) *ent.ConsentRecordQuery {
	return client.ConsentRecord.Query().
		Where(
			consentrecord.UserIDIn(userIDs...),
			consentrecord.HasVersionWith(signupitemversion.HasItemWith(signupitem.MailingsConsent(true))),
		).
		Order(latestFirst)
}

// recordOf is the record of row, with its version and the version's item loaded.
func recordOf(r *ent.ConsentRecord) Record {
	return Record{
		Key:       r.Edges.Version.Edges.Item.Key,
		VersionID: r.VersionID, Version: r.Edges.Version.Number, Line: r.Edges.Version.Line,
		Decision: r.Decision, Source: r.Source, DecidedAt: r.CreatedAt,
		IP: lo.FromPtr(r.IP), UserAgent: lo.FromPtr(r.UserAgent),
	}
}

// Mailing is a User's current consent to the operator's mailings: their latest record on the
// Sign-up item that stands for it.
type Mailing struct {
	// Accepted reports whether that record is an acceptance: false when it is a decline or a
	// withdrawal.
	Accepted bool
	// DecidedAt is when the decision was made.
	DecidedAt time.Time
}

// Mailings is the current consent to the operator's mailings of each of the Users that has
// answered the item standing for it, by User id. A User who never answered it, and every User
// when no item stands for it, is absent: they have not consented. It reads the records through
// the module's raw client, for an Edition's feed of Users, which pages over
// many Users at once.
func (m *Module) Mailings(ctx context.Context, userIDs ...int64) (map[int64]Mailing, error) {
	rows, err := mailingAnswers(m.ent, userIDs...).All(ctx)
	if err != nil {
		return nil, err
	}
	latest := lo.UniqBy(rows, func(r *ent.ConsentRecord) int64 { return r.UserID })
	mailings := make(map[int64]Mailing, len(latest))
	for _, r := range latest {
		mailings[r.UserID] = Mailing{Accepted: r.Decision == consentdecision.Accepted, DecidedAt: r.CreatedAt}
	}
	return mailings, nil
}

// sortedByForm orders records by their item's place in the sign-up form.
func sortedByForm(rows []*ent.ConsentRecord) []*ent.ConsentRecord {
	slices.SortFunc(rows, func(a, b *ent.ConsentRecord) int {
		ia, ib := a.Edges.Version.Edges.Item, b.Edges.Version.Edges.Item
		return cmp.Or(cmp.Compare(ia.Position, ib.Position), cmp.Compare(ia.ID, ib.ID))
	})
	return rows
}
