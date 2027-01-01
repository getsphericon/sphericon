package contacts

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// VouchIn verifies addresses, each of the Contact it is keyed by, on the word of whoever vouched for the
// subscribers of the Connection id (ADR 0428), inside the transaction s is bound to. A Contact that has
// left the address, or is gone, is passed over, and an address verified already keeps its proof. The
// Contacts are locked in the order of their ids. Each address that became verified is an email.verified
// under the cause of ctx; no Audit entry is recorded, as the setting's own names who gave the word.
func (m *Module) VouchIn(ctx context.Context, s *scoped.Scoped, id int64, addresses map[int64]emailaddress.Address) error {
	return m.verifyIn(ctx, s, addresses, emailverification.Write{Said: patch.Set(emailverifiedvia.Connection), ConnectionID: id})
}

// VerifyClickedIn verifies addresses, each of the Contact it is keyed by, as VouchIn does, on the person's
// own click that a connected service recorded (ADR 0428). It is the person's proof and not the Connection's
// word, so it takes the place of one and outlives it.
func (m *Module) VerifyClickedIn(ctx context.Context, s *scoped.Scoped, addresses map[int64]emailaddress.Address) error {
	return m.verifyIn(ctx, s, addresses, emailverification.Write{Said: patch.Set(emailverifiedvia.Person)})
}

// verifyIn does the write w, now, to the Contacts addresses is keyed by that hold their address still.
func (m *Module) verifyIn(ctx context.Context, s *scoped.Scoped, addresses map[int64]emailaddress.Address, w emailverification.Write) error {
	w.At = m.now()
	_, err := m.reverify(ctx, s, lo.Keys(addresses), func(c *ent.Contact) *emailverification.Verification {
		standing := VerificationOf(c)
		if c.Email == nil || *c.Email != addresses[c.ID] {
			return standing
		}
		return emailverification.After(standing, w)
	})
	return err
}

// WithdrawVouchIn takes the word for the Connection id back from the Contacts others is keyed by, inside
// the transaction s is bound to: an address that rests on it alone stops being verified. The value is
// another Connection that somebody vouches for and that brought the address too, on which it rests from
// then on, 0 when there is none. It returns how many Contacts it changed.
func (m *Module) WithdrawVouchIn(ctx context.Context, s *scoped.Scoped, id int64, others map[int64]int64) (int, error) {
	return m.reverify(ctx, s, lo.Keys(others), func(c *ent.Contact) *emailverification.Verification {
		return emailverification.Withdrawn(VerificationOf(c), id, others[c.ID])
	})
}

// reverify gives each of the Contacts the verification that after says, writes none that has it, and
// returns how many it wrote.
func (m *Module) reverify(ctx context.Context, s *scoped.Scoped, contactIDs []int64, after func(*ent.Contact) *emailverification.Verification) (written int, err error) {
	s = events.Unaudited(s)
	locked, err := m.locks.LockAll(ctx, s, contactIDs)
	if err != nil {
		return 0, err
	}
	write := contactWrite{module: m, origin: intakemetrics.OriginOf(createdvia.DataSource)}
	for _, l := range locked {
		before := l.Contact()
		verified := after(before)
		if optional.Equal(VerificationOf(before), verified) {
			continue
		}
		q := s.Contact().UpdateOneID(before.ID)
		WriteVerification(q, before, verified)
		if _, err := write.save(ctx, s, before, q.Save, Core{}); err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}
