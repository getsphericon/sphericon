// Package signupitems is the Instance's Sign-up items (ADR 0062, ADR 0407): what a Staff member sets
// for the market the Instance serves, a required acceptance, an optional consent or a notice, each
// one line of text with the operator's own links, kept in immutable versions. It answers what a
// visitor is asked: the items in effect, each at its current version.
//
// The items belong to the Instance, not to a Workspace, so the package works on the raw
// *ent.Client (it is in the closed list of docs/architecture/workspace-scoping.md): it writes the Sign-up item
// and Sign-up item version tables and nothing else, and reads the Staff member who saved a version.
// Each change is recorded in the Instance audit log; the per-Workspace Audit log is not used.
package signupitems

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signupline"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/signupitembounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// formOrder is the order of the sign-up form: by position, the earlier id deciding a tie.
var formOrder = []signupitem.OrderOption{
	ent.Asc(signupitem.FieldPosition),
	ent.Asc(signupitem.FieldID),
}

var (
	// ErrNotFound: no Sign-up item has this id.
	ErrNotFound = validation.NotFound("signupitems: not found", i18n.ErrorsSignupItemNotFound)
	// ErrKeyTaken: another item has the key.
	ErrKeyTaken = validation.ConflictField(fieldname.Key, "signupitems: key taken", i18n.ErrorsSignupItemKeyTaken)
	// ErrMailingsKind: only an optional consent can stand for consent to the operator's mailings.
	ErrMailingsKind = validation.RefuseField(fieldname.MailingsConsent, "signupitems: mailings consent on another kind", i18n.ErrorsSignupItemMailingsKind)
	// ErrMailingsTaken: another item stands for consent to the operator's mailings.
	ErrMailingsTaken = validation.ConflictField(fieldname.MailingsConsent, "signupitems: mailings consent taken", i18n.ErrorsSignupItemMailingsTaken)
	// ErrDeleteMailings: the item that stands for consent to the operator's mailings is unmarked
	// before it is deleted, so the mark can move to another item.
	ErrDeleteMailings = validation.RefuseField(fieldname.MailingsConsent, "signupitems: deleting the mailings consent", i18n.ErrorsSignupItemDeleteMailings)
	// ErrOrder: a new order that is not the id of every item in use exactly once.
	ErrOrder = validation.RefuseField(fieldname.IDs, "signupitems: order not every item once", i18n.ErrorsSignupItemOrder)
)

// constraints are the unique constraints of the Sign-up items and their versions (ADR 0106).
var constraints = db.Declare(
	db.Refusal("signup_items_key_key", ErrKeyTaken),
	db.Refusal("signupitem_mailings_consent", ErrMailingsTaken),
	db.Fault("signupitemversion_item_id_number", "a version's number is taken under the items' lock (LockKey)"),
)

// Item is a Sign-up item as the console shows it: the item and its current version.
type Item struct {
	ID              int64
	Key             string
	Kind            signupitemkind.Kind
	Position        int
	MailingsConsent bool
	CreatedAt       time.Time
	// DiscardedAt is when the item was deleted, nil while it is in use.
	DiscardedAt *time.Time
	// CurrentVersion is the version in effect, nil for an item from before items had a line, which
	// sign-up does not ask until one is saved.
	CurrentVersion *Version
}

// Version is one version of an item's line.
type Version struct {
	Number    int
	Line      string
	CreatedAt time.Time
	// CreatedBy is the Staff member who saved it.
	CreatedBy *ent.StaffMember
}

// Input is a new Sign-up item.
type Input struct {
	Key             string
	Line            string
	Kind            signupitemkind.Kind
	MailingsConsent bool
}

// Module is the Instance's Sign-up items.
type Module struct {
	ent    *ent.Client
	bus    *events.Bus
	now    func() time.Time
	record AuditRecorder
}

// AuditRecorder writes one entry of the Instance audit log (ADR 0070) on tx, the transaction of the
// change. The log is a module of the Instance context, above this one, so the wiring hands in its
// RecordSignupItem.
type AuditRecorder func(ctx context.Context, tx *ent.Client, entry AuditEntry) error

// AuditEntry is one entry of the Instance audit log: the Staff member StaffMemberID made the change
// Action, with Diff its fields' old and new values.
type AuditEntry struct {
	StaffMemberID int64
	Action        string
	Diff          map[string]any
}

