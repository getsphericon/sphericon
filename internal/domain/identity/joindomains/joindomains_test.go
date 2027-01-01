package joindomains_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

func setup(t *testing.T) (*testhelper.TestEnv, *joindomains.Module, *dnstest.Zone) {
	t.Helper()
	zone := dnstest.NewZone(t)
	env := testhelper.Setup(t, testhelper.WithTXTLookup(zone.LookupTXT))
	return env, joindomains.New(env.Unscoped, env.Bus, zone.LookupTXT, time.Now), zone
}

func acting(env *testhelper.TestEnv, workspaceID int64) *scoped.Scoped {
	return env.Bus.Act(scoped.New(env.DB, workspaceID), events.Actor{Kind: events.ActorUser, ID: "1", Name: "Owner"})
}

// A domain the Workspace already has is refused by joindomain_workspace_id_domain, and the
// Workspace keeps its one claim.
func TestAddRefusesADomainTheWorkspaceHas(t *testing.T) {
	env, m, _ := setup(t)
	s := acting(env, fixtures.AcmeID)

	_, err := m.Add(t.Context(), s, fixtures.JoinDomainPendingDomain)

	require.ErrorIs(t, err, joindomains.ErrAlreadyExists)
	claims, err := s.JoinDomain().Query().Where(joindomain.Domain(fixtures.JoinDomainPendingDomain)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.JoinDomainPendingID}, claims)
}

// Another Workspace that verifies the domain between the lookup of its holder and the write wins:
// joindomain_domain refuses the late one with ErrHeldElsewhere, and its claim stays pending.
func TestVerifyLosesToAWorkspaceThatVerifiedInBetween(t *testing.T) {
	env, m, zone := setup(t)
	claim, err := env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainGlobexHeldClaimID)
	require.NoError(t, err)
	record := joindomains.RecordOf(claim)
	// Only Globex publishes: Acme's hold is stale, so the domain moves to Globex.
	zone.PublishTXT(t, record.Host, record.Value)
	env.DB.Use(hook.If(heldAgainJustBefore, globexVerifies))
	s := acting(env, fixtures.GlobexID)

	_, err = m.Verify(t.Context(), s, fixtures.JoinDomainGlobexHeldClaimID)

	require.ErrorIs(t, err, joindomains.ErrHeldElsewhere)
	after, err := s.JoinDomain().Get(t.Context(), fixtures.JoinDomainGlobexHeldClaimID)
	require.NoError(t, err)
	assert.False(t, joindomains.Verified(after), "the late claim stays pending")
}

// A Recheck that read Acme's verification of held.test and found its record gone clears that
// verification only: while its lookup ran, the domain went to Globex and came back verified again,
// and the stale Recheck leaves the new verification in place.
func TestRecheckLeavesAVerificationMadeSinceItsRead(t *testing.T) {
	env, _, zone := setup(t)
	acme, globex := heldClaims(t, env)
	var m *joindomains.Module
	lookup := goneOnLookup(zone, joindomains.RecordOf(acme).Host, 1, func(ctx context.Context) error {
		return handedOverAndBack(ctx, t, env, zone, m, acme, globex)
	})
	m = joindomains.New(env.Unscoped, env.Bus, lookup, time.Now)

	flipped, err := m.Recheck(t.Context(), scoped.New(env.DB, acme.WorkspaceID), acme.ID)

	require.NoError(t, err)
	assert.False(t, flipped, "the stale Recheck reverts nothing")
	after := reread(t, env, acme)
	require.True(t, joindomains.Verified(after), "Acme's new verification stays")
	assert.True(t, after.VerifiedAt.After(*acme.VerifiedAt), "it is the verification made since the read")
}

// A hand-over clears only the holder's verification whose record it found gone: when Acme lost
// held.test and verified it again while Globex's Verify looked its record up, Acme keeps the new
// verification and Globex's claim is ErrHeldElsewhere.
func TestVerifyLeavesAHolderVerifiedAgainSinceItsRead(t *testing.T) {
	env, _, zone := setup(t)
	acme, globex := heldClaims(t, env)
	record := joindomains.RecordOf(globex)
	zone.PublishTXT(t, record.Host, record.Value)
	var m *joindomains.Module
	// Both claims share the record's host: Globex's Verify looks it up for its own token, then for
	// the holder's.
	lookup := goneOnLookup(zone, record.Host, 2, func(ctx context.Context) error {
		return revertedAndVerifiedAgain(ctx, t, env, zone, m, acme)
	})
	m = joindomains.New(env.Unscoped, env.Bus, lookup, time.Now)

	_, err := m.Verify(t.Context(), acting(env, fixtures.GlobexID), globex.ID)

	require.ErrorIs(t, err, joindomains.ErrHeldElsewhere)
	after := reread(t, env, acme)
	require.True(t, joindomains.Verified(after), "Acme's new verification stays")
	assert.True(t, after.VerifiedAt.After(*acme.VerifiedAt), "it is the verification made since the read")
}

