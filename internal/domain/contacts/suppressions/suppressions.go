// Package suppressions is the one place Suppression rows are written, listed and removed
// (ADR 0015, GLOSSARY "Suppression"): the hard, global do-not-send registry keyed by
// (channel, destination). Delivery notice subscribers and manual additions both
// go through it, so the "insert, ignore on conflict" statement exists once. Unsubscribe
// and confirm stay in consent; eligibility reads Suppression with its own SQL.
package suppressions

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/confirmationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var (
	// ErrDestinationEmpty: the destination is blank after normalization. Every surface answers
	// it alike, on the `destination` field (review rule 15).
	ErrDestinationEmpty = validation.RefuseField(fieldname.Destination, "suppression: destination must not be empty", i18n.ErrorsDestinationInvalid)
	// ErrDestinationInvalid: the destination is not what the Channel's Destinations are.
	ErrDestinationInvalid = validation.RefuseField(fieldname.Destination, "suppression: destination is not valid for the channel", i18n.ErrorsDestinationInvalid)
	// ErrNotFound: no such Suppression in this Workspace.
	ErrNotFound = validation.NotFound("suppression: not found", i18n.ErrorsSuppressionNotFound)
)

// ForEvent identifies the notices that immediately suppress their destination. A soft
// bounce instead contributes to a run when its code concerns the recipient (ADR 0186).
func ForEvent(name string, bounceKind systemevent.BounceKind) (suppressionfact.Reason, bool) {
	switch name {
	case systemevent.EmailComplained:
		return suppressionfact.Complaint, true
	case systemevent.EmailBounced:
		if bounceKind == systemevent.BounceKindHard {
			return suppressionfact.Bounce, true
		}
		return "", false
	default:
		return "", false
	}
}

// Module adds, lists and lifts the Suppressions of a Workspace.
type Module struct {
	now func() time.Time
	bus *events.Bus
}

// New builds the Suppressions module over the Instance clock, which stamps a lift.
func New(bus *events.Bus, now func() time.Time) *Module { return &Module{bus: bus, now: now} }

// EmailLockKey serializes a recipient's delivery facts and lifts in their Workspace.
func EmailLockKey(s *ent.Scoped, address string) int64 {
	return DestinationLockKey(s, channels.Email, address)
}

// DestinationLockKey orders suppression changes with reads that authorize a Contact Erasure.
// The SMS number and its erased form use the same key.
func DestinationLockKey(s *ent.Scoped, channel channels.Channel, destination string) int64 {
	switch channel {
	case channels.Email:
		if parsed, err := emailaddress.Parse(destination); err == nil {
			destination = parsed.String()
		}
	case channels.SMS:
		if phone.IsE164(destination) {
			destination = phone.Hash(destination)
		}
	case channels.Telegram:
		// The Telegram user ID is already canonical.
	}
	return postgres.DestinationKey("suppression", s.WorkspaceID(), string(channel), destination)
}

// Entry is one Suppression to add. ContactID is the Contact the destination belongs
// to, when known (display only); zero means none. Channel is email when empty.
type Entry struct {
	Channel     channels.Channel
	Destination string
	Reason      suppressionfact.Reason
	Origin      suppressionfact.Origin
	ContactID   int64
}

// telegramUserID is what a Telegram Destination is: the user's numeric id.
var telegramUserID = regexp.MustCompile(`^\d{1,20}$`)

// ValidDestination reports whether dest, already normalized, can be a Destination on the Channel:
// anything non-empty on email (the contract checks the address), a Telegram user id on Telegram, a
// number in E.164 on SMS.
func ValidDestination(channel channels.Channel, dest string) bool {
	switch channel {
	case channels.Telegram:
		return telegramUserID.MatchString(dest)
	case channels.SMS:
		return phone.IsE164(dest)
	case channels.Email:
		return dest != ""
	}
	// A Channel no case names yet has no valid Destination until its rule is written.
	return false
}

// The unique constraint of the Suppression's table (ADR 0106): one active entry per (Channel,
// Destination).
var _ = db.Declare(
	db.Fault("suppressions_workspace_id_channel_destination",
		"Add inserts ON CONFLICT on the active entry's key, and the Erasure rekeys a number to its hash only where no active entry holds the hash"),
)

