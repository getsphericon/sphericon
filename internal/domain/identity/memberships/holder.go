package memberships

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// RequireMemberIn reads User userID's Membership of the Workspace ts again, inside the transaction
// ts is bound to, and refuses as Require does unless they have access and their Role holds p. It is
// for a write that rests on a member's right: the Admission decided it before the transaction, and
// it may have been taken away since. The row is locked for share until the transaction ends, so a
// change of the Membership waits for the write and then sees what it made. It returns the Role read.
func (ms *Module) RequireMemberIn(ctx context.Context, ts *scoped.Scoped, userID int64, p Permission) (memberrole.Role, error) {
	m, err := ts.Membership().Query().
		Where(membership.UserID(userID), access.Active()).
		ForShare().
		Only(ctx)
	if ent.IsNotFound(err) {
		// No Membership with access holds no Permission.
		return "", Require("", p)
	}
	if err != nil {
		return "", err
	}
	return m.Role, Require(m.Role, p)
}

// HoldManagerIn holds the acting User before the Memberships of a change that
// references them. RequireMemberIn still checks their right under the Membership lock.
func (ms *Module) HoldManagerIn(ctx context.Context, ts *scoped.Scoped, id int64) error {
	u, err := ms.bus.UnscopedIn(ts)
	if err != nil {
		return err
	}
	_, err = NewUserHold().KeyShare(ctx, u.User, id)
	if ent.IsNotFound(err) {
		return Require("", PermMembersManage)
	}
	return err
}