// The changes of the Sign-up items the Instance audit log records (ADR 0062, ADR 0070). Each diff
// names the item by its key: {to: key} for an added item, {from: key} for a deleted one, and
// {from: key, to: key} for one that stays, beside the fields that changed.
const (
	// ActionAdd records a new Sign-up item: its key, kind and mailings consent.
	ActionAdd = "instance.signup_item_add"
	// ActionChange records a new version of an item's line (DiffVersion, its number: the words are
	// the version's own, never copied into the entry) or a change of its mailings consent.
	ActionChange = "instance.signup_item_change"
	// ActionDelete records a deleted item.
	ActionDelete = "instance.signup_item_delete"
	// ActionReorder records a new order of the items, as their keys (DiffOrder).
	ActionReorder = "instance.signup_items_reorder"
)

// AuditActions is every action of the module, which the Instance audit log declares as its own.
var AuditActions = []string{ActionAdd, ActionChange, ActionDelete, ActionReorder}

// The diff keys of the entries that no column holds: the items' order and the number of a version.
const (
	DiffOrder   = "order"
	DiffVersion = "version"
)

// New builds the module over the raw client and the bus, whose transaction carries a change of
// several rows (a new order) and the mailings consent mark (it changes what the service feed of
// Users reports, internal/domain/identity/usertombstones); now is the Instance clock of
// deleting, and record writes each change to the Instance audit log. Both are required.
func New(client *ent.Client, bus *events.Bus, now func() time.Time, record AuditRecorder) *Module {
	if now == nil || record == nil {
		panic("signupitems: the module needs the Instance clock and the Instance audit log")
	}
	return &Module{ent: client, bus: bus, now: now, record: record}
}

// audit records the change action the Staff member staffID made on tx, with diff its fields' old
// and new values, in the Instance audit log.
func (m *Module) audit(ctx context.Context, tx *ent.Client, staffID int64, action string, diff map[string]any) error {
	return m.record(ctx, tx, AuditEntry{StaffMemberID: staffID, Action: action, Diff: diff})
}

// List is every Sign-up item that is not deleted, in the order of the sign-up form.
func (m *Module) List(ctx context.Context) ([]Item, error) {
	rows, err := m.ent.SignupItem.Query().
		Where(signupitem.DiscardedAtIsNil()).
		Order(formOrder...).
		All(ctx)
	if err != nil {
		return nil, err
	}
	current, err := m.currentVersions(ctx, m.ent.SignupItemVersion.Query().WithCreatedBy(), rows)
	if err != nil {
		return nil, err
	}
	items := make([]Item, len(rows))
	for i, row := range rows {
		items[i] = item(row, current[row.ID])
	}
	return items, nil
}

// checkKey refuses a key outside the contract's length and pattern.
func checkKey(key string) error {
	if err := validation.Length(fieldname.Key, key, signupitembounds.KeyMinLength, signupitembounds.KeyMaxLength); err != nil {
		return err
	}
	return validation.Pattern(fieldname.Key, key, signupitembounds.KeyPattern)
}

// LockKey is the advisory lock of the Instance's Sign-up items, taken by every write that reads
// their positions or an item's versions (Add, Update, Reorder) and held to the end of its
// transaction: two Adds never take one position, two Updates never one number, and two Reorders,
// which write the rows in their callers' orders, queue instead of deadlocking.
const LockKey = 7_204_003

// lockItems takes LockKey in the transaction tx.
func lockItems(ctx context.Context, tx *ent.Client) error {
	if err := postgres.LockTx(ctx, tx, LockKey); err != nil {
		return fmt.Errorf("sign-up items lock: %w", err)
	}
	return nil
}

