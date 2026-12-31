// Package usertombstones owns the User tombstones, the rows a deleted User leaves in the service
// feed of Users, and keeps the change position behind the service feed of Users (ADR 0062), which
// the operator's control plane reads to keep its mailing list in step. A User takes the next
// position whenever they are created, renamed, change email or verification, make a new
// decision on the Sign-up item that stands for consent to the operator's mailings, or that
// item's mark is set or cleared. A deleted User leaves a tombstone (UserTombstone) that takes
// the next position, because the User row is gone. An Edition's feed reads Users and
// tombstones in the order of that position, so what a caller saved as its cursor
// always names a place in the order of changes.
//
// An ent hook keeps it so no write path can forget it, as in internal/domain/identity/workspacefeed
// (Hook, on the application's client: internal/app/entclient). In a transaction, the change and
// its position commit together, in the order the positions were taken. Outside one it refuses the
// change to the feed, where the position would be a separate statement that a crash loses and a concurrent change commits out of
// order: every Consent record, whatever its item, is written in a transaction, so a writer that
// forgets it is refused before it looks at any row. The hook reads Consent records and Sign-up
// items to find the Users a change belongs to, which is why this package is on the closed list
// of raw-client packages in docs/architecture/workspace-scoping.md.
package usertombstones

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	entclient "github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentrecord"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/usertombstone"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("user_tombstones_user_id_key", "a User row is deleted once, and the deletion's own hook leaves its tombstone"),
)

// ErrNeedsTransaction is what Hook returns for a change to the feed made outside a transaction.
var ErrNeedsTransaction = errors.New("user feed change outside a transaction")

// changesFeed reports whether m can change what the feed reports, before looking at any row:
// Hook narrows a Consent record to the mailings consent item.
func changesFeed(m ent.Mutation) bool {
	switch mu := m.(type) {
	case *entclient.UserMutation:
		return mu.Op().Is(ent.OpCreate|ent.OpDelete|ent.OpDeleteOne) || changesUser(mu)
	case *entclient.ConsentRecordMutation:
		return mu.Op().Is(ent.OpCreate)
	case *entclient.SignupItemMutation:
		return changesMark(mu)
	}
	return false
}

// changesUser reports whether m is an update of what the feed reports of a User: the name, the
// email and its verification.
func changesUser(m *entclient.UserMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, name := m.Name()
	_, email := m.Email()
	_, verified := m.EmailVerifiedAt()
	return name || email || verified || m.EmailVerifiedAtCleared()
}

// changesMark reports whether m is an update that sets or clears which item stands for consent
// to the operator's mailings: every User who answered it now has a different current consent.
func changesMark(m *entclient.SignupItemMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, marked := m.MailingsConsent()
	return marked
}

// Hook is the ent hook of the application's client (Client.Use): it gives a position to a change
// to the feed, and writes the tombstones of the deleted Users, in the transaction the change runs
// in, and refuses the change outside a transaction.
func Hook(next ent.Mutator) ent.Mutator {
	return db.RecordInTx(changesFeed, ErrNeedsTransaction, record)(next)
}

// record gives a position to a change to the feed, in the transaction the change runs in.
func record(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		switch mu := m.(type) {
		case *entclient.UserMutation:
			return mutateUser(ctx, next, mu)
		case *entclient.ConsentRecordMutation:
			return mutateConsent(ctx, next, mu)
		case *entclient.SignupItemMutation:
			return mutateMark(ctx, next, mu)
		}
		return next.Mutate(ctx, m)
	})
}

func mutateUser(ctx context.Context, next ent.Mutator, m *entclient.UserMutation) (ent.Value, error) {
	c := m.Client()
	switch {
	case m.Op().Is(ent.OpCreate):
		v, err := next.Mutate(ctx, m)
		if err != nil {
			return v, err
		}
		if id, ok := m.ID(); ok {
			err = touch(ctx, c, id)
		}
		return v, err
	case m.Op().Is(ent.OpDelete | ent.OpDeleteOne):
		// The row is gone afterwards: its id is read first and kept on the tombstone.
		return db.MutateByIDs(ctx, next, m, func(ids []int64) error { return bury(ctx, c, ids) })
	default: // An update of what the feed reports (changesUser).
		return db.MutateByIDs(ctx, next, m, func(ids []int64) error { return touch(ctx, c, ids...) })
	}
}

