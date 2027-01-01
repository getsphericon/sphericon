// Package dataexport is the subject-access Data export of one Contact
// (GDPR Art. 15/20, ADR 0021): a streamed JSON document holding the Contact, its
// Tags, Visitors, all Events, the Unsubscribe/Suppression/Confirmation rows for
// its Destinations and the OutboundMessage / BroadcastRecipient delivery
// metadata. Rendered message bodies are never part of it (no entity read here
// carries one). Each row is projected onto the contract's typed
// ContactExportDocument members by a Mapper, never encoded as the stored entity.
// The document is yielded in chunks, a row at a time, and large collections are read
// in keyset pages, so it is never buffered whole: the HTTP driver streams the chunks
// (ADR 0111).
package dataexport

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourceposition"
)

// pageSize bounds how many rows of a large collection are held at once.
const pageSize = 500

// ErrNotFound means no Contact in the Workspace matches the identifier.
var ErrNotFound = validation.NotFound("contactexport: contact not found", i18n.ErrorsContactNotFound)

// ErrIdentifier means the request named neither or both of id and email.
var ErrIdentifier = validation.Refuse("contactexport: exactly one of id or email is required", i18n.ErrorsContactExportIdentifier)

// Download is the Data export of one Contact: the name to save it under and its chunks.
type Download struct {
	Filename string
	// Chunks yields the export as the chunks of one JSON object, in order, and ends with the
	// error that stopped it, if any. They are read as they are asked for, with the context of
	// the request that asks.
	Chunks iter.Seq2[[]byte, error]
}

// Exporter makes the Data export of a Contact, each row projected by its Mapper: one per surface,
// as each surface has the contract's members of its own.
type Exporter struct {
	mapper Mapper
	bus    *events.Bus
}

// New builds the exporter over the surface's Mapper and the bus its Audit entry is recorded on.
func New(m Mapper, bus *events.Bus) *Exporter { return &Exporter{mapper: m, bus: bus} }

// OpenInput names the Contact to export by exactly one of its id or its email; the other is nil.
type OpenInput struct {
	ID    *int64
	Email *string
}

// Open is the Data export of the Contact in.ID or in.Email names, inside the Workspace of s:
// another Workspace's Contact is not found. Its two refusals (ErrIdentifier,
// ErrNotFound) come before any chunk and answer alike on both surfaces. The export is recorded as
// a `contact.export` Audit entry of the scope's actor, naming the Contact, before any chunk too
// (ADR 0022, ADR 0138). The Contact and every member are read through s, so nothing outside the
// Workspace can appear.
func (e *Exporter) Open(ctx context.Context, s *scoped.Scoped, in OpenInput) (Download, error) {
	c, err := find(ctx, s, in.ID, in.Email)
	if err != nil {
		return Download{}, err
	}
	err = e.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return e.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(),
			Actor:       ts.Actor(),
			Action:      auditaction.ContactExport,
			TargetType:  contact.Label,
			TargetID:    strconv.FormatInt(c.ID, 10),
		})
	})
	if err != nil {
		return Download{}, err
	}
	return Download{Filename: filename(c), Chunks: chunks(ctx, s, e.mapper, c)}, nil
}

// find resolves the Contact to export.
func find(ctx context.Context, s *scoped.Scoped, id *int64, email *string) (*ent.Contact, error) {
	if (id == nil) == (email == nil) {
		return nil, ErrIdentifier
	}
	q := s.Contact().Query()
	if id != nil {
		q = q.Where(contact.ID(*id))
	} else {
		// Either form of the address finds its Contact; one that is no address finds none.
		address, err := emailaddress.Parse(*email)
		if err != nil {
			return nil, ErrNotFound
		}
		q = q.Where(contact.Email(address))
	}
	c, err := q.Only(ctx)
	return c, db.NotFoundAs(err, ErrNotFound)
}

// chunks yields the export of c.
func chunks(ctx context.Context, s *scoped.Scoped, m Mapper, c *ent.Contact) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		err := export(ctx, s, m, &streamWriter{yield: yield}, c)
		if err != nil && !errors.Is(err, errStopped) {
			yield(nil, err)
		}
	}
}

