package contacts

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/usertarget"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

var _ = db.Declare(
	db.Fault("contacts_user_id_workspace_id", "a User's write goes to the Contact that refers to the User, if the Workspace has one"),
)

// userSubjectPrefix keeps a User's id apart from the ids of another service tracked into the same
// Workspace (ADR 0231).
const userSubjectPrefix = "user:"

// ErrUserTargetChanged fails a User's write whose Contact was changed between the choice of it and its
// lock, so that it is no longer the one the User's keys name. The caller's retry chooses anew.
var ErrUserTargetChanged = errors.New("contacts: the contact chosen for the user changed before it was locked")

// userSubjectID is the subject_id that stands for the User.
func userSubjectID(userID int64) string { return userSubjectPrefix + strconv.FormatInt(userID, 10) }

// UserContact is one of the Instance's Users as their Contact is written (ADR 0231).
type UserContact struct {
	UserID int64
	Name   string
	// ProvenEmail is the User's address once they proved it theirs, nil until then: the Contact is
	// given no address nobody proved.
	ProvenEmail *string
}

// UpsertUserIn writes the Contact of the User in the transaction s is bound to, as a write the
// customer's server vouches for (ADR 0265), and creates it, as a Data source does, when the
// Workspace has none. The write goes to the Contact that refers to the User, else to the one with
// the subject_id `user:<id>`, else to the one that holds the address and no identity of its own, and never
// to one that refers to another User. A key another Contact holds is left out, and for the address the
// Result carries WarningKeysNameTwoContacts. The User's name, which is one field, goes into
// the first name, and the last name stays as the Contact has it.
// It fails with ErrUserTargetChanged when the Contact stopped being that one before it was locked.
func (m *Module) UpsertUserIn(ctx context.Context, s *scoped.Scoped, user UserContact) (Result, error) {
	subjectID := userSubjectID(user.UserID)
	in := UpsertInput{SubjectID: &subjectID, Email: user.ProvenEmail, userID: user.UserID}.Proven(true)
	if user.ProvenEmail != nil {
		in.EmailVerified = EmailVerifiedByServer(new(true))
	}
	in.FirstName = patch.Set(user.Name)
	return m.UpsertIn(ctx, s, createdvia.DataSource, in)
}

// UpdateUserIn writes the Contact contactID of the User as UpsertUserIn does, and creates none:
// it is ent's NotFoundError for a Contact that is gone, erased or merged since it was listed. The
// row is locked first, so an Erasure under way is waited for, and one that comes after waits.
func (m *Module) UpdateUserIn(ctx context.Context, s *scoped.Scoped, contactID int64, user UserContact) (Result, error) {
	if _, err := m.locks.Lock(ctx, s, contactID); err != nil {
		return Result{}, err
	}
	return m.UpsertUserIn(ctx, s, user)
}

// userTarget is the Contact a User's write goes to, nil for a new one, with the write as it may be
// made to it, and whether the address was left out as another identity's (usertarget.Choose).
func userTarget(ctx context.Context, s *scoped.Scoped, in UpsertInput) (*ent.Contact, UpsertInput, bool, error) {
	keys, _ := aliasKeys(in.keys())
	rows, err := s.Contact().Query().Where(contact.Or(append(keys, contact.UserID(in.userID))...)).All(ctx)
	if err != nil {
		return nil, in, false, err
	}
	choice := in.chooseUserTarget(rows...)
	if choice.LeavesSubjectID {
		in.SubjectID = nil
	}
	if choice.LeavesAddress {
		in = in.withoutEmail()
	}
	target, _ := lo.Find(rows, func(c *ent.Contact) bool { return c.ID == choice.ContactID })
	return target, in, choice.LeavesAddress, nil
}

// chooseUserTarget is which of rows the write of a User goes to (usertarget.Choose).
func (in UpsertInput) chooseUserTarget(rows ...*ent.Contact) usertarget.Choice {
	address := emailOf(in.Email)
	named := lo.Map(rows, func(c *ent.Contact, _ int) usertarget.Named {
		return usertarget.Named{
			ID: c.ID, UserID: lo.FromPtr(c.UserID), SubjectID: lo.FromPtr(c.SubjectID),
			HoldsAddress: address != nil && c.Email != nil && *c.Email == *address,
		}
	})
	return usertarget.Choose(usertarget.User{ID: in.userID, SubjectID: userSubjectID(in.userID)}, named)
}

// checkUserTarget is ErrUserTargetChanged when the write is a User's and locked, the Contact chosen for it
// before its lock, is no longer one it may go to. Any other write passes.
func (in UpsertInput) checkUserTarget(locked *ent.Contact) error {
	if in.userID != 0 && in.chooseUserTarget(locked).ContactID != locked.ID {
		return ErrUserTargetChanged
	}
	return nil
}

// UserConsentAppliedIn keeps on the User's Contact when they gave the answer on the operator's mailings
// that was applied to an address it holds (ADR 0231), in the transaction s is bound to.
func (m *Module) UserConsentAppliedIn(ctx context.Context, s *scoped.Scoped, contactID int64, answeredAt time.Time) error {
	return s.Contact().UpdateOneID(contactID).SetUserConsentAppliedAt(answeredAt).Exec(ctx)
}

// refersTo reports whether c refers to the User the write is of.
func (in UpsertInput) refersTo(c *ent.Contact) bool {
	return in.userID != 0 && c.UserID != nil && *c.UserID == in.userID
}

// OfUserIn lists the Contacts that refer to the User, in every Workspace that holds one, in the
// order of their ids: what the User's deletion erases first.
func (m *Module) OfUserIn(ctx context.Context, unscoped *scoped.Unscoped, userID int64) ([]*ent.Contact, error) {
	return unscoped.Contact.Query().Where(contact.UserID(userID)).Order(contact.ByID()).All(ctx)
}