// Add makes a Sign-up item after the existing ones with the first version of its line, saved by the
// Staff member staffID: sign-up asks it at once. ErrKeyTaken when another item has the key, a
// refusal of signupline.Check for a line that is not text and links, ErrMailingsTaken for a second mailings consent. The mailings
// consent is read of an optional consent only: the form that adds an item keeps the box it ticked
// before its kind changed, and an item of another kind never stands for it (ADR 0206). A lost
// race answers as the refusal it lost to.
func (m *Module) Add(ctx context.Context, staffID int64, in Input) (Item, error) {
	line, err := signupline.Check(in.Line)
	if err != nil {
		return Item{}, err
	}
	if err := checkKey(in.Key); err != nil {
		return Item{}, err
	}
	mailings := in.MailingsConsent && in.Kind == signupitemkind.OptionalConsent
	var id int64
	err = m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := lockItems(ctx, tx); err != nil {
			return err
		}
		last, err := tx.SignupItem.Query().Order(ent.Desc(signupitem.FieldPosition)).First(ctx)
		position := 1
		switch {
		case err == nil:
			position = last.Position + 1
		case !ent.IsNotFound(err):
			return err
		}
		var row *ent.SignupItem
		err = constraints.Write(ctx, tx, func() error {
			row, err = tx.SignupItem.Create().
				SetKey(in.Key).
				SetKind(in.Kind).
				SetPosition(position).
				SetMailingsConsent(mailings).
				Save(ctx)
			return err
		})
		if err != nil {
			return err
		}
		id = row.ID
		if err := addVersion(ctx, tx, staffID, version{itemID: id, number: 1, line: line}); err != nil {
			return err
		}
		return m.audit(ctx, tx, staffID, ActionAdd, map[string]any{
			signupitem.FieldKey:             events.Became(row.Key),
			signupitem.FieldKind:            events.Became(string(row.Kind)),
			signupitem.FieldMailingsConsent: events.Became(row.MailingsConsent),
		})
	})
	if err != nil {
		return Item{}, err
	}
	return m.Get(ctx, id)
}

// version is a version of an item's line about to be written.
type version struct {
	itemID int64
	number int
	line   string
}

// addVersion writes the version v, saved by the Staff member staffID, in the transaction tx, which
// holds LockKey.
func addVersion(ctx context.Context, tx *ent.Client, staffID int64, v version) error {
	return constraints.Write(ctx, tx, func() error {
		return tx.SignupItemVersion.Create().
			SetItemID(v.itemID).
			SetNumber(v.number).
			SetLine(v.line).
			SetCreatedByID(staffID).
			Exec(ctx)
	})
}

// inEffect is the one definition of an item in effect: not deleted, with a line.
func inEffect() predicate.SignupItem {
	return signupitem.And(signupitem.DiscardedAtIsNil(), signupitem.HasVersions())
}

// InEffect is what the sign-up form asks: the items that are not deleted and have a line, each at
// its current version, in the order of the form. With no item it reads no version.
func (m *Module) InEffect(ctx context.Context) ([]consentanswers.Item, error) {
	rows, err := m.ent.SignupItem.Query().
		Where(inEffect()).
		Order(formOrder...).
		All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	current, err := m.currentVersions(ctx, m.ent.SignupItemVersion.Query(), rows)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *ent.SignupItem, _ int) consentanswers.Item {
		v := current[row.ID]
		return consentanswers.Item{VersionID: v.ID, Key: row.Key, Kind: row.Kind, Line: v.Line, Version: v.Number}
	}), nil
}

// Asked reports whether sign-up asks any Sign-up item: some item is in effect (see InEffect).
func (m *Module) Asked(ctx context.Context) (bool, error) {
	return m.ent.SignupItem.Query().Where(inEffect()).Exist(ctx)
}

