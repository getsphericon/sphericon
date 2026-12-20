package signinjoin

// JoinFacts is what the domain-join decision rests on about the Workspace whose verified Join
// domain equals the address's domain, read before it is made (ADR 0051). Only an address proven in
// this very step (stamped from empty) is weighed at all, and only on a domain a Workspace holds:
// ApplyDomainJoinIn is called on such a proof and finds the holder first. The decision is a pure
// function of the facts, so every branch is tested on its inputs alone, and what the join writes
// is ApplyDomainJoinIn's.
type JoinFacts struct {
	// SwitchOn: that Workspace's domain join is switched on.
	SwitchOn bool
	// Suspended: that Workspace is suspended.
	Suspended bool
	// InDeletion: that Workspace is in its deletion window.
	InDeletion bool
	// HasMembership: the User already has a Membership in that Workspace, of any Role.
	HasMembership bool
	// Deactivated: that Membership is deactivated (ADR 0318); only a Reactivation brings it back.
	Deactivated bool
}

// JoinOutcome is what the proof of an address does about domain join.
type JoinOutcome int

const (
	// JoinNothing: no Membership is created; the Reason says why.
	JoinNothing JoinOutcome = iota
	// JoinAsMember: the User becomes a `member` of the Workspace, source `domain`.
	JoinAsMember
)

// JoinReason is why nothing was joined.
type JoinReason string

const (
	JoinReasonSwitchOff       JoinReason = "switch_off"
	JoinReasonWorkspaceFrozen JoinReason = "workspace_frozen"
	JoinReasonAlreadyMember   JoinReason = "already_member"
	// JoinReasonDeactivated: the User's Membership is deactivated, which a Domain join never undoes (ADR 0318).
	JoinReasonDeactivated JoinReason = "deactivated"
)

// JoinDecision is an outcome with the Reason of a refusal.
type JoinDecision struct {
	Outcome JoinOutcome
	Reason  JoinReason
}

// DecideJoin is the one domain-join decision about the Workspace holding the domain of an
// address proven now: the User joins only while its switch is on and it is neither suspended nor
// in its deletion window, and only without a Membership already; a Deactivated member never joins
// again by their address (ADR 0318).
func DecideJoin(f JoinFacts) JoinDecision {
	switch {
	case !f.SwitchOn:
		return JoinDecision{Reason: JoinReasonSwitchOff}
	case f.Suspended || f.InDeletion:
		return JoinDecision{Reason: JoinReasonWorkspaceFrozen}
	case f.HasMembership && f.Deactivated:
		return JoinDecision{Reason: JoinReasonDeactivated}
	case f.HasMembership:
		return JoinDecision{Reason: JoinReasonAlreadyMember}
	default:
		return JoinDecision{Outcome: JoinAsMember}
	}
}
