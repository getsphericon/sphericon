package userdeletion_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

func deleteActor(t *testing.T, env *testhelper.TestEnv, id int64) testhelper.Writer {
	t.Helper()
	return testhelper.Writer{Name: "delete", Run: func() error {
		// test writes: deletion races the same User's action.
		return testhelper.Module[*userdeletion.UseCase](env).Delete(t.Context(), id, users.IdentityProof{ProofAt: time.Now()})
	}}
}

// Queue the action first at the Owner row. A deletion that can take the acting User before it
// queues here closes a cycle when the action writes the foreign key to that User.
func TestDeletingTheActingOwnerWaitsForTheirAction(t *testing.T) {
	const owner = fixtures.InitechCoOwnerOwenID
	actor := events.SessionActor(owner, "Owen")
	for name, act := range map[string]func(*testing.T, *testhelper.TestEnv, *ent.Scoped) error{
		"deactivate": func(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped) error {
			t.Helper()
			caller := memberships.Caller{Membership: &ent.Membership{UserID: owner, Role: memberrole.Owner}, Actor: actor}
			// test writes: deactivated_by references the acting Owner.
			_, err := testhelper.Module[*teammembers.UseCase](env).Deactivate(t.Context(), s, caller, fixtures.InitechAdminMembershipID)
			return err
		},
		"join link": func(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped) error {
			t.Helper()
			// test writes: the link's creator is the deleting Owner.
			_, err := testhelper.Module[*joinlinks.Module](env).Create(t.Context(), s, actor, joinlinks.CreateInput{CreatorID: owner})
			return err
		},
		"invite": func(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped) error {
			t.Helper()
			// test writes: the Invitation's author is the deleting Owner.
			_, err := testhelper.Module[*invitations.Module](env).Invite(t.Context(), s, actor, invitations.InviteInput{InvitedBy: owner, Emails: []string{"next@example.com"}, Role: memberrole.InvitedMember})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			s := env.DB.Scoped(fixtures.InitechID)
			release := env.HoldOpen(t, s, func(ts *ent.Scoped) error {
				_, err := ts.Membership().Query().Where(memberships.OwnerRole()).ForUpdate().IDs(t.Context())
				return err
			})
			errs := env.QueueBehind(t, release, testhelper.Writer{Name: name, Run: func() error { return act(t, env, s) }}, deleteActor(t, env, owner))
			require.NoError(t, errs[name])
			require.NoError(t, errs["delete"])
		})
	}
}

func TestDeletingTheActingOrganizationOwnerWaitsForTakingOwnership(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	const id = fixtures.OutsiderOscarID
	// test writes: this Owner takes a Workspace they have never joined, so a Membership is inserted.
	env.AddOrganizationOwner(t, fixtures.InitechID, id)
	ws, err := env.DB.Workspace.Get(t.Context(), fixtures.InitechID)
	require.NoError(t, err)
	caller := organizations.Caller{OrganizationID: *ws.OrganizationID, UserID: id, Role: organizationrole.Owner, Actor: events.SessionActor(id, "Oscar")}
	errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(caller.OrganizationID), testhelper.Writer{Name: "take", Run: func() error {
		// test writes: taking ownership races the Owner's own deletion.
		return testhelper.Module[*organizations.Module](env).TakeOwnership(t.Context(), caller, ws.ID)
	}}, deleteActor(t, env, id))
	require.NoError(t, errs["take"])
	require.NoError(t, errs["delete"])
}
