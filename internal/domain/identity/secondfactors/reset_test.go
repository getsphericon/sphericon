package secondfactors_test

import (
	"cmp"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// janeResets is Jane, the Owner of Globex alone, resetting a member's Second factor as actor.
func janeResets(actor events.Actor) memberships.Caller {
	return memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.OwnerJaneID}}}}
}

// olga is Olga's actor: she owns Ollivanders and Gringotts, the two Workspaces of Reese.
var olga = events.Actor{Kind: events.ActorUser, ID: "olga", Name: "Olga"}

// olgaResets is Olga resetting a member's Second factor from Ollivanders.
func olgaResets() memberships.Caller {
	return memberships.Caller{Actor: olga, Membership: &ent.Membership{Role: memberrole.Owner, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.ResetOwnerOlgaID}}}}
}

// resetReese is a reset of Reese's Second factor from Ollivanders by caller.
func resetReese(t *testing.T, env *testhelper.TestEnv, caller memberships.Caller) error {
	t.Helper()
	// test writes: Reset is the operation under test: every caller asserts the refusal or the state it leaves
	return testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(t.Context(), env.DB.Scoped(fixtures.OllivandersID), fixtures.OllivandersReeseMembershipID, caller)
}

// resetEntries are the published `user.second_factor_reset` Audit entries, oldest Workspace first.
func resetEntries(t *testing.T, env *testhelper.TestEnv) []*events.AuditEntry {
	t.Helper()
	got := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == auditaction.UserSecondFactorReset
	})
	slices.SortFunc(got, func(a, b *events.AuditEntry) int { return cmp.Compare(a.WorkspaceID, b.WorkspaceID) })
	return got
}

// Nobody resets their own Second factor as a member's: they disable it in their account, which
// takes a password and a code. Nothing changes.
func TestResetOfTheCallersOwnSecondFactorIsRefused(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()
	jane := janeResets(events.Actor{Kind: events.ActorUser, ID: "2"})
	jane.Membership.UserID = fixtures.OwnerJaneID
	// test writes: Sam becomes an Owner, so that the refusal is for the reset of their own factor
	_, err := testhelper.Module[*teammembers.UseCase](env).ChangeRole(ctx, env.DB.Scoped(fixtures.GlobexID), jane, memberships.ChangeRoleInput{ID: fixtures.GlobexSamMembershipID, Role: memberrole.Owner})
	require.NoError(t, err)
	sam := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "9"}, Membership: &ent.Membership{Role: memberrole.Owner, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.SecondFactorSamID}}}}

	err = testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(ctx, env.DB.Scoped(fixtures.GlobexID), fixtures.GlobexSamMembershipID, sam)

	require.ErrorIs(t, err, memberships.ErrResetOwnSecondFactor)
	st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
}

func TestResetClearsTheFactorAndEndsEverySession(t *testing.T) {
	env, c := setup(t)
	ctx := t.Context()
	session := env.SiteToken(t, fixtures.SecondFactorReeseEmail, nil)

	err := resetReese(t, env, olgaResets())
	require.NoError(t, err)

	st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorReeseID)
	require.NoError(t, err)
	assert.Equal(t, secondfactors.Status{}, st)
	code, err := totp.GenerateCode(fixtures.ReeseSecondFactorTotpSecret, c.Now())
	require.NoError(t, err)
	_, err = verify(t, env, fixtures.SecondFactorReeseID, code)
	require.ErrorIs(t, err, secondfactors.ErrNotActive)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/ui/workspaces", nil)
	req.AddCookie(testhelper.RequestCookie("JWT", session))
	env.Server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// The factor is the User's, so a reset is recorded in every Workspace of theirs, not only where
// it was made (ADR 0177).
func TestResetIsAuditedInEveryWorkspaceOfTheMember(t *testing.T) {
	env, _ := setup(t)

	err := resetReese(t, env, olgaResets())
	require.NoError(t, err)

	got := resetEntries(t, env)
	workspaces := lo.Map(got, func(e *events.AuditEntry, _ int) int64 { return e.WorkspaceID })
	require.Equal(t, []int64{fixtures.OllivandersID, fixtures.GringottsID}, workspaces, "Reese belongs to Ollivanders and Gringotts")
	for _, e := range got {
		assert.Equal(t, "Olga", e.Actor.Name)
		assert.Equal(t, "user", e.TargetType)
		assert.Equal(t, "Reese", e.TargetName)
	}
}