// Two checks of one pending claim race: the one that reads the claim before the other verifies it
// is refused with lifecycle.ErrInvalidTransition (a 409, ADR 0046), not taken for a hold of another
// Workspace, and the domain stays as the first one verified it.
func TestVerifyThatReadTheClaimBeforeAConcurrentVerifyIsRefused(t *testing.T) {
	env, _, zone := setup(t)
	pending, err := env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainPendingID)
	require.NoError(t, err)
	record := joindomains.RecordOf(pending)
	zone.PublishTXT(t, record.Host, record.Value)
	var m *joindomains.Module
	lookup := racedLookup(zone, record.Host, 1, func(ctx context.Context) error {
		_, err := m.Verify(ctx, acting(env, fixtures.AcmeID), pending.ID)
		return err
	}, zone.LookupTXT)
	m = joindomains.New(env.Unscoped, env.Bus, lookup, time.Now)

	_, err = m.Verify(t.Context(), acting(env, fixtures.AcmeID), pending.ID)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	after := reread(t, env, pending)
	assert.True(t, joindomains.Verified(after), "the first check's verification stays")
}

// A check whose write comes after a concurrent one verified the claim is refused with
// lifecycle.ErrInvalidTransition (a 409, ADR 0046). The hook's stand-in for the concurrent check
// writes in the refused check's transaction and rolls back with it, so only the refusal is asserted.
func TestVerifyWhoseWriteLosesToAConcurrentVerifyIsRefused(t *testing.T) {
	env, m, zone := setup(t)
	pending, err := env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainPendingID)
	require.NoError(t, err)
	record := joindomains.RecordOf(pending)
	zone.PublishTXT(t, record.Host, record.Value)
	env.DB.Use(hook.If(verifiedOnceJustBefore(), pendingVerifies))

	_, err = m.Verify(t.Context(), acting(env, fixtures.AcmeID), pending.ID)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
}

// globexVerifies is the write that verifies Globex's claim of held.test.
func globexVerifies(_ context.Context, m ent.Mutation) bool {
	jm, ok := m.(*ent.JoinDomainMutation)
	if !ok {
		return false
	}
	id, exists := jm.ID()
	_, verifies := jm.VerifiedAt()
	return exists && verifies && id == fixtures.JoinDomainGlobexHeldClaimID
}

// heldAgainJustBefore is an ent hook on Globex's verifying write: Acme verifies held.test again
// first, as a concurrent check that found its record would.
func heldAgainJustBefore(next ent.Mutator) ent.Mutator {
	return hook.JoinDomainFunc(func(ctx context.Context, m *ent.JoinDomainMutation) (ent.Value, error) {
		// test writes: a concurrent check simulated inside a hook is the race under test
		if err := testhelper.UnscopedOf(m.Client()).JoinDomain.UpdateOneID(fixtures.JoinDomainAcmeHeldID).SetVerifiedAt(time.Now()).Exec(ctx); err != nil {
			return nil, err
		}
		return next.Mutate(ctx, m)
	})
}

// heldClaims are the two claims of held.test as the fixtures hold them: Acme's, verified, and
// Globex's, pending. Neither record is published.
func heldClaims(t *testing.T, env *testhelper.TestEnv) (acme, globex *ent.JoinDomain) {
	t.Helper()
	acme, err := env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainAcmeHeldID)
	require.NoError(t, err)
	globex, err = env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainGlobexHeldClaimID)
	require.NoError(t, err)
	return acme, globex
}

// reread is the claim's row as it is stored now.
func reread(t *testing.T, env *testhelper.TestEnv, claim *ent.JoinDomain) *ent.JoinDomain {
	t.Helper()
	row, err := env.Unscoped.JoinDomain.Get(t.Context(), claim.ID)
	require.NoError(t, err)
	return row
}

// goneOnLookup resolves through zone, but its nth lookup of host runs meanwhile first and then
// answers the record gone, as it was when that lookup was asked: a lookup that raced the writes of
// meanwhile.
func goneOnLookup(zone *dnstest.Zone, host string, nth int, meanwhile func(context.Context) error) domainname.TXTLookup {
	return racedLookup(zone, host, nth, meanwhile, func(_ context.Context, name string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	})
}

// racedLookup resolves through zone, but its nth lookup of host runs meanwhile first and then
// answers through answer.
func racedLookup(zone *dnstest.Zone, host string, nth int, meanwhile func(context.Context) error, answer domainname.TXTLookup) domainname.TXTLookup {
	lookups := 0
	return func(ctx context.Context, name string) ([]string, error) {
		if name != host+"." {
			return zone.LookupTXT(ctx, name)
		}
		lookups++
		if lookups != nth {
			return zone.LookupTXT(ctx, name)
		}
		if err := meanwhile(ctx); err != nil {
			return nil, err
		}
		return answer(ctx, name)
	}
}

