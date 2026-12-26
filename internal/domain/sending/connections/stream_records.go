package connections

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// recordsSource is the stream the records of a page come from, and what of them is taken.
type recordsSource struct {
	target   ImportTarget
	reader   v1.ImportReader
	account  AccountBinding
	settings importstream.Settings
	// liveSince is from when an order or an Event is live, in a reconciliation; nil in an import, where
	// all of them are history (ADR 0044).
	liveSince *time.Time
}

// appliedPage is what the records of a page came to: the run's counts, and the last record skipped,
// nil when all were taken.
type appliedPage struct {
	importstream.Progress

	lastSkipped *SkippedRecord
}

// SkippedRecord is a record of the service a run skipped: its id there, empty when it has none, and why.
type SkippedRecord struct {
	ID     string
	Reason syncrun.SkipReason
}

// applyRecords applies a page's records in the transaction that saves its position.
type applyRecords func(ctx context.Context, ts *ent.Scoped, applied *appliedPage) error

// prepareRecords does what applying the page needs done before its transaction. A record the app
// refuses, or the adapter could not return, is skipped and counted, and the rest of the page is applied; any other error fails the page.
func (m *Module) prepareRecords(ctx context.Context, source recordsSource, page *v1.ReadImportPageResponse) (applyRecords, error) {
	switch source.reader {
	case v1.ImportReader_IMPORT_READER_CUSTOMERS:
		return m.prepareCustomers(ctx, source, page)
	case v1.ImportReader_IMPORT_READER_ORDERS:
		return m.applyOrders(source, page), nil
	case v1.ImportReader_IMPORT_READER_EVENTS, v1.ImportReader_IMPORT_READER_UNSPECIFIED:
	}
	return m.applyEvents(source, page), nil
}

func (m *Module) applyOrders(source recordsSource, page *v1.ReadImportPageResponse) applyRecords {
	origin := orderorigin.Origin{System: string(source.account.ProviderID), Store: source.account.AccountID}
	return func(ctx context.Context, ts *ent.Scoped, applied *appliedPage) error {
		for _, operation := range page.GetOperations() {
			if record := operation.GetSkipped(); record != nil {
				applied.skip(record)
				continue
			}
			order := operation.GetEvent().GetOrder()
			if order == nil {
				return errRecordsRejected
			}
			err := ts.Savepoint(ctx, func() error {
				_, err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
					Origin: origin, Order: order, Historical: source.liveSince == nil, LiveSince: source.liveSince,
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
			case refusesRecord(err):
				applied.refuse(order.GetExternalId(), err)
			default:
				return err
			}
		}
		return nil
	}
}

func (m *Module) applyEvents(source recordsSource, page *v1.ReadImportPageResponse) applyRecords {
	namespace := fmt.Sprintf("history:%s:%s:%s", url.QueryEscape(string(source.account.ProviderID)), url.QueryEscape(source.account.AccountID), source.target.StreamID)
	return func(ctx context.Context, ts *ent.Scoped, applied *appliedPage) error {
		// An Identify describes the person of the Track after it that has its message id.
		var identify *v1.EventSourceResult
		for _, operation := range page.GetOperations() {
			if record := operation.GetSkipped(); record != nil {
				applied.skip(record)
				continue
			}
			event := operation.GetEvent()
			if event == nil {
				return errRecordsRejected
			}
			if event.GetIdentify() != nil {
				identify = event
				continue
			}
			synced := eventrecording.SyncedEvent{Track: event, Namespace: namespace, LiveSince: source.liveSince}
			if identify.GetMessageId() == event.GetMessageId() {
				synced.Identify = identify
			}
			recorded := false
			err := ts.Savepoint(ctx, func() (err error) {
				recorded, err = m.recording.RecordSyncedEventIn(ctx, ts, synced)
				return err
			})
			switch {
			case err == nil && recorded:
				applied.Created++
			case err == nil:
				applied.Skipped++
			case refusesRecord(err):
				applied.refuse(event.GetMessageId(), err)
			default:
				return err
			}
		}
		return nil
	}
}

// refuse counts the record of id, which the app refused with err, as skipped.
func (p *appliedPage) refuse(id string, err error) { p.countSkipped(id, skipReason(err)) }

// skip counts a record the adapter could not return as skipped.
func (p *appliedPage) skip(record *v1.SkippedRecord) {
	reason := syncrun.RecordUnreadable
	switch record.GetReason() {
	case v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNREPRESENTABLE:
		reason = syncrun.RecordUnsupported
	case v1.SkippedRecordReason_SKIPPED_RECORD_REASON_INVALID, v1.SkippedRecordReason_SKIPPED_RECORD_REASON_UNSPECIFIED:
	}
	p.countSkipped(record.GetExternalId(), reason)
}

// countSkipped counts the record of id as skipped and keeps it as the last one.
func (p *appliedPage) countSkipped(id string, reason syncrun.SkipReason) {
	p.Skipped++
	p.lastSkipped = &SkippedRecord{ID: id, Reason: reason}
}

// refusesRecord tells whether err says the record itself cannot be taken, as another read of it would
// be told again.
func refusesRecord(err error) bool {
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindUnavailable {
		return false
	}
	return errors.Is(err, events.ErrRejected) || validation.IsRefusal(err)
}

// skipReason names what of a record was refused by the app's own closed set: the text of a refusal
// may carry a value of the record.
func skipReason(err error) syncrun.SkipReason {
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
