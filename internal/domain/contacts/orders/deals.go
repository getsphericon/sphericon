package orders

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/dealturn"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/vocabulary/dealturnkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var _ = db.Declare(db.Fault("dealturn_workspace_id_deal_key_kind_turned_at", "a turn of a deal is kept under the Workspace's Orders lock"))

// Deal is one deal of a CRM whose winnings are Orders (ADR 0426), with the turns its reports made known.
// The caller holds the Workspace's orders lock (LockIntake) for as long as it uses it.
type Deal struct {
	s      *scoped.Scoped
	origin string
	key    string
	id     string
}

// NewDeal is the deal id of the CRM's account origin.
func NewDeal(s *scoped.Scoped, origin orderorigin.Origin, id string) *Deal {
	scope := originKey(s.WorkspaceID(), origin)
	return &Deal{s: s, origin: scope, key: financialKey(s.WorkspaceID(), "deal:"+scope, id), id: id}
}

// turnTime is the time of a turn as it is kept. The Order of a winning is named by it, so it is cut the
// same whether it was just reported or read back.
func turnTime(at time.Time) time.Time { return at.UTC().Truncate(time.Microsecond) }

// OrderID names the Order of the winning at wonAt: each winning of the deal has one of its own.
func (d *Deal) OrderID(wonAt time.Time) string {
	return d.id + ":" + turnTime(wonAt).Format(time.RFC3339Nano)
}

// TakesAmount reports whether an Order can be of the amount in the currency, as a won deal names them:
// both are there, the currency is one of ISO 4217 and has the decimal places of the amount.
func TakesAmount(amount, currency string) bool {
	_, err := money.Parse(json.Number(amount), currency)
	return err == nil
}

// KeepWon keeps that the deal was won at wonAt. hasOrder says that this report gives its Order; a winning
// that has one keeps it, also when a later report names no amount.
func (d *Deal) KeepWon(ctx context.Context, wonAt time.Time, hasOrder bool) error {
	wonAt = turnTime(wonAt)
	known, err := d.turns(dealturnkind.Won).Where(dealturn.TurnedAt(wonAt)).Only(ctx)
	switch {
	case ent.IsNotFound(err):
		return d.keep(ctx, dealturnkind.Won, wonAt, hasOrder)
	case err != nil:
		return fmt.Errorf("read a winning of a deal: %w", err)
	case hasOrder && !known.HasOrder:
		if err := d.s.DealTurn().UpdateOneID(known.ID).SetHasOrder(true).Exec(ctx); err != nil {
			return fmt.Errorf("keep that a winning of a deal has an Order: %w", err)
		}
	}
	return nil
}

// KeepLeft keeps that the deal left Won at leftAt. Several reports may tell of one leaving.
func (d *Deal) KeepLeft(ctx context.Context, leftAt time.Time) error {
	leftAt = turnTime(leftAt)
	known, err := d.turns(dealturnkind.Left).Where(dealturn.TurnedAt(leftAt)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("read a leaving of a deal: %w", err)
	}
	if known {
		return nil
	}
	return d.keep(ctx, dealturnkind.Left, leftAt, false)
}

// EndOf is when the winning at wonAt ended, the zero time while nothing known ends it: the first leaving
// not before it, or the first later winning, which says that the deal had left Won between the two.
func (d *Deal) EndOf(ctx context.Context, wonAt time.Time) (time.Time, error) {
	wonAt = turnTime(wonAt)
	end, err := d.s.DealTurn().Query().Where(
		dealturn.DealKey(d.key),
		dealturn.Or(
			dealturn.And(dealturn.KindEQ(dealturnkind.Left), dealturn.TurnedAtGTE(wonAt)),
			dealturn.And(dealturn.KindEQ(dealturnkind.Won), dealturn.TurnedAtGT(wonAt)),
		),
	).Order(ent.Asc(dealturn.FieldTurnedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read the end of a winning: %w", err)
	}
	return end.TurnedAt.UTC(), nil
}

// OrderedBefore are the winnings with an Order that a turn at the time at ends, by the time each was won:
// those before a later winning, and for a leaving (left) one of its own instant too.
func (d *Deal) OrderedBefore(ctx context.Context, at time.Time, left bool) ([]time.Time, error) {
	before := dealturn.TurnedAtLT(turnTime(at))
	if left {
		before = dealturn.TurnedAtLTE(turnTime(at))
	}
	rows, err := d.turns(dealturnkind.Won).Where(dealturn.HasOrder(true), before).Order(ent.Asc(dealturn.FieldTurnedAt)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the winnings of a deal: %w", err)
	}
	won := make([]time.Time, len(rows))
	for i, row := range rows {
		won[i] = row.TurnedAt
	}
	return won, nil
}

func (d *Deal) turns(kind dealturnkind.Kind) *ent.DealTurnQuery {
	return d.s.DealTurn().Query().Where(dealturn.DealKey(d.key), dealturn.KindEQ(kind))
}

func (d *Deal) keep(ctx context.Context, kind dealturnkind.Kind, at time.Time, hasOrder bool) error {
	err := d.s.DealTurn().Create().SetOriginKey(d.origin).SetDealKey(d.key).SetKind(kind).SetTurnedAt(at).SetHasOrder(hasOrder).Exec(ctx)
	if err != nil {
		return fmt.Errorf("keep a turn of a deal: %w", err)
	}
	return nil
}

// WonWithoutOrder is how many deals of origin won since then made no Order, for want of an amount or a
// currency. It is counted from the winnings kept, so no report waits for another to add to a figure.
func (m *Module) WonWithoutOrder(ctx context.Context, s *scoped.Scoped, origin orderorigin.Origin, since time.Time) (int, error) {
	count, err := s.DealTurn().Query().Where(
		dealturn.OriginKey(originKey(s.WorkspaceID(), origin)), dealturn.KindEQ(dealturnkind.Won), dealturn.HasOrder(false), dealturn.TurnedAtGTE(since),
	).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count the won deals without an Order: %w", err)
	}
	return count, nil
}

// OtherOrigins reports whether the Workspace has an Order that is not of origin.
func (m *Module) OtherOrigins(ctx context.Context, s *scoped.Scoped, origin orderorigin.Origin) (bool, error) {
	own := originKey(s.WorkspaceID(), origin)
	// Each side of the own origin is one step into the index, however many Orders the own one has.
	for _, other := range []predicate.Order{order.OriginKeyLT(own), order.OriginKeyGT(own)} {
		found, err := s.Order().Query().Where(other).Exist(ctx)
		if err != nil {
			return false, fmt.Errorf("look for Orders of another origin: %w", err)
		}
		if found {
			return true, nil
		}
	}
	return false, nil
}