// handedOverAndBack moves held.test from Acme to Globex and back through Verify: Globex publishes
// and takes it over, then Globex withdraws and Acme publishes and takes it back, verified anew.
func handedOverAndBack(ctx context.Context, t *testing.T, env *testhelper.TestEnv, zone *dnstest.Zone, m *joindomains.Module, acme, globex *ent.JoinDomain) error {
	t.Helper()
	globexRecord, acmeRecord := joindomains.RecordOf(globex), joindomains.RecordOf(acme)
	zone.PublishTXT(t, globexRecord.Host, globexRecord.Value)
	// test writes: Verify of Globex's domain is the first half of the handover the caller asserts
	if _, err := m.Verify(ctx, acting(env, fixtures.GlobexID), globex.ID); err != nil {
		return err
	}
	zone.WithdrawTXT(globexRecord.Host)
	zone.PublishTXT(t, acmeRecord.Host, acmeRecord.Value)
	// test writes: Verify of Acme's domain is the operation under test: the caller asserts it is refused after the handover
	_, err := m.Verify(ctx, acting(env, fixtures.AcmeID), acme.ID)
	return err
}

// revertedAndVerifiedAgain has a re-check revert Acme's held.test, whose record is not published,
// then Acme publish it and verify the domain anew.
func revertedAndVerifiedAgain(ctx context.Context, t *testing.T, env *testhelper.TestEnv, zone *dnstest.Zone, m *joindomains.Module, acme *ent.JoinDomain) error {
	t.Helper()
	// test writes: Recheck is the operation under test: the caller asserts the domain is unverified after it and verifies again
	if _, err := m.Recheck(ctx, scoped.New(env.DB, acme.WorkspaceID), acme.ID); err != nil {
		return err
	}
	record := joindomains.RecordOf(acme)
	zone.PublishTXT(t, record.Host, record.Value)
	// test writes: Verify is the operation under test: the caller asserts the domain verifies again after its recheck
	_, err := m.Verify(ctx, acting(env, fixtures.AcmeID), acme.ID)
	return err
}

// pendingVerifies is a write that verifies Acme's pending claim of eu.acme.com.
func pendingVerifies(_ context.Context, m ent.Mutation) bool {
	jm, ok := m.(*ent.JoinDomainMutation)
	if !ok {
		return false
	}
	id, exists := jm.ID()
	_, verifies := jm.VerifiedAt()
	return exists && verifies && id == fixtures.JoinDomainPendingID
}

// verifiedOnceJustBefore is an ent hook on the claim's verifying write: once, a concurrent check
// verifies the claim first.
func verifiedOnceJustBefore() ent.Hook {
	done := false
	return func(next ent.Mutator) ent.Mutator {
		return hook.JoinDomainFunc(func(ctx context.Context, m *ent.JoinDomainMutation) (ent.Value, error) {
			if done {
				return next.Mutate(ctx, m)
			}
			done = true
			// test writes: a concurrent check simulated inside a hook is the race under test
			if err := testhelper.UnscopedOf(m.Client()).JoinDomain.UpdateOneID(fixtures.JoinDomainPendingID).SetVerifiedAt(time.Now()).Exec(ctx); err != nil {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}
}

// A domain verified here is returned as it is: the table moves nothing, so Verify looks nothing
// up. Its record is not published, which a lookup would refuse.
func TestVerifyOfADomainVerifiedHereLooksNothingUp(t *testing.T) {
	env, m, _ := setup(t)
	s := acting(env, fixtures.AcmeID)
	before, err := s.JoinDomain().Get(t.Context(), fixtures.JoinDomainAcmeHeldID)
	require.NoError(t, err)

	got, err := m.Verify(t.Context(), s, fixtures.JoinDomainAcmeHeldID)

	require.NoError(t, err)
	assert.Equal(t, before.VerifiedAt, got.VerifiedAt)
	assert.Equal(t, before.LastCheckedAt, got.LastCheckedAt)
}

// A Recheck the resolver fails keeps the verification and stamps the attempt, so the domains due
// after it are re-checked first.
func TestRecheckTheResolverFailsStampsTheAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	fail := func(context.Context, string) ([]string, error) { return nil, errors.New("servfail") }
	m := joindomains.New(env.Unscoped, env.Bus, fail, func() time.Time { return now })

	lost, err := m.Recheck(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.JoinDomainAcmeHeldID)

	require.ErrorContains(t, err, "servfail")
	assert.False(t, lost)
	after, err := env.Unscoped.JoinDomain.Get(t.Context(), fixtures.JoinDomainAcmeHeldID)
	require.NoError(t, err)
	assert.True(t, joindomains.Verified(after))
	assert.True(t, now.Equal(*after.LastCheckedAt))
}

// A Recheck of a domain no longer verified moves nothing and tells no one.
func TestRecheckOfAPendingDomainChangesNothing(t *testing.T) {
	env, m, _ := setup(t)

	lost, err := m.Recheck(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.JoinDomainPendingID)

	require.NoError(t, err)
	assert.False(t, lost)
	told := testhelper.Queued[*identityevents.JoinDomainLost](t, env, identityevents.NameJoinDomainLost)
	assert.Empty(t, told)
}
