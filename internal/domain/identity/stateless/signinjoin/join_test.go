package signinjoin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
)

// everythingAllows is the one set of facts that joins; each branch test breaks one fact.
func everythingAllows() signinjoin.JoinFacts {
	return signinjoin.JoinFacts{SwitchOn: true}
}

func TestDecideJoinAWorkspaceWithTheSwitchOnJoins(t *testing.T) {
	got := signinjoin.DecideJoin(everythingAllows())

	assert.Equal(t, signinjoin.JoinDecision{Outcome: signinjoin.JoinAsMember}, got)
}

func TestDecideJoinASwitchedOffWorkspaceAdmitsNobody(t *testing.T) {
	facts := everythingAllows()
	facts.SwitchOn = false

	got := signinjoin.DecideJoin(facts)

	assert.Equal(t, signinjoin.JoinDecision{Reason: signinjoin.JoinReasonSwitchOff}, got)
}

func TestDecideJoinASuspendedWorkspaceAdmitsNobody(t *testing.T) {
	facts := everythingAllows()
	facts.Suspended = true

	got := signinjoin.DecideJoin(facts)

	assert.Equal(t, signinjoin.JoinDecision{Reason: signinjoin.JoinReasonWorkspaceFrozen}, got)
}

func TestDecideJoinAWorkspaceInItsDeletionWindowAdmitsNobody(t *testing.T) {
	facts := everythingAllows()
	facts.InDeletion = true

	got := signinjoin.DecideJoin(facts)

	assert.Equal(t, signinjoin.JoinDecision{Reason: signinjoin.JoinReasonWorkspaceFrozen}, got)
}

func TestDecideJoinAMemberOfAnyRoleIsNotJoinedAgain(t *testing.T) {
	facts := everythingAllows()
	facts.HasMembership = true

	got := signinjoin.DecideJoin(facts)

	assert.Equal(t, signinjoin.JoinDecision{Reason: signinjoin.JoinReasonAlreadyMember}, got)
}

func TestDecideJoinADeactivatedMemberIsNeverJoinedAgain(t *testing.T) {
	facts := everythingAllows()
	facts.HasMembership = true
	facts.Deactivated = true

	got := signinjoin.DecideJoin(facts)

	assert.Equal(t, signinjoin.JoinDecision{Reason: signinjoin.JoinReasonDeactivated}, got)
}

func TestDecideJoinJoinsExactlyWhenEveryFactAllows(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawJoinFacts(t)

		got := signinjoin.DecideJoin(facts)

		allows := facts.SwitchOn && !facts.Suspended && !facts.InDeletion && !facts.HasMembership
		require.Equal(t, allows, got.Outcome == signinjoin.JoinAsMember)
	})
}

func TestDecideJoinNamesAReasonExactlyWhenItJoinsNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		got := signinjoin.DecideJoin(drawJoinFacts(t))

		require.Equal(t, got.Outcome == signinjoin.JoinNothing, got.Reason != "")
	})
}

func drawJoinFacts(t *rapid.T) signinjoin.JoinFacts {
	return signinjoin.JoinFacts{
		SwitchOn:      rapid.Bool().Draw(t, "switchOn"),
		Suspended:     rapid.Bool().Draw(t, "suspended"),
		InDeletion:    rapid.Bool().Draw(t, "inDeletion"),
		HasMembership: rapid.Bool().Draw(t, "hasMembership"),
		Deactivated:   rapid.Bool().Draw(t, "deactivated"),
	}
}