// currentVersions is the current version of each of the items that has one, the one with its highest
// number, read through q (with the caller's eager loads). It is the one definition of "the current
// version".
func (m *Module) currentVersions(ctx context.Context, q *ent.SignupItemVersionQuery, items []*ent.SignupItem) (map[int64]*ent.SignupItemVersion, error) {
	versions, err := q.
		Where(signupitemversion.ItemIDIn(lo.Map(items, func(it *ent.SignupItem, _ int) int64 { return it.ID })...)).
		// The versions of an item come in their order, so the last one stays in the map.
		Order(ent.Asc(signupitemversion.FieldNumber)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.KeyBy(versions, func(v *ent.SignupItemVersion) int64 { return v.ItemID }), nil
}

// item is the console's view of a row and its current version, nil when it has none.
func item(row *ent.SignupItem, current *ent.SignupItemVersion) Item {
	it := Item{
		ID:              row.ID,
		Key:             row.Key,
		Kind:            row.Kind,
		Position:        row.Position,
		MailingsConsent: row.MailingsConsent,
		CreatedAt:       row.CreatedAt,
		DiscardedAt:     row.DiscardedAt,
	}
	if current != nil {
		it.CurrentVersion = new(versionOf(current))
	}
	return it
}

// versionOf is a version row with the Staff member who saved it, loaded.
func versionOf(row *ent.SignupItemVersion) Version {
	return Version{Number: row.Number, Line: row.Line, CreatedAt: row.CreatedAt, CreatedBy: row.Edges.CreatedBy}
}

// Get is one Sign-up item, a deleted one too: what refers to it still shows it. ErrNotFound for an
// unknown id.
func (m *Module) Get(ctx context.Context, id int64) (Item, error) {
	row, err := m.ent.SignupItem.Query().Where(signupitem.ID(id)).Only(ctx)
	if err != nil {
		return Item{}, db.NotFoundAs(err, ErrNotFound)
	}
	current, err := m.currentVersions(ctx, m.ent.SignupItemVersion.Query().WithCreatedBy(), []*ent.SignupItem{row})
	if err != nil {
		return Item{}, err
	}
	return item(row, current[row.ID]), nil
}

// UpdateInput is a change to the Sign-up item ID; a nil field is left as it is.
type UpdateInput struct {
	ID int64
	// Line is the line. One that differs from the current version is the next one.
	Line            *string
	MailingsConsent *bool
}

// Update changes a Sign-up item: a line that differs from the current version is the next one, saved
// by the Staff member staffID, which sign-up asks at once. It is recorded in the Instance audit log
// unless it changes nothing. ErrNotFound for an unknown or a deleted id, a refusal of
// signupline.Check for a line that is not text and links, ErrMailingsKind and ErrMailingsTaken for a
// mailings consent the item cannot hold.
func (m *Module) Update(ctx context.Context, staffID int64, u UpdateInput) (Item, error) {
	row, err := m.inUse(ctx, m.ent, u.ID)
	if err != nil {
		return Item{}, err
	}
	var line *string
	if u.Line != nil {
		checked, err := signupline.Check(*u.Line)
		if err != nil {
			return Item{}, err
		}
		line = &checked
	}
	if u.MailingsConsent != nil {
		if err := mailingsKind(row.Kind, *u.MailingsConsent); err != nil {
			return Item{}, err
		}
	}
	err = m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := lockItems(ctx, tx); err != nil {
			return err
		}
		// An item deleted in between is not changed.
		was, err := m.inUse(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		diff := map[string]any{}
		if u.MailingsConsent != nil && *u.MailingsConsent != was.MailingsConsent {
			err := constraints.Write(ctx, tx, func() error {
				return tx.SignupItem.UpdateOneID(was.ID).SetMailingsConsent(*u.MailingsConsent).Exec(ctx)
			})
			if err != nil {
				return err
			}
			diff[signupitem.FieldMailingsConsent] = events.Change(was.MailingsConsent, *u.MailingsConsent)
		}
		if line != nil {
			before, after, err := m.saveLine(ctx, tx, staffID, was, *line)
			if err != nil {
				return err
			}
			if entry, changed := events.ChangeOf(lo.EmptyableToPtr(before), &after); changed {
				diff[DiffVersion] = entry
			}
		}
		if len(diff) == 0 {
			return nil
		}
		diff[signupitem.FieldKey] = events.Change(was.Key, was.Key)
		return m.audit(ctx, tx, staffID, ActionChange, diff)
	})
	if err != nil {
		return Item{}, err
	}
	return m.Get(ctx, u.ID)
}

// saveLine makes line the next version of the item row in the transaction tx, which holds LockKey,
// unless it is the current one. It is the number of the current version before (0 with none) and
// after.
func (m *Module) saveLine(ctx context.Context, tx *ent.Client, staffID int64, row *ent.SignupItem, line string) (before, after int, err error) {
	versions, err := m.currentVersions(ctx, tx.SignupItemVersion.Query(), []*ent.SignupItem{row})
	if err != nil {
		return 0, 0, err
	}
	number := 0
	if current, ok := versions[row.ID]; ok {
		if current.Line == line {
			return current.Number, current.Number, nil
		}
		number = current.Number
	}
	return number, number + 1, addVersion(ctx, tx, staffID, version{itemID: row.ID, number: number + 1, line: line})
}