// The member learns of the reset from a mail, whoever made it and wherever (ADR 0177).
func TestResetMailsTheMember(t *testing.T) {
	env, _ := setup(t)

	err := resetReese(t, env, olgaResets())
	require.NoError(t, err)

	sent := env.SystemMail.Messages()
	recipients := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.SecondFactorReeseEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "two-factor authentication of your Sphericon account was reset")
	assert.Contains(t, sent[0].Text, "every session of yours has ended")
}

// An Admin of both of the member's Workspaces may reset their Second factor.
func TestAnAdminOfEveryWorkspaceOfTheMemberResetsIt(t *testing.T) {
	env, _ := setup(t)
	abe := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "abe"}, Membership: &ent.Membership{Role: memberrole.Admin, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.ResetAdminAbeID}}}}

	err := resetReese(t, env, abe)
	require.NoError(t, err)

	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.SecondFactorReeseID)
	require.NoError(t, err)
	assert.False(t, st.Enabled)
}

// A caller who is no member of another Workspace of the member may not reset the factor that guards
// the member there: nothing changes, nothing is recorded and nobody is mailed (ADR 0177).
func TestResetIsRefusedWhenTheCallerIsNoMemberOfAnotherWorkspaceOfTheMember(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()
	before := env.DB.User.GetX(ctx, fixtures.SecondFactorSamID)

	err := testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(ctx, env.DB.Scoped(fixtures.GlobexID), fixtures.GlobexSamMembershipID, janeResets(events.Actor{Kind: events.ActorUser, ID: "2"}))

	require.ErrorIs(t, err, memberships.ErrSecondFactorResetElsewhere, "Sam also belongs to Umbrella, where Jane is no member")
	st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
	after := env.DB.User.GetX(ctx, fixtures.SecondFactorSamID)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch, "no session ends")
	entries := resetEntries(t, env)
	assert.Empty(t, entries)
	assert.Empty(t, env.SystemMail.Messages())
}

// A caller who is a plain member of another Workspace of the member holds no right to reset it
// there (ADR 0177).
func TestResetIsRefusedWhenTheCallerIsAPlainMemberOfAnotherWorkspaceOfTheMember(t *testing.T) {
	env, _ := setup(t)
	abe := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "abe"}, Membership: &ent.Membership{Role: memberrole.Admin, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.DemotedAbeID}}}}

	err := testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(t.Context(), env.DB.Scoped(fixtures.DomDemotedAbeHereID), fixtures.DemotedReeseHereMembershipID, abe)

	require.ErrorIs(t, err, memberships.ErrSecondFactorResetElsewhere)
	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.DemotedReeseID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
}

// In another Workspace of the member the caller needs the same right as in this one: an Admin does
// not reset the factor of a member who is an Owner there (ADR 0177).
func TestResetIsRefusedWhenTheMemberIsAnOwnerOfAnotherWorkspaceTheCallerOnlyAdministers(t *testing.T) {
	env, _ := setup(t)
	abe := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "abe"}, Membership: &ent.Membership{Role: memberrole.Admin, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.OwnedAbeID}}}}

	err := testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(t.Context(), env.DB.Scoped(fixtures.DomOwnedReeseHereID), fixtures.OwnedReeseHereMembershipID, abe)

	require.ErrorIs(t, err, memberships.ErrSecondFactorResetElsewhere)
	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnedReeseID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
}

func TestResetWithoutASecondFactorChangesNothing(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()
	const admin = fixtures.AdminAliceID
	before, err := env.DB.User.Get(ctx, admin)
	require.NoError(t, err)
	john := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "1"}, Membership: &ent.Membership{Role: memberrole.Owner, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.OwnerJohnID}}}}

	err = testhelper.Module[*secondfactors.WorkspaceFactors](env).Reset(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.AcmeAdminMembershipID, john)
	require.ErrorIs(t, err, secondfactors.ErrNothingToReset)

	after, err := env.DB.User.Get(ctx, admin)
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch, "no session ends")
}