// Add suppresses a destination in the scoped Workspace with one insert. It is
// idempotent per (channel, destination): an existing active entry keeps its reason. A
// lifted entry does not count (ADR 0049): the destination is suppressed anew in a new row.
func (m *Module) Add(ctx context.Context, s *ent.Scoped, e Entry) error {
	_, err := m.addLocked(ctx, s, e)
	return err
}

func (m *Module) addLocked(ctx context.Context, s *ent.Scoped, e Entry) (*ent.Suppression, error) {
	if err := validation.MaxLength(fieldname.Destination, e.Destination, confirmationbounds.ConsentDestinationMaxLength); err != nil {
		return nil, err
	}
	if e.Channel == "" {
		e.Channel = channels.Email
	}
	var err error
	e.Destination, err = destinationOf(e.Channel, e.Destination)
	if err != nil {
		return nil, err
	}
	if e.Origin == "" {
		e.Origin = suppressionfact.OriginManual
	}

	var row *ent.Suppression
	err = m.bus.WithinDestinationLockEnqueueTx(ctx, s, []int64{DestinationLockKey(s, e.Channel, e.Destination)}, func(l *ent.DestinationLocked, pub events.Publisher, _ events.Enqueuer) error {
		var err error
		row, _, err = add(ctx, l.Scope(), pub, e, m.now())
		return err
	})
	return row, err
}

// add is used inside the Destination lock's transaction, including by provider subscribers.
func add(ctx context.Context, s *ent.Scoped, pub events.Publisher, e Entry, at time.Time) (*ent.Suppression, bool, error) {
	if err := validation.MaxLength(fieldname.Destination, e.Destination, confirmationbounds.ConsentDestinationMaxLength); err != nil {
		return nil, false, err
	}
	if !ValidDestination(e.Channel, e.Destination) {
		return nil, false, ErrDestinationInvalid
	}
	destinations := []string{e.Destination}
	switch e.Channel {
	case channels.SMS:
		destinations = append(destinations, phone.Hash(e.Destination))
	case channels.Email, channels.Telegram:
	}
	active := query(s, false).Where(entsuppression.ChannelEQ(e.Channel), entsuppression.DestinationIn(destinations...))
	// An erased number's Suppression still stands under its hash. Adding that number again
	// keeps the standing id without restoring the number to the registry.
	existing, err := active.Order(ent.Desc(entsuppression.FieldID)).First(ctx)
	if !ent.IsNotFound(err) {
		return existing, false, err
	}

	create := s.Suppression().Create().
		SetChannel(e.Channel).
		SetDestination(e.Destination).
		SetReason(e.Reason).
		SetOrigin(e.Origin)
	if e.ContactID != 0 {
		create.SetContactID(e.ContactID)
	}
	err = create.
		OnConflictColumnsWhere(entsql.IsNull(entsuppression.FieldLiftedAt),
			entsuppression.FieldWorkspaceID, entsuppression.FieldChannel, entsuppression.FieldDestination).
		DoNothing().
		Exec(ctx)
	changed, err := db.Inserted(err)
	if err != nil {
		return nil, false, err
	}
	row, err := active.First(ctx)
	if err != nil || !changed {
		return row, false, err
	}
	return row, true, publishChange(ctx, pub, row, e.Origin, at, false)
}

func publishChange(ctx context.Context, pub events.Publisher, row *ent.Suppression, origin suppressionfact.Origin, at time.Time, lifted bool) error {
	return pub.Publish(ctx, &contactevents.SuppressionChange{
		WorkspaceID: row.WorkspaceID, SuppressionID: row.ID, Channel: row.Channel,
		Reason: string(row.Reason), Origin: string(origin), OccurredAt: at, Lifted: lifted,
	})
}

// destinationOf is raw as a Destination on the Channel is stored: an email address parsed into
// its Email case (ADR 0244), another Channel's trimmed.
func destinationOf(channel channels.Channel, raw string) (string, error) {
	switch channel {
	case channels.Email:
		address, err := emailaddress.Parse(raw)
		switch {
		case errors.Is(err, emailaddress.ErrRequired):
			return "", ErrDestinationEmpty
		case err != nil:
			return "", ErrDestinationInvalid
		}
		return address.String(), nil
	case channels.SMS, channels.Telegram:
	}
	dest := strings.TrimSpace(raw)
	if dest == "" {
		return "", ErrDestinationEmpty
	}
	return dest, nil
}