// Delete discards the item: it leaves the sign-up form and the list, and is never restored; its
// versions, and the answers Users gave to them, stay. Deleting a deleted
// item keeps the moment it was first deleted. ErrNotFound for an unknown id, ErrDeleteMailings for
// the item that stands for consent to the operator's mailings. A delete that moves the item is
// recorded in the Instance audit log as the Staff member staffID's.
func (m *Module) Delete(ctx context.Context, staffID, id int64) error {
	row, err := m.ent.SignupItem.Get(ctx, id)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	if row.MailingsConsent {
		return ErrDeleteMailings
	}
	// Only an item in use moves: a second delete leaves the first moment, and an item marked as the
	// mailings consent in between is not deleted.
	err = m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := lockItems(ctx, tx); err != nil {
			return err
		}
		if err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			moved, err := tx.SignupItem.Update().
				Where(signupitem.ID(id), signupitem.DiscardedAtIsNil(), signupitem.MailingsConsent(false)).
				SetDiscardedAt(m.now()).
				Save(ctx)
			return moved > 0, err
		}); err != nil {
			return err
		}
		return m.audit(ctx, tx, staffID, ActionDelete,
			map[string]any{signupitem.FieldKey: map[string]any{events.DiffFrom: row.Key}})
	})
	if !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return err
	}
	marked, err := m.ent.SignupItem.Query().Where(signupitem.ID(id), signupitem.MailingsConsent(true)).Exist(ctx)
	if err == nil && marked {
		return ErrDeleteMailings
	}
	return err
}

// inUse is the item with this id that a Staff member can still change: a deleted one is read-only
// (ADR 0100). ErrNotFound for an unknown or a deleted id.
func (m *Module) inUse(ctx context.Context, client *ent.Client, id int64) (*ent.SignupItem, error) {
	row, err := client.SignupItem.Query().Where(signupitem.ID(id), signupitem.DiscardedAtIsNil()).Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// Reorder puts the items in the order of ids, the order the sign-up form asks them in. ErrOrder
// unless ids is the id of every item that is not deleted exactly once; a deleted item keeps its
// place, which nothing reads. A new order is recorded in the Instance audit log as the Staff member
// staffID's; the same order records nothing.
func (m *Module) Reorder(ctx context.Context, staffID int64, ids []int64) ([]Item, error) {
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := lockItems(ctx, tx); err != nil {
			return err
		}
		before, err := orderOf(ctx, tx)
		if err != nil {
			return err
		}
		if err := reorder(ctx, tx, ids); err != nil {
			return err
		}
		after, err := orderOf(ctx, tx)
		if err != nil || slices.Equal(before, after) {
			return err
		}
		return m.audit(ctx, tx, staffID, ActionReorder,
			map[string]any{DiffOrder: events.Change(before, after)})
	})
	if err != nil {
		return nil, err
	}
	return m.List(ctx)
}

// orderOf is the keys of the items in use, in the order of the sign-up form, read in tx.
func orderOf(ctx context.Context, tx *ent.Client) ([]string, error) {
	return tx.SignupItem.Query().
		Where(signupitem.DiscardedAtIsNil()).
		Order(formOrder...).
		Select(signupitem.FieldKey).
		Strings(ctx)
}

// reorder writes the positions of ids in the transaction tx, which holds LockKey, once it has
// checked they are every item in use exactly once.
func reorder(ctx context.Context, tx *ent.Client, ids []int64) error {
	existing, err := tx.SignupItem.Query().Where(signupitem.DiscardedAtIsNil()).IDs(ctx)
	if err != nil {
		return err
	}
	if !lo.ElementsMatch(existing, ids) {
		return ErrOrder
	}
	for i, id := range ids {
		if err := tx.SignupItem.UpdateOneID(id).SetPosition(i + 1).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Versions is every version of the item's line with who saved it, the latest (the current version)
// first. ErrNotFound for an unknown id.
func (m *Module) Versions(ctx context.Context, id int64) ([]Version, error) {
	exists, err := m.ent.SignupItem.Query().Where(signupitem.ID(id)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := m.ent.SignupItemVersion.Query().
		Where(signupitemversion.ItemID(id)).
		WithCreatedBy().
		Order(ent.Desc(signupitemversion.FieldNumber)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *ent.SignupItemVersion, _ int) Version { return versionOf(row) }), nil
}

// mailingsKind refuses a mailings consent on an item of another kind than an optional consent. A
// second item that stands for it is refused by signupitem_mailings_consent (ErrMailingsTaken).
func mailingsKind(kind signupitemkind.Kind, on bool) error {
	if on && kind != signupitemkind.OptionalConsent {
		return ErrMailingsKind
	}
	return nil
}
