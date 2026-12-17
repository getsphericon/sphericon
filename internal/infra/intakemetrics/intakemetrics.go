// Package intakemetrics counts the intake where each fact happens (ADR 0260): the Events and
// Identify calls read off a call, stored and refused, and the writes of Contacts. The counters are
// OpenTelemetry's, on the global meter provider (a no-op when telemetry is disabled):
//
//	ingest.events.received  {event}    channel, platform
//	ingest.events.written   {event}    channel, platform
//	ingest.refusals         {event}    channel, platform, reason
//	contacts.writes         {contact}  op, origin
//
// No label names a Workspace, an Event source or a Contact (ADR 0018): the labels are the closed
// enums declared here, so the series stay bounded however many customers an Instance has. The
// entry an Event came through (channel and platform) travels in the context (WithEntry), set by the
// module that owns the entry, so the code that stores an Event counts it without knowing the entry.
// A repeat of a client event id is a no-op and counts neither as written nor as refused, nor
// does a call an Event source's entry deliberately leaves unrecorded, so received can exceed
// written and refused together.
//
// What is stored or written is counted once its transaction committed (WrittenIn, ContactWriteIn),
// so a rollback leaves no count. A tag change is no Contact write: a Tag on a Contact is an edge
// to the Tag, not a field of the Contact (the writes below are of the Contact's own fields), and
// the edit that sets a Contact's tags with its fields is counted as the update it is.
package intakemetrics

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

const otelScope = "github.com/getsphericon/sphericon/internal/infra/intakemetrics"

// Channel is the way an Event or Identify comes in.
type Channel string

const (
	// ChannelSource is an Event source (ADR 0236).
	ChannelSource Channel = "source"
	// ChannelAPI is the external API.
	ChannelAPI Channel = "api"
	// ChannelTracker is the first-party tracker.
	ChannelTracker Channel = "tracker"
)

// Channels is every channel.
var Channels = closedset.Order[Channel]{ChannelSource: 0, ChannelAPI: 1, ChannelTracker: 2}

// Platform is the platform of the Event source an Event came through, or PlatformNone on the other
// channels. The others are the Event source platforms (ent's eventsource.Platform), which a test
// holds to this list: this package reads no table of a module (entityaccess, rule 5), so it keeps
// the words of the schema's enums itself.
type Platform string

const (
	PlatformNone        Platform = "none"
	PlatformSegment     Platform = "segment"
	PlatformRudderstack Platform = "rudderstack"
)

// Platforms is every platform label.
var Platforms = closedset.Order[Platform]{PlatformNone: 0, PlatformSegment: 1, PlatformRudderstack: 2}

// Reason is why an Event or Identify was refused.
type Reason string

const (
	// ReasonReservedAction: the Event claims an action reserved for the system.
	ReasonReservedAction Reason = "reserved_action"
	// ReasonRejected: the platform refuses the Event itself (no action, a time outside the live
	// window, a backfill without a time, an order Event that conflicts).
	ReasonRejected Reason = "rejected"
	// ReasonInvalid: the call or its fields are outside the contract's bounds or shape.
	ReasonInvalid Reason = "invalid"
	// ReasonFailed: the Instance failed to store it, which is no fault of the call.
	ReasonFailed Reason = "failed"
)

// Reasons is every refusal reason.
var Reasons = closedset.Order[Reason]{ReasonReservedAction: 0, ReasonRejected: 1, ReasonInvalid: 2, ReasonFailed: 3}

// Op is what was done to a Contact.
type Op string

const (
	OpCreated Op = "created"
	OpUpdated Op = "updated"
	OpMerged  Op = "merged"
	OpErased  Op = "erased"
)

// Ops is every operation.
var Ops = closedset.Order[Op]{OpCreated: 0, OpUpdated: 1, OpMerged: 2, OpErased: 3}

// Origin is the door a Contact write came through: the Contact sources of the schema (ent's
// contact.Source), which a test holds to this list.
type Origin string

const (
	OriginManual      Origin = "manual"
	OriginAPI         Origin = "api"
	OriginTracker     Origin = "tracker"
	OriginImport      Origin = "import"
	OriginInstance    Origin = "instance"
	OriginEventSource Origin = "event_source"
	OriginOnsiteForm  Origin = "onsite_form"
)

// Origins is every origin.
var Origins = closedset.Order[Origin]{
	OriginManual: 0, OriginAPI: 1, OriginTracker: 2, OriginImport: 3, OriginInstance: 4, OriginEventSource: 5, OriginOnsiteForm: 6,
}

// Entry is the channel an Event came in at and, for an Event source, the platform of the source.
type Entry struct {
	Channel  Channel
	Platform Platform
}

