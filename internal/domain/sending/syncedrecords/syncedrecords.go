// Package syncedrecords applies the records a page of an Import stream brought.
package syncedrecords

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// ErrRejected marks a page whose records the app could not take.
var ErrRejected = errors.New("syncedrecords: the records of a page were not applied")

// Module applies the records an Import stream reads (GLOSSARY "Data sync"): a store's customers and
// orders, and the Events a service kept. It has no table: contacts, the Event recording and the stops
// keep what the records say.
type Module struct {
	people    *contacts.Intake
	recording *eventrecording.Module
	stops     *channelstop.Module
	// subscribers keeps whom the services say are subscribed (ADR 0428).
	subscribers *connectionsubscribers.Module
	now         func() time.Time
}

func New(people *contacts.Intake, recording *eventrecording.Module, stops *channelstop.Module, subscribers *connectionsubscribers.Module, now func() time.Time) *Module {
	return &Module{people: people, recording: recording, stops: stops, subscribers: subscribers, now: now}
}

// Source is the stream the records of a page come from, and what of them is taken.
type Source struct {
	// ConnectionID is the Connection the stream is read through.
	ConnectionID int64
	Provider     providers.ID
	// Account is the stable account at the Provider, which qualifies the ids of its records.
	Account  string
	StreamID string
	Reader   v1.ImportReader
	Settings importstream.Settings
	// LiveSince is from when an order or an Event is live, nil when all of them are history (ADR 0044):
	// in an import, but of a stream of Events that is reconciled after it (ADR 0399).
	LiveSince *time.Time
	// Deals reads, in the transaction that applies a page, whether the won deals of the account are Orders.
	Deals func(ctx context.Context, ts *scoped.Scoped) (*eventrecording.DealOrders, error)
}

// Applied is what the records of a page came to: the run's counts, and the last record skipped, nil
// when all were taken.
type Applied struct {
	importstream.Progress

	LastSkipped *SkippedRecord
}

// SkippedRecord is a record of the service a run skipped: its id there, empty when it has none, and why.
type SkippedRecord struct {
	ID     string
	Reason syncrun.SkipReason
}

// Apply applies a page's records in the transaction that saves its position, and adds to applied.
type Apply func(ctx context.Context, ts *scoped.Scoped, applied *Applied) error

// Prepare does what applying the page needs done before its transaction. A record the app
// refuses, or the adapter could not return, is skipped and counted, and the rest of the page is applied; any other error fails the page.
func (m *Module) Prepare(ctx context.Context, source Source, page *v1.ReadImportPageResponse) (Apply, error) {
	switch source.Reader {
	case v1.ImportReader_IMPORT_READER_CUSTOMERS:
		return m.prepareCustomers(ctx, source, page)
	case v1.ImportReader_IMPORT_READER_ORDERS:
		return m.applyOrders(source, page), nil
	case v1.ImportReader_IMPORT_READER_EVENTS, v1.ImportReader_IMPORT_READER_UNSPECIFIED:
	}
	return m.prepareEvents(ctx, source, page)
}

func (m *Module) applyOrders(source Source, page *v1.ReadImportPageResponse) Apply {
	origin := orderorigin.Origin{System: string(source.Provider), Store: source.Account}
	return func(ctx context.Context, ts *scoped.Scoped, applied *Applied) error {
		for _, operation := range page.GetOperations() {
			if record := operation.GetSkipped(); record != nil {
				applied.skip(record)
				continue
			}
			order := operation.GetEvent().GetOrder()
			if order == nil {
				return ErrRejected
			}
			err := ts.Savepoint(ctx, func() error {
				_, err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
					Origin: origin, Order: order, Historical: source.LiveSince == nil, LiveSince: source.LiveSince,
					Delivery: eventrecording.BusinessEvent{Operation: operation.GetEvent(), ReceivedAt: m.now()},
				})
				if errors.Is(err, orders.ErrConflictingFact) {
					// A read does not stop at a Conflict: what the store says of the purchase is stated by a later
					// report as a correction (ADR 0386), and a webhook's Conflict is settled by a Member.
					return nil
				}
				return err
			})
			switch {
			case err == nil:
				applied.Processed++
			case eventrecording.Refuses(err):
				applied.refuse(order.GetExternalId(), err)
			default:
				return err
			}
		}
		return nil
	}
}

