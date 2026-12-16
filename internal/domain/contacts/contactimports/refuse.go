package contactimports

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// refuse records the refusals a row brings, after the intake wrote it or refused it: a refusal
// narrows consent, so it is recorded whatever became of the row, a Contact the Workspace has left
// as it is included (ADR 0138). Each is recorded as the Member who runs the import, unaudited
// as the intake's rows are, under the job's history mark, which holds back its Events as triggers
// and nothing of its effects. A Telegram refusal is recorded at the Bindings of the Contact the
// row wrote, and reported as having no Destination when it has none or the intake refused it. A refusal a writer refuses is reported; any other
// error ends the job.
func (b batchRun) refuse(ctx context.Context, t *tally, r readRecord, item batch.Item[contacts.Result], users map[int64][]string) ([]csvimport.Issue, error) {
	if len(r.read.refusals) == 0 {
		return nil, nil
	}
	ctx = events.WithCause(ctx, b.cause)
	s := events.Unaudited(b.member)
	var notRecorded []csvimport.Issue
	for _, f := range r.read.refusals {
		destinations := []string{f.destination}
		contactID := int64(0)
		if item.Err == nil && item.Value.Contact != nil {
			contactID = item.Value.Contact.ID
		}
		switch f.channel {
		case channels.Telegram:
			destinations = users[contactID]
			if len(destinations) == 0 {
				at := f.column
				notRecorded = append(notRecorded, issue(&at, csvimport.ReasonNoDestination, b.rd.header))
			}
		case channels.Email, channels.SMS:
			// The row's own Destination, read with its keys.
		}
		for _, dest := range destinations {
			stands, err := b.record(ctx, s, f, dest, contactID)
			if err == nil {
				switch {
				case !stands:
				case f.refusal == csvimport.RefusalSuppression:
					t.suppressed++
				default:
					t.optedOut++
				}
				continue
			}
			shown, ok := validation.Shown(err)
			if !ok {
				return nil, fmt.Errorf("record a refusal of import row %d: %w", r.rec.row, err)
			}
			at := f.column
			notRecorded = append(notRecorded, csvimport.Issue{
				Column: &at, Reason: csvimport.ReasonRefusalNotRecorded,
				Message: i18n.T(reasonMessages[csvimport.ReasonRefusalNotRecorded], map[string]any{"Column": cellAt(b.rd.header, at), "Detail": shown}),
			})
		}
	}
	return notRecorded, nil
}

// record records one refusal at dest, and reports whether it stands: a Suppression of the manual
// reason, or an opt-out of its scope `via: imported` at the time it occurred with its effects
// (channelstop), which changes nothing and leaves no opt-out to read back when it is older than the
// Destination's return (ADR 0154).
func (b batchRun) record(ctx context.Context, s *ent.Scoped, f refusalFact, dest string, contactID int64) (bool, error) {
	if f.refusal == csvimport.RefusalSuppression {
		err := b.m.suppressions.Add(ctx, s, suppressions.Entry{Channel: f.channel, Destination: dest, Reason: entsuppression.ReasonManual, ContactID: contactID})
		return err == nil, err
	}
	in := channelstop.HandStop{Destination: dest, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: f.at}
	switch f.refusal {
	case csvimport.RefusalBroadcasts:
		in.Source = sendingsource.Broadcasts()
	case csvimport.RefusalTopic:
		in.Source = sendingsource.Topic(f.topicID)
	case csvimport.RefusalEverything, csvimport.RefusalSuppression:
		// `everything`; a Suppression returned above.
	}
	optOut, err := b.m.stops.Unsubscribe(ctx, s, f.channel, in)
	if ent.IsNotFound(err) {
		return false, nil
	}
	return optOut != nil, err
}

// telegramUsers are the Telegram users of the own Bindings of each Contact a row of the batch wrote
// that carries a Telegram refusal, by Contact, in one read: its Destinations on Telegram.
func (b batchRun) telegramUsers(ctx context.Context, written []readRecord, items []batch.Item[contacts.Result]) (map[int64][]string, error) {
	var ids []int64
	for i, item := range items {
		if item.Err != nil || item.Value.Contact == nil {
			continue
		}
		if lo.ContainsBy(written[i].read.refusals, func(f refusalFact) bool { return f.channel == channels.Telegram }) {
			ids = append(ids, item.Value.Contact.ID)
		}
	}
	return bindings.NewReads().OwnTelegramUsersOf(ctx, b.member, ids)
}