func TestStaffResetIsAuditedInEveryWorkspaceOfTheUser(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()

	before := env.DB.User.GetX(ctx, fixtures.SecondFactorSamID)

	require.NoError(t, testhelper.Module[*secondfactors.Module](env).ResetByStaff(ctx, "Sam@Globex.test"), "the email is matched whatever its case")

	st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.False(t, st.Enabled)
	factor := env.DB.SecondFactor.GetX(ctx, fixtures.SamSecondFactorID)
	assert.Nil(t, factor.ConfirmedAt)
	assert.Empty(t, factor.SecretEncrypted)
	assert.Greater(t, env.DB.User.GetX(ctx, fixtures.SecondFactorSamID).SessionEpoch, before.SessionEpoch, "every session ends")
	got := resetEntries(t, env)
	workspaces := lo.Map(got, func(e *events.AuditEntry, _ int) int64 { return e.WorkspaceID })
	require.Equal(t, []int64{fixtures.GlobexID, fixtures.UmbrellaID}, workspaces, "Sam belongs to Globex and Umbrella")
	for _, e := range got {
		assert.Equal(t, events.ActorStaff, e.Actor.Kind)
	}
	sent := env.SystemMail.Messages()
	recipients := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.SecondFactorSamEmail}, recipients, "Sam is told of the reset")
}

func TestStaffResetOfAUserWithNothingToClearChangesNothing(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()
	require.NoError(t, testhelper.Module[*secondfactors.Module](env).ResetByStaff(ctx, fixtures.SecondFactorSamEmail))

	err := testhelper.Module[*secondfactors.Module](env).ResetByStaff(ctx, fixtures.SecondFactorSamEmail)

	require.ErrorIs(t, err, secondfactors.ErrNothingToReset)
}

func TestStaffResetOfAnUnknownEmailNamesIt(t *testing.T) {
	env, _ := setup(t)

	err := testhelper.Module[*secondfactors.Module](env).ResetByStaff(t.Context(), "nobody@app-2fa-reset.test")

	require.ErrorContains(t, err, `user "nobody@app-2fa-reset.test"`)
	require.True(t, ent.IsNotFound(err))
}

func TestStaffResetOfTextThatIsNoAddressFindsNoUser(t *testing.T) {
	env, _ := setup(t)

	err := testhelper.Module[*secondfactors.Module](env).ResetByStaff(t.Context(), "not an address")

	require.ErrorIs(t, err, secondfactors.ErrNoSuchUser)
	require.ErrorContains(t, err, `user "not an address"`)
}

func TestLifecycleResetCancelsPendingEnrollment(t *testing.T) {
	env, _ := setup(t)
	_, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	before, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)

	err = testhelper.Module[*secondfactors.Module](env).ResetByStaff(t.Context(), fixtures.OwnerJohnEmail)

	require.NoError(t, err)
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.False(t, status.Pending)
	assert.False(t, status.Enabled)
	after, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch+1, after.SessionEpoch)
}

func TestLifecycleResetNeverReusesAnEnrollmentIdentity(t *testing.T) {
	env, c := setup(t)
	first, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	err = testhelper.Module[*secondfactors.Module](env).ResetByStaff(t.Context(), fixtures.OwnerJohnEmail)
	require.NoError(t, err)
	second, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	assert.Greater(t, second.ID, first.ID)
	code, err := totp.GenerateCode(second.Secret, c.Now())
	require.NoError(t, err)

	_, err = testhelper.Module[*secondfactors.SelfService](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})

	require.ErrorIs(t, err, secondfactors.ErrEnrollmentChanged)
}

// A confirmation queued behind a reset finds the sessions it was asked on ended by it.
func TestLifecycleConfirmationCannotUndoAReset(t *testing.T) {
	r := newFactorRace(t)
	john := r.client.User.GetX(t.Context(), fixtures.OwnerJohnID)
	proof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	first, err := r.self.StartEnrollment(t.Context(), john, proof)
	require.NoError(t, err)
	code := enrollmentCode(t, first.Secret, r.now)
	ready, release := r.pause(t, clearsFactor)
	reset := make(chan error, 1)
	go func() { reset <- r.factors.ResetByStaff(t.Context(), fixtures.OwnerJohnEmail) }()
	testhelper.Receive(t, ready, "the reset ended John's sessions and holds the User row")

	errs := r.env.QueueBehind(t, release, testhelper.Writer{Name: "a confirmation", Run: func() error {
		_, err := r.self.ConfirmEnrollment(t.Context(), john, secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: proof})
		return err
	}})

	done := testhelper.Receive(t, reset, "the reset finished")
	require.NoError(t, done)
	require.ErrorIs(t, errs["a confirmation"], users.ErrSessionEnded)
	status, err := r.factors.Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.False(t, status.Enabled)
	assert.False(t, status.Pending)
	assert.Zero(t, status.RecoveryCodesRemaining)
}