// prepareEvents reads what the page's Events need read before their transaction. An Identify describes
// the person of the Track after it that has its message id, and is no record of its own.
func (m *Module) prepareEvents(ctx context.Context, source Source, page *v1.ReadImportPageResponse) (Apply, error) {
	namespace := fmt.Sprintf("history:%s:%s:%s", url.QueryEscape(string(source.Provider)), url.QueryEscape(source.Account), source.StreamID)
	var (
		items    []eventrecording.SyncedEvent
		identify *v1.EventSourceResult
	)
	for _, operation := range page.GetOperations() {
		if operation.GetSkipped() != nil {
			continue
		}
		event := operation.GetEvent()
		if event == nil {
			return nil, ErrRejected
		}
		if event.GetIdentify() != nil {
			identify = event
			continue
		}
		item := eventrecording.SyncedEvent{Track: event, Namespace: namespace, LiveSince: source.LiveSince}
		if identify.GetMessageId() == event.GetMessageId() {
			item.Identify = identify
		}
		items = append(items, item)
	}
	record := m.recording.PrepareSyncedEvents(ctx, items)
	return func(ctx context.Context, ts *scoped.Scoped, applied *Applied) error {
		// next is the item of the next Track: the page's records in their order, so that the last one
		// skipped is the page's last.
		next := 0
		deals, err := source.Deals(ctx, ts)
		if err != nil {
			return err
		}
		for i := range items {
			items[i].Deals = deals
		}
		if err := m.recording.LockDealsIn(ctx, ts, items); err != nil {
			return err
		}
		for _, operation := range page.GetOperations() {
			if skipped := operation.GetSkipped(); skipped != nil {
				applied.skip(skipped)
				continue
			}
			if operation.GetEvent().GetIdentify() != nil {
				continue
			}
			item := items[next]
			next++
			recorded := false
			err := ts.Savepoint(ctx, func() (err error) {
				recorded, err = record(ctx, ts, item)
				return err
			})
			if err != nil && !eventrecording.Refuses(err) {
				return err
			}
			changed, dealErr := m.recording.RecordSyncedDeal(ctx, ts, item)
			if dealErr != nil && !eventrecording.Refuses(dealErr) {
				return dealErr
			}
			switch refused := cmp.Or(dealErr, err); {
			case refused != nil:
				applied.refuse(item.Track.GetMessageId(), refused)
			case recorded || changed:
				applied.Created++
			default:
				applied.Skipped++
			}
		}
		return nil
	}, nil
}

// refuse counts the record of id, which the app refused with err, as skipped.
func (p *Applied) refuse(id string, err error) { p.countSkipped(id, skipReason(err)) }

// skip counts a record the adapter could not return as skipped.
func (p *Applied) skip(record *v1.SkippedRecord) {
	reason := syncrun.RecordUnreadable
	switch record.GetReason() {
	case v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE:
		reason = syncrun.RecordUnsupported
	case v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID, v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNSPECIFIED:
	}
	p.countSkipped(record.GetExternalId(), reason)
}

// countSkipped counts the record of id as skipped and keeps it as the last one.
func (p *Applied) countSkipped(id string, reason syncrun.SkipReason) {
	p.Skipped++
	p.LastSkipped = &SkippedRecord{ID: id, Reason: reason}
}

// skipReason names what of a record was refused by the app's own closed set: the text of a refusal
// may carry a value of the record.
func skipReason(err error) syncrun.SkipReason {
	if errors.Is(err, orders.ErrConflictingFact) {
		return syncrun.OrderConflict
	}
	field := ""
	if form, ok := errors.AsType[*validation.FieldsError](err); ok && len(form.Fields) != 0 {
		field = form.Fields[0].Name
	} else if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
		field = refusal.Field()
	}
	switch field {
	case fieldname.Email:
		return syncrun.EmailInvalid
	case fieldname.Phone:
		return syncrun.PhoneInvalid
	}
	return syncrun.DataInvalid
}
