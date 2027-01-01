package orders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/ent/orderreport"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var _ = db.Declare(db.Fault("orderreport_workspace_id_order_key", "a first report is kept under the Workspace's Orders lock"))

// Purchase is what a report of an order says was bought: the only part of it compared with what is
// known (ADR 0386). Total is the amount before refunds, and a line holds its values by the contract's
// line keys, each as text.
type Purchase struct {
	Currency string              `json:"currency"`
	Total    string              `json:"total"`
	Lines    []map[string]string `json:"lines"`
}

// The keys of a line that name its product: one that became empty is no change.
var lineNames = []conditiontree.LineKey{conditiontree.LineKeyProductID, conditiontree.LineKeyVariant, conditiontree.LineKeyName}

// The keys of a line that are decimals, compared and written in canonical form.
var lineNumbers = []conditiontree.LineKey{conditiontree.LineKeyQuantity, conditiontree.LineKeyPrice}

// Products is the purchase's lines as the list of products an order Event's properties hold.
func (p Purchase) Products() []any {
	products := make([]any, len(p.Lines))
	for i, line := range p.Lines {
		product := make(map[string]any, len(line))
		for key, value := range line {
			if slices.Contains(lineNumbers, conditiontree.LineKey(key)) {
				product[key] = json.Number(value)
			} else {
				product[key] = value
			}
		}
		products[i] = product
	}
	return products
}

// canonical is p with every decimal in one form, so 1 and 1.0 agree. A text that is no decimal stays
// as it is, for the check of the Event to refuse.
func (p Purchase) canonical() Purchase {
	decimal := func(text string) string {
		if canonical, err := money.Canonical(json.Number(text)); err == nil {
			return canonical
		}
		return text
	}
	out := Purchase{Currency: p.Currency, Total: decimal(p.Total), Lines: make([]map[string]string, len(p.Lines))}
	for i, line := range p.Lines {
		out.Lines[i] = maps.Clone(line)
		for _, key := range lineNumbers {
			out.Lines[i][string(key)] = decimal(line[string(key)])
		}
	}
	return out
}

func (p Purchase) digest() (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("digest the reported purchase: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// The keys of a line that tell which product it is of.
var lineIdentity = []conditiontree.LineKey{
	conditiontree.LineKeyProductID, conditiontree.LineKeyVariant, conditiontree.LineKeySku, conditiontree.LineKeyName,
}

// sameProduct reports whether everything next says of its product is what known says.
func sameProduct(known, next map[string]string) bool {
	return !slices.ContainsFunc(lineIdentity, func(key conditiontree.LineKey) bool {
		return next[string(key)] != "" && next[string(key)] != known[string(key)]
	})
}

// after is next with the product names it no longer has taken from p's line at the same place, when
// that line is of the same product, and whether it then differs from p.
func (p Purchase) after(next Purchase) (Purchase, bool) {
	for i, line := range next.Lines {
		if i >= len(p.Lines) || !sameProduct(p.Lines[i], line) {
			continue
		}
		for _, key := range lineNames {
			if line[string(key)] == "" {
				line[string(key)] = p.Lines[i][string(key)]
			}
		}
	}
	return next, p.Total != next.Total || !slices.EqualFunc(p.Lines, next.Lines, maps.Equal)
}

// ReportedOrder is one order a Connection reports, with what earlier reports of it made known. The
// caller holds the Workspace's orders lock (LockIntake) for as long as it uses it, so two reports of
// an order processed at the same moment give what one after the other gives.
type ReportedOrder struct {
	s       *scoped.Scoped
	row     *ent.OrderReport
	orderID string
	origin  string
}

// NewReportedOrder is the order orderID of the origin key origin, whose earlier reports left row, nil
// for none.
func NewReportedOrder(s *scoped.Scoped, row *ent.OrderReport, orderID, origin string) *ReportedOrder {
	return &ReportedOrder{s: s, row: row, orderID: orderID, origin: origin}
}

// AcceptsFeed reports whether the Workspace takes new facts about orders of origin from feed.
func (m *Module) AcceptsFeed(ctx context.Context, s *scoped.Scoped, origin orderorigin.Origin, feed orderorigin.Feed) (bool, error) {
	return feedAccepted(ctx, s, origin, feed)
}

// Reported reads what is known of the order orderID of origin from its earlier reports.
func (m *Module) Reported(ctx context.Context, s *scoped.Scoped, origin orderorigin.Origin, orderID string) (*ReportedOrder, error) {
	key := originKey(s.WorkspaceID(), origin)
	row, err := s.OrderReport().Query().Where(orderreport.OrderKey(orderKey(s.WorkspaceID(), orderID, key))).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("read the reports of order %q: %w", orderID, err)
	}
	return NewReportedOrder(s, row, orderID, key), nil
}

func (o *ReportedOrder) key() string { return orderKey(o.s.WorkspaceID(), o.orderID, o.origin) }

// Known reports whether a report of the order was accepted before.
func (o *ReportedOrder) Known() bool { return o.row != nil }

// Currency is the currency of a Known order, which does not change.
func (o *ReportedOrder) Currency() string { return o.row.Currency }

// KeepInput dates a first report: the service's updatedAt of it and the time of its completion.
type KeepInput struct {
	UpdatedAt, CompletedAt time.Time
	// Disputed marks a report that disagrees with the completion another reporter accepted, dated
	// CompletedAt. Its purchase is not kept as known, so that the next newer report states its own as a
	// correction; the same report read again states nothing.
	Disputed bool
}

// Keep records the first report of the order.
func (o *ReportedOrder) Keep(ctx context.Context, p Purchase, in KeepInput) error {
	p = p.canonical()
	digest, err := p.digest()
	if err != nil {
		return err
	}
	total, lines := p.Total, p.Lines
	if in.Disputed {
		total, lines = "", []map[string]string{}
	}
	o.row, err = o.s.OrderReport().Create().SetOrderKey(o.key()).SetCurrency(p.Currency).SetTotal(total).SetLines(lines).
		SetPurchaseUpdatedAt(in.UpdatedAt.Truncate(time.Microsecond)).SetPurchaseStatedAt(in.CompletedAt.Truncate(time.Microsecond)).
		SetReportedDigests([]string{digest}).Save(ctx)
	if err != nil {
		return fmt.Errorf("keep the report of order %q: %w", o.orderID, err)
	}
	return nil
}

// Completion is the accepted completion of an order: its time and its currency.
type Completion struct {
	At       time.Time
	Currency string
}

// Completion is the completion of the order accepted from any reporter, nil when there is none.
func (o *ReportedOrder) Completion(ctx context.Context) (*Completion, error) {
	binding, err := o.s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKey(o.key())).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the completion of order %q: %w", o.orderID, err)
	}
	at, err := time.Parse(time.RFC3339Nano, binding.OccurrenceTime)
	if err != nil {
		return nil, fmt.Errorf("read the time of the completion of order %q: %w", o.orderID, err)
	}
	return &Completion{At: at, Currency: binding.Currency}, nil
}