// clearsFactor is the factor's write of a reset, after the bump of the User's session epoch.
func clearsFactor(m ent.Mutation) bool {
	f, ok := m.(*ent.SecondFactorMutation)
	return ok && f.SecretEncryptedCleared()
}

// A regeneration spends its code with the User row locked, so it runs before a reset or after it: after
// it, on the User as loaded before, the session it was checked for has ended.
func TestLifecycleRegenerationCannotRecreateCodesAfterReset(t *testing.T) {
	r := newFactorRace(t)
	before := r.client.User.GetX(t.Context(), fixtures.SecondFactorSamID)
	err := r.factors.ResetByStaff(t.Context(), fixtures.SecondFactorSamEmail)
	require.NoError(t, err)

	_, stale := r.self.RegenerateRecoveryCodes(t.Context(), before, secondfactors.CodeInput{Proof: users.IdentityProof{Password: fixtures.SecondFactorSamPassword}, Code: fixtures.SecondFactorSamRecoveryCode})

	require.ErrorIs(t, stale, users.ErrSessionEnded)
	f, err := r.client.SecondFactor.Query().Where(secondfactor.UserID(fixtures.SecondFactorSamID)).Only(t.Context())
	require.NoError(t, err)
	assert.Empty(t, f.SecretEncrypted)
	codes, err := r.client.RecoveryCode.Query().Where(recoverycode.UserID(fixtures.SecondFactorSamID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, codes)
}

// A reset queued behind a confirmation waits for it and clears the factor it confirmed.
func TestLifecycleAResetQueuedBehindAConfirmationClearsItsFactor(t *testing.T) {
	r := newFactorRace(t)
	paz := r.client.User.GetX(t.Context(), fixtures.PendingPazID)
	code := enrollmentCode(t, fixtures.PendingPazSecondFactorTotpSecret, r.now)
	ready, release := r.pause(t, endsSessions)
	confirmed := make(chan error, 1)
	go func() {
		_, err := r.self.ConfirmEnrollment(t.Context(), paz, secondfactors.ConfirmInput{EnrollmentID: 1, Code: code, Proof: users.IdentityProof{Password: fixtures.PendingPazPassword}})
		confirmed <- err
	}()
	testhelper.Receive(t, ready, "the confirmation holds the User row")

	errs := r.env.QueueBehind(t, release, testhelper.Writer{Name: "a reset", Run: func() error {
		return r.factors.ResetByStaff(t.Context(), fixtures.PendingPazEmail)
	}})

	confirmation := testhelper.Receive(t, confirmed, "the confirmation finished")
	require.NoError(t, confirmation)
	require.NoError(t, errs["a reset"])
	status, err := r.factors.Status(t.Context(), fixtures.PendingPazID)
	require.NoError(t, err)
	assert.Equal(t, secondfactors.Status{}, status)
}

// A transaction that holds the User only against a deletion does not hold up a reset.
func TestAResetDoesNotWaitForATransactionThatHoldsTheUser(t *testing.T) {
	r := newFactorRace(t)
	release := r.env.HoldOpen(t, r.env.Unscoped.Scoped(fixtures.GlobexID), func(ts *ent.Scoped) error {
		_, err := testhelper.Module[*users.Module](r.env).HoldIn(t.Context(), ts, fixtures.SecondFactorSamID)
		return err
	})
	reset := make(chan error, 1)

	go func() { reset <- r.factors.ResetByStaff(t.Context(), fixtures.SecondFactorSamEmail) }()

	done := testhelper.Receive(t, reset, "the reset finishes while the User is held")
	release()
	require.NoError(t, done)
	status, err := r.factors.Status(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.False(t, status.Enabled)
}

// A reset takes the member's User row before the caller's Membership, the order of the member's own
// deletion, which locks the Owners of their Workspaces: the deletion commits, and the reset behind it
// finds no member.
func TestAResetAndTheDeletionOfTheMemberTakeTurns(t *testing.T) {
	r := newFactorRace(t)
	release := r.env.HoldOpen(t, r.env.Unscoped.Scoped(fixtures.OllivandersID), func(ts *ent.Scoped) error {
		u, err := r.env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		_, err = u.User.Query().Where(user.ID(fixtures.SecondFactorReeseID)).ForUpdate().Only(t.Context())
		return err
	})

	errs := r.env.QueueBehind(t, release,
		testhelper.Writer{Name: "deletion", Run: func() error {
			// test writes: the deletion is one of the two operations that race
			return testhelper.Module[*userdeletion.UseCase](r.env).Delete(t.Context(), fixtures.SecondFactorReeseID, users.IdentityProof{ProofAt: r.now})
		}},
		testhelper.Writer{Name: "reset", Run: func() error { return resetReese(t, r.env, olgaResets()) }},
	)

	require.NoError(t, errs["deletion"])
	require.ErrorIs(t, errs["reset"], memberships.ErrMemberNotFound)
}

// The right to reset is read where it is used: an Admin whose Role is lowered while their reset waits
// for the member's User row is refused.
func TestAResetIsRefusedForACallerWhoseRoleIsLoweredWhileItWaits(t *testing.T) {
	r := newFactorRace(t)
	release := r.env.HoldOpen(t, r.env.Unscoped.Scoped(fixtures.OllivandersID), func(ts *ent.Scoped) error {
		u, err := r.env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		if _, err := u.User.Query().Where(user.ID(fixtures.SecondFactorReeseID)).ForUpdate().Only(t.Context()); err != nil {
			return err
		}
		// test writes: the Role is lowered between the request and the check the test asserts
		return ts.Membership().UpdateOneID(fixtures.OllivandersAbeMembershipID).SetRole(memberrole.Member).Exec(t.Context())
	})
	abe := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser, ID: "abe"}, Membership: &ent.Membership{Role: memberrole.Admin, Edges: ent.MembershipEdges{User: &ent.User{ID: fixtures.ResetAdminAbeID}}}}

	errs := r.env.QueueBehind(t, release, testhelper.Writer{Name: "reset", Run: func() error { return resetReese(t, r.env, abe) }})

	require.ErrorIs(t, errs["reset"], memberships.Refusal(memberships.PermSecondFactorManage))
	status, err := r.factors.Status(t.Context(), fixtures.SecondFactorReeseID)
	require.NoError(t, err)
	assert.True(t, status.Enabled)
}

