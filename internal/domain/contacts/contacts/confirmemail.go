package contacts

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// ConfirmEmail is the person's press of Confirm on the page of a confirmation link: in one
// transaction it records the Confirmation (confirmations.Module.RecordConfirmationIn) and verifies the
// address (ADR 0428) while the Contact the link names still has it. The two are facts of their own, so
// an address that is confirmed already, or whose consent a later opt-out ended, is verified all the
// same. A repeated press changes nothing while the address stays verified; once the customer's server took
// that back, it verifies the address again. s is the scope of the link's Workspace; the writes go through it
// as the ingest actor (never audited), since no membership or API token stands behind them.
func (m *Module) ConfirmEmail(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, proof destinationproof.Proof) error {
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(ts *scoped.Scoped) error {
		// Before the consent of the address, the order a change of the address takes the two in (Update).
		holder, err := m.locks.Lock(ctx, ts, target.ContactID)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("lock the confirming contact: %w", err)
		}
		if err := m.confirmations.RecordConfirmationIn(ctx, ts, target, proof); err != nil {
			return err
		}
		return m.verifyByPerson(ctx, ts, holder, emailOf(&target.Destination), proof)
	})
}

// ReturnFromEverything is the return of the Contact who holds email from a standing opt-out of
// everything, made on the Preference page on fresh proof (ADR 0121): it records what ConfirmEmail does.
// Nothing is recorded when no Contact holds the address or no such opt-out stands.
func (m *Module) ReturnFromEverything(ctx context.Context, s *scoped.Scoped, email string, proof destinationproof.Proof) error {
	address, err := emailaddress.Parse(email)
	if errors.Is(err, emailaddress.ErrRequired) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := proof.Require(s.WorkspaceID(), channels.Email, address.String()); err != nil {
		return err
	}
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(ts *scoped.Scoped) error {
		holder, err := m.lockHolder(ctx, ts, address)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock the returning contact: %w", err)
		}
		returned, err := m.confirmations.ReturnFromEverythingIn(ctx, ts, holder, proof)
		if err != nil || !returned {
			return err
		}
		return m.verifyByPerson(ctx, ts, holder, &address, proof)
	})
}

// lockHolder locks the Contact that holds address. It is found first and locked by its id, so that no
// weaker lock is held while waiting; one that lost the address meanwhile proves nothing by it
// (verifyByPerson).
func (m *Module) lockHolder(ctx context.Context, s *scoped.Scoped, address emailaddress.Address) (contactlock.Locked, error) {
	id, err := s.Contact().Query().Where(contact.Email(address)).OnlyID(ctx)
	if err != nil {
		return contactlock.Locked{}, err
	}
	return m.locks.Lock(ctx, s, id)
}

// verifyByPerson verifies named, the address the person's act names, by proof of it. Like every write it
// verifies no other address (ErrEmailVerifiedNamesNoEmail), but refuses nothing: it writes nothing
// where the locked Contact is gone or holds another address, or where the address is verified by a proof
// this one does not replace (emailverification.After).
func (m *Module) verifyByPerson(ctx context.Context, s *scoped.Scoped, holder contactlock.Locked, named *emailaddress.Address, proof destinationproof.Proof) error {
	before := holder.Contact()
	if before == nil || named == nil || !optional.Equal(before.Email, named) {
		return nil
	}
	standing := VerificationOf(before)
	verified := emailverification.After(standing, emailverification.Write{
		Said: patch.Set(emailverifiedvia.Person), Captured: proof.Captured(), At: m.now(),
	})
	if optional.Equal(standing, verified) {
		return nil
	}
	q := s.Contact().UpdateOneID(before.ID)
	WriteVerification(q, before, verified)
	_, err := (contactWrite{module: m, origin: intakemetrics.OriginInstance, record: true}).save(ctx, s, before, q.Save, Core{})
	return err
}
