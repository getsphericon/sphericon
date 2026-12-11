package eligibility

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
)

// RowsInput names the Destinations whose consent rows ConsentRows reads, by the keys their rows are
// kept by on each Channel (destkey.Keys: on sms the number and its hash), and what it reads besides
// their opt-outs, standing Suppressions, Confirmations and consent stamps.
type RowsInput struct {
	Keys map[channels.Channel][]string
	// Lifted reads the Suppressions lifted since, as well as the standing ones.
	Lifted bool
	// Tracking reads the Engagement tracking consents.
	Tracking bool
}

// ConsentRows are the consent rows kept for a set of Destinations, each list in the order its rows
// were made: what a Destination's Channel state and its Consent history are read from.
type ConsentRows struct {
	OptOuts       []*ent.Unsubscribe
	Suppressions  []*ent.Suppression
	Confirmations []*ent.Confirmation
	Tracking      []*ent.EngagementTrackingConsent
	Stamps        []*ent.ConsentStamp
}

// ConsentRows reads, in one query a store, the consent rows kept by one of in's keys on their
// Channel.
func (m *Module) ConsentRows(ctx context.Context, s *ent.Scoped, in RowsInput) (ConsentRows, error) {
	var out ConsentRows
	if len(lo.Flatten(lo.Values(in.Keys))) == 0 {
		return out, nil
	}
	// of matches the rows of a consent table kept by one of the keys on their Channel: each table
	// names its columns as the Unsubscribe's do.
	of := func(sel *sql.Selector) {
		ps := make([]*sql.Predicate, 0, len(in.Keys))
		for ch, keys := range in.Keys {
			if len(keys) > 0 {
				ps = append(ps, sql.And(
					sql.EQ(sel.C(unsubscribe.FieldChannel), string(ch)),
					sql.In(sel.C(unsubscribe.FieldDestination), lo.ToAnySlice(keys)...),
				))
			}
		}
		sel.Where(sql.Or(ps...))
	}
	var err error
	if out.OptOuts, err = s.Unsubscribe().Query().Where(of).Order(ent.Asc(unsubscribe.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' opt-outs: %w", err)
	}
	suppressions := s.Suppression().Query().Where(of)
	if !in.Lifted {
		suppressions.Where(entsuppression.LiftedAtIsNil())
	}
	if out.Suppressions, err = suppressions.Order(ent.Asc(entsuppression.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' suppressions: %w", err)
	}
	if out.Confirmations, err = s.Confirmation().Query().Where(of).Order(ent.Asc(confirmation.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' confirmations: %w", err)
	}
	if in.Tracking {
		if out.Tracking, err = s.EngagementTrackingConsent().Query().Where(of).Order(ent.Asc(engagementtrackingconsent.FieldID)).All(ctx); err != nil {
			return ConsentRows{}, fmt.Errorf("read the destinations' tracking consents: %w", err)
		}
	}
	if out.Stamps, err = s.ConsentStamp().Query().Where(of).Order(ent.Asc(consentstamp.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' consent stamps: %w", err)
	}
	return out, nil
}

// StampsBySource is the consent stamps of one Destination by the Sending source each is kept for
// (one a source: the stamps are unique by it).
func StampsBySource(stamps []*ent.ConsentStamp) (map[sendingsource.Source]*ent.ConsentStamp, error) {
	out := make(map[sendingsource.Source]*ent.ConsentStamp, len(stamps))
	for _, st := range stamps {
		src, err := consentstamps.SourceOf(st)
		if err != nil {
			return nil, fmt.Errorf("read the sending source of consent stamp %d: %w", st.ID, err)
		}
		out[src] = st
	}
	return out, nil
}

// OptedOutAt is when the opt-out of src recorded at recorded occurred (ADR 0154): its stamp's time,
// which stamps keeps by source, else when it was recorded.
func OptedOutAt(src sendingsource.Source, recorded time.Time, stamps map[sendingsource.Source]*ent.ConsentStamp) time.Time {
	if st := stamps[src]; st != nil && st.OptOutOccurredAt != nil {
		return st.OptOutOccurredAt.UTC()
	}
	return recorded.UTC()
}

// ConfirmedAt is when the Confirmation recorded at recorded was given (ADR 0154): the time the
// stamp of `everything` keeps (consentstamps.Confirmation), else when it was recorded.
func ConfirmedAt(recorded time.Time, stamps map[sendingsource.Source]*ent.ConsentStamp) time.Time {
	if st := stamps[sendingsource.Everything()]; st != nil && st.ConfirmationOccurredAt != nil {
		return st.ConfirmationOccurredAt.UTC()
	}
	return recorded.UTC()
}