// A reset of a User who holds only Passkeys has no factor row to write. One queued behind another
// waits on the User row and finds nothing left to clear, so the sessions do not end a second time.
func TestLifecycleAResetOfPasskeysAloneQueuedBehindAnotherChangesNothing(t *testing.T) {
	r := newFactorRace(t)
	before := r.client.User.GetX(t.Context(), fixtures.PasskeyPatID)
	ready, release := r.pause(t, endsSessions)
	first := make(chan error, 1)
	go func() { first <- r.factors.ResetByStaff(t.Context(), fixtures.PasskeyPatEmail) }()
	testhelper.Receive(t, ready, "the first reset checked Pat's Passkeys and holds the User row")

	errs := r.env.QueueBehind(t, release, testhelper.Writer{Name: "a second reset", Run: func() error {
		return r.factors.ResetByStaff(t.Context(), fixtures.PasskeyPatEmail)
	}})

	done := testhelper.Receive(t, first, "the first reset finished")
	require.NoError(t, done)
	require.ErrorIs(t, errs["a second reset"], secondfactors.ErrNothingToReset)
	assert.Equal(t, before.SessionEpoch+1, r.client.User.GetX(t.Context(), fixtures.PasskeyPatID).SessionEpoch, "the sessions end once")
	held, err := r.client.Passkey.Query().Where(passkey.UserID(fixtures.PasskeyPatID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, held)
}

// ClearFactorAndPasskeysIn drops a User's factor, Recovery codes and Passkeys whatever they hold, and a User who
// holds none of them is no error (ADR 0170).
func TestClearFactorAndPasskeysInDropsWhateverTheUserHolds(t *testing.T) {
	for name, userID := range map[string]int64{
		"a factor and its codes": fixtures.SecondFactorSamID,
		"passkeys alone":         fixtures.PasskeyPatID,
		"nothing":                fixtures.OwnerJohnID,
	} {
		t.Run(name, func(t *testing.T) {
			env, _ := setup(t)
			ctx := t.Context()

			_, err := testhelper.Module[*secondfactors.Module](env).ClearFactorAndPasskeysIn(ctx, env.DB, userID)

			require.NoError(t, err)
			st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, userID)
			require.NoError(t, err)
			assert.Equal(t, secondfactors.Status{}, st)
			codes, err := env.DB.RecoveryCode.Query().Where(recoverycode.UserID(userID)).IDs(ctx)
			require.NoError(t, err)
			assert.Empty(t, codes)
			held, err := env.DB.Passkey.Query().Where(passkey.UserID(userID)).Exist(ctx)
			require.NoError(t, err)
			assert.False(t, held)
		})
	}
}
