package contacterasure

import (
	"context"
	"errors"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// RunBulkErasure works one batch of a Bulk erasure (bulkerasure): each of its Contacts is erased as Erase
// does, or kept, in a transaction of its own that settles it.
func (u *UseCase) RunBulkErasure(ctx context.Context, s *scoped.Scoped, args bulkerasure.RunArgs) error {
	pending, err := u.bulk.Admit(ctx, s, args)
	if err != nil {
		return err
	}
	for _, candidate := range pending {
		// The job's one Audit entry stands for every Contact, so their scope records none.
		err := u.bus.WithinScopedTx(ctx, events.Unaudited(s), func(ts *scoped.Scoped) error {
			claim, err := u.bulk.Claim(ctx, ts, args, candidate)
			if err != nil || claim == nil {
				return err
			}
			erased, err := u.eraseClaimed(ctx, ts, claim)
			if err != nil {
				return err
			}
			return u.bulk.Settle(ctx, ts, claim, erased)
		})
		if err != nil {
			return err
		}
	}
	return u.bulk.Finish(ctx, s, args)
}

// eraseClaimed erases the claimed Contact, false when it is to be kept: the Workspace no longer has it, or
// it left the Segment. It is checked under the locks its Erasure needs.
func (u *UseCase) eraseClaimed(ctx context.Context, s *scoped.Scoped, claim *bulkerasure.Claim) (bool, error) {
	held, err := u.lockForErasure(ctx, s, claim.ContactID)
	if err != nil || !held {
		return false, err
	}
	still, err := u.bulk.StillOf(ctx, s, claim)
	if err != nil || !still {
		return false, err
	}
	by := Requester{Kind: contactevents.RequestedByUser, ID: claim.UserID}
	return true, u.erase(ctx, s, subject{ContactID: claim.ContactID}, by, intakemetrics.OriginOf(createdvia.Manual))
}

// lockForErasure takes the locks of the Contact's Destinations, then its row's, false when the Workspace no
// longer has it.
func (u *UseCase) lockForErasure(ctx context.Context, s *scoped.Scoped, contactID int64) (bool, error) {
	before, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	keys, err := u.erasureDestinationKeys(ctx, s, before)
	if err != nil {
		return false, err
	}
	// As with a delivery callback, take destination locks before locking the Contact row.
	for _, key := range keys {
		if err := u.bus.LockIn(ctx, s, key); err != nil {
			return false, err
		}
	}
	locked, err := u.locks.LockForErasure(ctx, s, contactID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	current, err := u.erasureDestinationKeys(ctx, s, locked.Contact())
	if err != nil {
		return false, err
	}
	if !slices.Equal(keys, current) {
		// Retry from an unlocked snapshot rather than taking newly discovered keys out of order.
		return false, errErasureDestinationsChanged
	}
	return true, nil
}

var errErasureDestinationsChanged = errors.New("contacterasure: the Contact's destinations changed while acquiring locks")

func (u *UseCase) erasureDestinationKeys(ctx context.Context, s *scoped.Scoped, c *ent.Contact) ([]int64, error) {
	recipients, err := u.chats.DestinationsOf(ctx, s, c.ID)
	if err != nil {
		return nil, err
	}
	keys := make([]int64, 0, len(recipients)+3)
	if c.Email != nil {
		keys = append(keys, suppressions.EmailLockKey(s, c.Email.String()))
	}
	if c.Phone != nil {
		keys = append(keys,
			suppressions.DestinationLockKey(s, channels.SMS, *c.Phone),
			suppressions.DestinationLockKey(s, channels.WhatsApp, *c.Phone))
	}
	for _, recipient := range recipients {
		keys = append(keys, suppressions.DestinationLockKey(s, channels.Telegram, recipient))
	}
	slices.Sort(keys)
	return slices.Compact(keys), nil
}