func export(ctx context.Context, s *scoped.Scoped, m Mapper, sw *streamWriter, c *ent.Contact) error {
	visitors, err := s.Visitor().Query().Where(visitor.ContactID(c.ID)).WithEventSource().Order(ent.Asc(visitor.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	tags, err := s.Tag().Query().Where(tag.HasContactsWith(contact.ID(c.ID))).Order(ent.Asc(tag.FieldID)).All(ctx)
	if err != nil {
		return err
	}

	sources, err := s.ContactSource().Query().Where(contactsource.ContactID(c.ID)).All(ctx)
	if err != nil {
		return err
	}

	// The Contact's Destinations (ADR 0001, 0075): its email address and its phone. Rows are
	// matched by Destination as well as by contact_id, so a transactional send to the address
	// that never had a Contact is included, and so is the consent of its number. The phone's hash
	// is one of its Destinations too: an opt-out or a Suppression an Erasure keyed by it (an
	// earlier person with the number) refuses this Contact's texts.
	var destinations []string
	if c.Email != nil {
		destinations = append(destinations, c.Email.String())
	}
	if c.Phone != nil {
		destinations = append(destinations, destkey.Keys(channels.SMS, *c.Phone)...)
	}
	// An Event of a Visitor is matched by its id and its Event source together (events.VisitorRef),
	// and only while it names no Contact: one that does is that Contact's.
	eventMatches := []predicate.Event{event.ContactID(c.ID)}
	for _, v := range visitors {
		eventMatches = append(eventMatches, events.VisitorRef{EventSourceID: v.EventSourceID, VisitorID: v.VisitorID}.AnonymousEventMatch())
	}

	unsubscribes, err := s.Unsubscribe().Query().
		Where(unsubscribe.Or(unsubscribe.ContactID(c.ID), unsubscribe.DestinationIn(destinations...))).
		Order(ent.Asc(unsubscribe.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	suppressions, err := s.Suppression().Query().
		Where(suppression.Or(suppression.ContactID(c.ID), suppression.DestinationIn(destinations...))).
		Order(ent.Asc(suppression.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	confirmations, err := s.Confirmation().Query().
		Where(confirmation.Or(confirmation.ContactID(c.ID), confirmation.DestinationIn(destinations...))).
		Order(ent.Asc(confirmation.FieldID)).All(ctx)
	if err != nil {
		return err
	}

	whatsappKeys, err := s.WhatsAppUserKey().Query().
		Where(whatsappuserkey.Or(whatsappuserkey.DestinationIn(destinations...), whatsappuserkey.ContactID(c.ID))).
		Order(ent.Asc(whatsappuserkey.FieldID)).All(ctx)
	if err != nil {
		return err
	}

	// The keys below are the members of the contract's ContactExportDocument.
	sw.raw(`{"contact":`)
	sw.value(m.Contact(c))
	sw.raw(`,"tags":`)
	writeList(sw, tags, m.Tag)
	sw.raw(`,"firstSource":`)
	writeSource(sw, m, sources, sourceposition.First)
	sw.raw(`,"lastSource":`)
	writeSource(sw, m, sources, sourceposition.Last)
	sw.raw(`,"visitors":`)
	writeList(sw, visitors, m.Visitor)
	sw.raw(`,"unsubscribes":`)
	writeList(sw, unsubscribes, m.Unsubscribe)
	sw.raw(`,"suppressions":`)
	writeList(sw, suppressions, m.Suppression)
	sw.raw(`,"confirmations":`)
	writeList(sw, confirmations, m.Confirmation)
	sw.raw(`,"whatsappUserIds":`)
	writeList(sw, whatsappKeys, m.WhatsAppUserKey)

	// Events are matched by contact_id and, of those that name no Contact, by the Contact's
	// Visitors (ADR 0021), each with its Event source.
	sw.raw(`,"events":`)
	err = streamPages(sw, func(after int64) ([]*ent.Event, error) {
		return s.Event().Query().
			Where(event.Or(eventMatches...), event.IDGT(after)).
			WithEventSource().Order(ent.Asc(event.FieldID)).Limit(pageSize).All(ctx)
	}, func(e *ent.Event) int64 { return e.ID }, m.Event)
	if err != nil {
		return err
	}

	sw.raw(`,"outboundMessages":`)
	err = streamPages(sw, func(after int64) ([]*ent.OutboundMessage, error) {
		return s.OutboundMessage().Query().
			Where(outboundmessage.Or(outboundmessage.ContactID(c.ID), outboundmessage.DestinationIn(destinations...)), outboundmessage.IDGT(after)).
			Order(ent.Asc(outboundmessage.FieldID)).Limit(pageSize).All(ctx)
	}, func(o *ent.OutboundMessage) int64 { return o.ID }, m.OutboundMessage)
	if err != nil {
		return err
	}

	sw.raw(`,"broadcastRecipients":`)
	err = streamPages(sw, func(after int64) ([]*ent.BroadcastRecipient, error) {
		return s.BroadcastRecipient().Query().
			Where(broadcastrecipient.Or(
				broadcastrecipient.ContactID(c.ID),
				broadcastrecipient.And(broadcastrecipient.ContactIDIsNil(), broadcastrecipient.HasOutboundMessagesWith(outboundmessage.ContactID(c.ID))),
			), broadcastrecipient.IDGT(after)).
			Order(ent.Asc(broadcastrecipient.FieldID)).Limit(pageSize).All(ctx)
	}, func(r *ent.BroadcastRecipient) int64 { return r.ID }, m.BroadcastRecipient)
	if err != nil {
		return err
	}
	sw.raw(`}`)
	return sw.err
}

// filename is the suggested download name of c's export.
func filename(c *ent.Contact) string {
	return "contact-" + strconv.FormatInt(c.ID, 10) + "-export.json"
}

// writeSource writes the Source at the position p, null when it is unknown.
func writeSource(sw *streamWriter, m Mapper, sources []*ent.ContactSource, p sourceposition.Position) {
	source, found := lo.Find(sources, func(r *ent.ContactSource) bool { return r.Position == p })
	if !found {
		sw.raw("null")
		return
	}
	sw.value(m.Source(source))
}

// Mapper projects stored rows onto the members of the surface's generated
// ContactExportDocument. Each surface (site, external) generates its own copy of
// those types from the shared TypeSpec model, so a Mapper hands back each member as
// a json.Marshaler and the document is assembled here without knowing which
// surface it serves. Stored rows are never encoded directly: the contract, not
// the ent JSON tags, decides what a person sees.
type Mapper interface {
	Contact(row *ent.Contact) json.Marshaler
	Tag(row *ent.Tag) json.Marshaler
	Source(row *ent.ContactSource) json.Marshaler
	Visitor(row *ent.Visitor) json.Marshaler
	Event(row *ent.Event) json.Marshaler
	Unsubscribe(row *ent.Unsubscribe) json.Marshaler
	Suppression(row *ent.Suppression) json.Marshaler
	Confirmation(row *ent.Confirmation) json.Marshaler
	WhatsAppUserKey(row *ent.WhatsAppUserKey) json.Marshaler
	OutboundMessage(row *ent.OutboundMessage) json.Marshaler
	BroadcastRecipient(row *ent.BroadcastRecipient) json.Marshaler
}

// streamPages writes a JSON array whose elements are read page by page, ordered
// by ascending id, so at most one page is in memory.
func streamPages[T any](sw *streamWriter, page func(after int64) ([]T, error), id func(T) int64, project func(T) json.Marshaler) error {
	sw.raw(`[`)
	var after int64
	first := true
	for sw.err == nil {
		rows, err := page(after)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if !first {
				sw.raw(`,`)
			}
			first = false
			sw.value(project(r))
			after = id(r)
		}
		if len(rows) < pageSize {
			break
		}
	}
	sw.raw(`]`)
	return sw.err
}

// errStopped: the reader of the export stopped asking for chunks.
var errStopped = errors.New("dataexport: the reader stopped")

// streamWriter yields the document's chunks and remembers the first encode error, or
// that the reader stopped, so the document code stays linear.
type streamWriter struct {
	yield func([]byte, error) bool
	err   error
}

func (s *streamWriter) emit(chunk []byte) {
	if !s.yield(chunk, nil) {
		s.err = errStopped
	}
}

func (s *streamWriter) raw(text string) {
	if s.err == nil {
		s.emit([]byte(text))
	}
}

// writeList writes rows as a JSON array; no rows is [], never null.
func writeList[T any](sw *streamWriter, rows []T, project func(T) json.Marshaler) {
	sw.raw(`[`)
	for i, r := range rows {
		if i > 0 {
			sw.raw(`,`)
		}
		sw.value(project(r))
	}
	sw.raw(`]`)
}

func (s *streamWriter) value(v json.Marshaler) {
	if s.err != nil {
		return
	}
	b, err := v.MarshalJSON()
	if err != nil {
		s.err = err
		return
	}
	s.emit(b)
}
