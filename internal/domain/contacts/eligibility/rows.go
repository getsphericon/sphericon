package eligibility

import (
	"context"
	"fmt"
	"slices"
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
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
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
	// ContactID, when set, reads the rows of the Contact's past Destinations too: the opt-outs,
	// Suppressions and Confirmations that name the Contact, and every row of the Destinations they
	// name (a Destination's facts are read by the Destination, not by the Contact). Their
	// Destinations are the ones the consent stamps and the tracking consents are read for as well.
	ContactID int64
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
// Channel, and by the Destinations the rows of in.ContactID name.
func (m *Module) ConsentRows(ctx context.Context, s *ent.Scoped, in RowsInput) (ConsentRows, error) {
	var out ConsentRows
	if len(lo.Flatten(lo.Values(in.Keys))) == 0 && in.ContactID == 0 {
		return out, nil
	}
	// of matches the rows of a consent table kept by one of the keys on their Channel: each table
	// names its columns as the Unsubscribe's do. The tables that name a Contact match, besides, the
	// Destinations the Contact's rows name.
	of := func(keys map[channels.Channel][]string, byContact bool) func(*sql.Selector) {
		return func(sel *sql.Selector) {
			ps := make([]*sql.Predicate, 0, len(keys))
			for ch, ks := range keys {
				if len(ks) > 0 {
					ps = append(ps, sql.And(
						sql.EQ(sel.C(unsubscribe.FieldChannel), string(ch)),
						sql.In(sel.C(unsubscribe.FieldDestination), lo.ToAnySlice(ks)...),
					))
				}
			}
			if byContact && in.ContactID != 0 {
				ps = append(ps, namedByContact(sel, in.ContactID))
			}
			if len(ps) == 0 {
				// An empty sql.Or renders as nothing and breaks the statement ("WHERE ORDER BY"): no
				// key and no Contact's rows match no row.
				sel.Where(sql.False())
				return
			}
			sel.Where(sql.Or(ps...))
		}
	}
	forRows := of(in.Keys, true)
	var err error
	if out.OptOuts, err = s.Unsubscribe().Query().Where(forRows).Order(ent.Asc(unsubscribe.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' opt-outs: %w", err)
	}
	suppressions := s.Suppression().Query().Where(forRows)
	if !in.Lifted {
		suppressions.Where(entsuppression.LiftedAtIsNil())
	}
	if out.Suppressions, err = suppressions.Order(ent.Asc(entsuppression.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' suppressions: %w", err)
	}
	if out.Confirmations, err = s.Confirmation().Query().Where(forRows).Order(ent.Asc(confirmation.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' confirmations: %w", err)
	}
	// The stamps and the tracking consents are kept by the Destination alone: by those asked for and
	// by those the Contact's rows name.
	keys := map[channels.Channel][]string{}
	for ch, ks := range in.Keys {
		keys[ch] = slices.Clone(ks)
	}
	if in.ContactID != 0 {
		for _, d := range out.ContactDestinations(in.ContactID) {
			keys[d.Channel] = append(keys[d.Channel], destkey.Keys(d.Channel, d.Destination)...)
		}
	}
	forKeys := of(keys, false)
	if in.Tracking {
		if out.Tracking, err = s.EngagementTrackingConsent().Query().Where(forKeys).Order(ent.Asc(engagementtrackingconsent.FieldID)).All(ctx); err != nil {
			return ConsentRows{}, fmt.Errorf("read the destinations' tracking consents: %w", err)
		}
	}
	if out.Stamps, err = s.ConsentStamp().Query().Where(forKeys).Order(ent.Asc(consentstamp.FieldID)).All(ctx); err != nil {
		return ConsentRows{}, fmt.Errorf("read the destinations' consent stamps: %w", err)
	}
	return out, nil
}

// NamedDestination is a Destination on a Channel, as a consent row stores it.
type NamedDestination struct {
	Channel     channels.Channel
	Destination string
}

// ContactDestinations are the Destinations the opt-outs, the Confirmations and the Suppressions
// that name the Contact in.ContactID name, once each, in that order: what a row of the Contact's keeps
// it by, past Destinations included.
func (r ConsentRows) ContactDestinations(contactID int64) []NamedDestination {
	var out []NamedDestination
	add := func(ch channels.Channel, dest string, id *int64) {
		if id != nil && *id == contactID {
			if d := (NamedDestination{ch, dest}); !slices.Contains(out, d) {
				out = append(out, d)
			}
		}
	}
	for _, o := range r.OptOuts {
		add(o.Channel, o.Destination, o.ContactID)
	}
	for _, c := range r.Confirmations {
		add(c.Channel, c.Destination, c.ContactID)
	}
	for _, sp := range r.Suppressions {
		add(sp.Channel, sp.Destination, sp.ContactID)
	}
	return out
}

// NamedByContact matches the rows of an outer table whose destinationColumn (qualified by it)
// holds a Destination one of the Contact's opt-outs, Confirmations or Suppressions names, on the
// Channel sameChannel says of the named row's alias: the rows of another consent table of the
// Destination's own Channel, or the Events whose email or phone column is of a fixed one.
func NamedByContact(contactID int64, destinationColumn string, sameChannel func(named *sql.SelectTable) *sql.Predicate) *sql.Predicate {
	named := func(table string) *sql.Predicate {
		// raw sql: a correlated EXISTS over another consent table, which ent's predicates cannot name.
		t := sql.Table(table).As("named_" + table)
		return sql.Exists(sql.Select(t.C(unsubscribe.FieldID)).From(t).Where(sql.And(
			sql.EQ(t.C(unsubscribe.FieldContactID), contactID),
			sameChannel(t),
			sql.ColumnsEQ(t.C(unsubscribe.FieldDestination), destinationColumn),
		)))
	}
	return sql.Or(named(unsubscribe.Table), named(confirmation.Table), named(entsuppression.Table))
}

// namedByContact is NamedByContact over the rows of the outer consent table, each on the Channel
// of the row that names it.
func namedByContact(outer *sql.Selector, contactID int64) *sql.Predicate {
	return NamedByContact(contactID, outer.C(unsubscribe.FieldDestination), func(t *sql.SelectTable) *sql.Predicate {
		return sql.ColumnsEQ(t.C(unsubscribe.FieldChannel), outer.C(unsubscribe.FieldChannel))
	})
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