// Correction is a change of the purchase to state as an Order Updated Event dated At.
type Correction struct {
	Purchase Purchase
	At       time.Time
}

// Correct compares a later report's purchase, dated updatedAt by the service, with the one known. It
// returns nil when there is nothing to state: the report is older, says the same, or was read before.
// Of two reports of the same second that differ, the one read last stands.
func (o *ReportedOrder) Correct(ctx context.Context, p Purchase, updatedAt time.Time) (*Correction, error) {
	updatedAt = updatedAt.Truncate(time.Microsecond)
	p = p.canonical()
	digest, err := p.digest()
	if err != nil {
		return nil, err
	}
	digests := []string{digest}
	switch {
	case updatedAt.Before(o.row.PurchaseUpdatedAt):
		return nil, nil
	case updatedAt.Equal(o.row.PurchaseUpdatedAt):
		if slices.Contains(o.row.ReportedDigests, digest) {
			return nil, nil
		}
		digests = append(slices.Clone(o.row.ReportedDigests), digest)
	}
	known := Purchase{Currency: o.row.Currency, Total: o.row.Total, Lines: o.row.Lines}
	next, changed := known.after(p)
	update := o.s.OrderReport().UpdateOneID(o.row.ID).SetPurchaseUpdatedAt(updatedAt).SetReportedDigests(digests)
	var correction *Correction
	if changed {
		// Facts of one Order are read by their time (ADR 0064), so a correction is dated after the one
		// it replaces, the completion included, also when the service gives both one second.
		at := updatedAt
		if earliest := o.row.PurchaseStatedAt.Add(time.Microsecond); at.Before(earliest) {
			at = earliest
		}
		correction = &Correction{Purchase: next, At: at.UTC()}
		update.SetTotal(next.Total).SetLines(next.Lines).SetPurchaseStatedAt(at)
	}
	o.row, err = update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("keep the report of order %q: %w", o.orderID, err)
	}
	return correction, nil
}

// Refunded reports whether the refund refundID of the order is accepted already, from any report or
// Event: the first time it was known wins.
func (o *ReportedOrder) Refunded(ctx context.Context, refundID string) (bool, error) {
	key := Parsed{OrderID: o.orderID, RefundID: refundID}.refundKey(o.s.WorkspaceID(), o.origin)
	return o.accepted(ctx, key, "a refund")
}

// Cancelled reports whether a cancellation of the order is accepted already, from any report or Event:
// it is final, and the first time it was known wins.
func (o *ReportedOrder) Cancelled(ctx context.Context) (bool, error) {
	return o.accepted(ctx, cancellationKey(o.s.WorkspaceID(), o.orderID, o.origin), "the cancellation")
}

func (o *ReportedOrder) accepted(ctx context.Context, identity, what string) (bool, error) {
	known, err := o.s.OrderFactIdentity().Query().Where(orderfactidentity.IdentityKey(identity)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check %s of order %q: %w", what, o.orderID, err)
	}
	return known, nil
}