// SourceEntry is the entry of an Event source of the platform.
func SourceEntry(platform Platform) Entry {
	return Entry{Channel: ChannelSource, Platform: platform}
}

// APIEntry is the entry of the external API.
var APIEntry = Entry{Channel: ChannelAPI, Platform: PlatformNone}

// TrackerEntry is the entry of the first-party tracker.
var TrackerEntry = Entry{Channel: ChannelTracker, Platform: PlatformNone}

// Entries is every valid entry: each platform's Event source, the API and the tracker.
func Entries() []Entry {
	entries := make([]Entry, 0, len(Platforms)+1)
	entries = append(entries, APIEntry, TrackerEntry)
	for _, p := range Platforms.Members() {
		if p != PlatformNone {
			entries = append(entries, SourceEntry(p))
		}
	}
	return entries
}

func (e Entry) attrs() []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("channel", string(e.Channel)), attribute.String("platform", string(e.Platform))}
}

type entryKey struct{}

// WithEntry is ctx marked as the entry the Events counted under it came through. The Events of a
// context without one are none of the intake's (the Instance's own, a job's) and count nothing.
func WithEntry(ctx context.Context, e Entry) context.Context {
	return context.WithValue(ctx, entryKey{}, e)
}

func entryOf(ctx context.Context) (Entry, bool) {
	e, ok := ctx.Value(entryKey{}).(Entry)
	return e, ok
}

// series is a counter: created on the global meter provider when it is used, as the provider may
// be installed after the package is loaded.
type series struct{ name, unit, description string }

var (
	received = series{"ingest.events.received", "{event}", "Events and Identify calls read off a call, before any check, by channel and platform."}
	written  = series{"ingest.events.written", "{event}", "Events and Identify calls stored (a Backfill included), by channel and platform."}
	refusals = series{"ingest.refusals", "{event}", "Events and Identify calls refused, by channel, platform and reason."}
	writes   = series{"contacts.writes", "{contact}", "Contacts created, updated, merged or erased, by operation and origin."}
)

// add adds n to the counter under attrs.
func (s series) add(ctx context.Context, n int64, attrs []attribute.KeyValue) {
	c, err := otel.Meter(otelScope).Int64Counter(s.name, metric.WithUnit(s.unit), metric.WithDescription(s.description))
	if err != nil {
		otel.Handle(err)
		return
	}
	c.Add(ctx, n, metric.WithAttributes(attrs...))
}

func refusalAttrs(e Entry, reason Reason) []attribute.KeyValue {
	return append(e.attrs(), attribute.String("reason", string(reason)))
}

func writeAttrs(op Op, origin Origin) []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("op", string(op)), attribute.String("origin", string(origin))}
}

// Received counts n Events or Identify calls read off a call through the entry ctx carries.
func Received(ctx context.Context, n int) {
	if e, ok := entryOf(ctx); ok && n > 0 {
		received.add(ctx, int64(n), e.attrs())
	}
}

// Refused counts n Events or Identify calls refused for reason through the entry ctx carries.
func Refused(ctx context.Context, n int, reason Reason) {
	if e, ok := entryOf(ctx); ok && n > 0 {
		refusals.add(ctx, int64(n), refusalAttrs(e, reason))
	}
}

// WrittenIn counts one Event or Identify call stored through the entry ctx carries, once the
// transaction in is bound to has committed.
func WrittenIn(ctx context.Context, in db.InTx) {
	if e, ok := entryOf(ctx); ok {
		db.AfterCommit(in, func() { written.add(ctx, 1, e.attrs()) })
	}
}

// ContactWriteIn counts one operation on a Contact that came through origin, once the transaction
// in is bound to has committed.
func ContactWriteIn(ctx context.Context, in db.InTx, op Op, origin Origin) {
	ContactWritesIn(ctx, in, 1, op, origin)
}

// ContactWritesIn counts n operations on Contacts, as ContactWriteIn counts one.
func ContactWritesIn(ctx context.Context, in db.InTx, n int, op Op, origin Origin) {
	if n > 0 {
		db.AfterCommit(in, func() { writes.add(ctx, int64(n), writeAttrs(op, origin)) })
	}
}

// Register makes every series of the four counters report 0 from the start, so an Instance that has
// received nothing reports zeros rather than no series, and an alarm tells a quiet Instance from a
// broken exporter. Call it once the meter provider is installed.
func Register(ctx context.Context) {
	for _, e := range Entries() {
		received.add(ctx, 0, e.attrs())
		written.add(ctx, 0, e.attrs())
		for _, reason := range Reasons.Members() {
			refusals.add(ctx, 0, refusalAttrs(e, reason))
		}
	}
	for _, op := range Ops.Members() {
		for _, origin := range Origins.Members() {
			writes.add(ctx, 0, writeAttrs(op, origin))
		}
	}
}