// mutateConsent puts the User back in the feed when the new record is a decision on the item
// that stands for consent to the operator's mailings.
func mutateConsent(ctx context.Context, next ent.Mutator, m *entclient.ConsentRecordMutation) (ent.Value, error) {
	v, err := next.Mutate(ctx, m)
	if err != nil {
		return v, err
	}
	userID, _ := m.UserID()
	versionID, _ := m.VersionID()
	mailings, err := m.Client().SignupItemVersion.Query().
		Where(signupitemversion.ID(versionID), signupitemversion.HasItemWith(signupitem.MailingsConsent(true))).
		Exist(ctx)
	if err != nil || !mailings {
		return v, err
	}
	return v, touchAnswerers(ctx, m.Client(), user.ID(userID))
}

// mutateMark puts back in the feed every User who answered an item whose mailings consent mark is
// set or cleared: what the feed reports as their consent is now another item's answer, or none.
func mutateMark(ctx context.Context, next ent.Mutator, m *entclient.SignupItemMutation) (ent.Value, error) {
	return db.MutateByIDs(ctx, next, m, func(ids []int64) error {
		answered := user.HasConsentRecordsWith(consentrecord.HasVersionWith(signupitemversion.ItemIDIn(ids...)))
		return touchAnswerers(ctx, m.Client(), answered)
	})
}

// A profile change or deletion holds its User before the feed. A new answer and
// a change of mark must take those locks in that order too. Update only the
// locked rows, even if another answer commits in between.
func touchAnswerers(ctx context.Context, c *entclient.Client, answered predicate.User) error {
	locked, err := c.User.Query().Where(answered).Order(user.ByID()).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).IDs(ctx)
	if err != nil {
		return err
	}
	return touch(ctx, c, locked...)
}

// touch gives the selected Users the next position, all of them the same one.
func touch(ctx context.Context, c *entclient.Client, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}
	position, err := nextPosition(ctx, c)
	if err != nil {
		return err
	}
	// A mark can have more answers than a single PostgreSQL statement can bind.
	for batch := range slices.Chunk(ids, 10000) {
		if err := users.NewFeed().SetPosition(ctx, c, position, user.IDIn(batch...)); err != nil {
			return fmt.Errorf("user feed position: %w", err)
		}
	}
	return nil
}

// bury leaves a tombstone of each deleted User at the next position.
func bury(ctx context.Context, c *entclient.Client, userIDs []int64) error {
	position, err := nextPosition(ctx, c)
	if err != nil {
		return err
	}
	builders := make([]*entclient.UserTombstoneCreate, len(userIDs))
	for i, id := range userIDs {
		builders[i] = c.UserTombstone.Create().SetUserID(id).SetFeedPosition(position)
	}
	if err := c.UserTombstone.CreateBulk(builders...).Exec(ctx); err != nil {
		return fmt.Errorf("user feed tombstone: %w", err)
	}
	return nil
}

// nextPosition is the next position, past every User's and every tombstone's. The lock is taken first
// and held to the end of the surrounding transaction, so no other transaction can take the same
// position between this read and the write, and a later position never commits first. It is the
// Workspace feed's lock: one change (a sign-up, a User's deletion) moves both feeds, and two
// locks taken in either order would deadlock.
func nextPosition(ctx context.Context, c *entclient.Client) (int64, error) {
	if err := postgres.LockTx(ctx, c, workspacefeed.LockKey); err != nil {
		return 0, fmt.Errorf("user feed lock: %w", err)
	}
	live, err := c.User.Query().
		Order(entclient.Desc(user.FieldFeedPosition)).Limit(1).
		Select(user.FieldFeedPosition).Ints(ctx)
	if err != nil {
		return 0, fmt.Errorf("user feed position: %w", err)
	}
	tombstones, err := c.UserTombstone.Query().
		Order(entclient.Desc(usertombstone.FieldFeedPosition)).Limit(1).
		Select(usertombstone.FieldFeedPosition).Ints(ctx)
	if err != nil {
		return 0, fmt.Errorf("user feed position: %w", err)
	}
	top := max(lo.Max(live), lo.Max(tombstones))
	return int64(top) + 1, nil
}