// AddManual is Add with the manual reason (an Owner's or an API caller's request), and
// returns the entry, the existing one when the destination was already suppressed.
func (m *Module) AddManual(ctx context.Context, s *ent.Scoped, channel channels.Channel, destination string) (*ent.Suppression, error) {
	if channel == "" {
		channel = channels.Email
	}
	// Someone typed it: validate the address, or normalize the phone number with its country code.
	switch channel {
	case channels.Email:
		var err error
		if destination, err = destinationOf(channel, destination); err != nil {
			return nil, err
		}
	case channels.SMS:
		if strings.TrimSpace(destination) == "" {
			return nil, ErrDestinationEmpty
		}
		number, err := phone.Normalize(destination, "")
		if err != nil {
			return nil, ErrDestinationInvalid
		}
		destination = number
	case channels.Telegram:
		// A user id is checked by Add.
	}
	return m.addLocked(ctx, s, Entry{Channel: channel, Destination: destination, Reason: suppressionfact.Manual})
}

type ListFilter struct {
	Lifted bool
	Search string
}

// List returns one page of the Workspace's active Suppressions, newest first, or of its
// lifted ones when lifted is true.
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params, filter ListFilter) (pagination.Page[*ent.Suppression], error) {
	q := query(s, filter.Lifted)
	if filter.Search != "" {
		q.Where(entsuppression.DestinationContainsFold(filter.Search))
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(entsuppression.FieldID)))
}

// Page returns one page of the Workspace's active Suppressions read by cursor (ADR 0222), newest
// first with the id as the tiebreaker. A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[*ent.Suppression], error) {
	return pagination.ReadNewest(ctx, query(s, false), p, func(r *ent.Suppression) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// Get returns the active Suppression of the scoped Workspace with the given id; ErrNotFound for one
// the Workspace does not have or that was lifted.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Suppression, error) {
	row, err := query(s, false).Where(entsuppression.ID(id)).Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// query is the Workspace's active Suppressions, or its lifted ones.
func query(s *ent.Scoped, lifted bool) *ent.SuppressionQuery {
	if lifted {
		return s.Suppression().Query().Where(entsuppression.LiftedAtNotNil())
	}
	return s.Suppression().Query().Where(entsuppression.LiftedAtIsNil())
}

// Remove lifts an active Suppression of the scoped Workspace by id: the row stays with its
// lift time and the destination can receive mail again. A missing or already lifted one is
// ErrNotFound. On sms a number suppressed again after its Contact's Erasure also has the
// Suppression the Erasure keyed by its hash (suppressionsunchecked), which refuses the number as
// much: lifting the number's lifts that twin too, so the number can be texted again. The lift is
// stamped with the module's clock.
func (m *Module) Remove(ctx context.Context, s *ent.Scoped, id int64) error {
	row, err := s.Suppression().Query().Where(entsuppression.ID(id), entsuppression.LiftedAtIsNil()).Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	return m.bus.WithinDestinationLockEnqueueTx(ctx, s, []int64{DestinationLockKey(s, row.Channel, row.Destination)}, func(l *ent.DestinationLocked, pub events.Publisher, _ events.Enqueuer) error {
		current, err := m.Get(ctx, l.Scope(), id)
		if err != nil {
			return err
		}
		return m.lift(ctx, l.Scope(), pub, current)
	})
}

func (m *Module) lift(ctx context.Context, s *ent.Scoped, pub events.Publisher, row *ent.Suppression) error {
	lifted := entsuppression.ID(row.ID)
	switch row.Channel {
	case channels.SMS:
		if phone.IsE164(row.Destination) {
			lifted = entsuppression.Or(lifted, entsuppression.And(
				entsuppression.ChannelEQ(channels.SMS), entsuppression.DestinationEQ(phone.Hash(row.Destination))))
		}
	case channels.Email, channels.Telegram: // Lift only the selected row.
	}
	rows, err := query(s, false).Where(lifted).All(ctx)
	if err != nil {
		return err
	}
	at := m.now()
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.Suppression().Update().
			Where(lifted, entsuppression.LiftedAtIsNil()).
			SetLiftedAt(at).
			Save(ctx)
		return n > 0, err
	})
	if err != nil {
		return err
	}
	for _, entry := range rows {
		if err := publishChange(ctx, pub, entry, suppressionfact.OriginManual, at, true); err != nil {
			return err
		}
	}
	return nil
}
