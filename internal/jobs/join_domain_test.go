package jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The TXT record of JtJoin's verified domain jtjoin.test and the token the fixtures hold for it.
const (
	joinRecord = "_sphericon-join.jtjoin.test"
	joinToken  = "sphericon-join=jtjoin-verified-token"
)

// jtJoinMembers are the Memberships of JtJoin: its Owner and its other Member.
var jtJoinMembers = []int64{fixtures.JtJoinOwnerMembershipID, fixtures.JtJoinMemberMembershipID}

func joinModule(env *testhelper.TestEnv, zone *dnstest.Zone) *joindomains.Module {
	return joindomains.New(env.Unscoped, env.Bus, zone.LookupTXT, time.Now)
}

func TestVerifyJoinDomainWorkerKeepsADomainWhoseRecordIsStillPublished(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	zone.PublishTXT(t, joinRecord, joinToken)

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone)).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID}))

	require.NoError(t, err)
	row := env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinVerifiedID)
	assert.NotNil(t, row.VerifiedAt, "a published record keeps the domain verified")
	assert.WithinDuration(t, time.Now(), *row.LastCheckedAt, time.Minute)
	assert.Empty(t, env.SystemMail.Messages())
	kept := env.DB.Scoped(fixtures.JtJoinID).Membership().Query().IDsX(ctx)
	assert.ElementsMatch(t, jtJoinMembers, kept)
}

func TestVerifyJoinDomainWorkerRevertsADomainWhoseRecordIsGoneAndMailsTheOwnersOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	w := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone))
	args := job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID})

	require.NoError(t, w.Work(ctx, args))
	require.NoError(t, w.Work(ctx, args), "the next tick finds it already unverified")

	row := env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinVerifiedID)
	assert.Nil(t, row.VerifiedAt)
	msgs := env.SystemMail.Messages()
	mailedTo := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.JtJoinOwnerEmail}, mailedTo, "one mail per loss")
	assert.Equal(t, "Action required: join domain "+fixtures.JoinDomainJtJoinVerifiedDomain+" is no longer verified", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, joinRecord)
	kept := env.DB.Scoped(fixtures.JtJoinID).Membership().Query().IDsX(ctx)
	assert.ElementsMatch(t, jtJoinMembers, kept, "Memberships stay")
}

func TestVerifyJoinDomainWorkerRevertsADomainWhoseRecordCarriesAnotherValue(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	zone.PublishTXT(t, joinRecord, "sphericon-join=someone-else")

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone)).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinVerifiedID).VerifiedAt)
}

func TestVerifyJoinDomainWorkerKeepsStateOnAResolverFailureAndRetries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	failing := dnstest.Resolver(t, map[string]mockdns.Zone{joinRecord + ".": {Err: errors.New("servfail")}})
	mod := joindomains.New(env.Unscoped, env.Bus, failing.LookupTXT, time.Now)

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, mod).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID}))

	require.ErrorContains(t, err, "server misbehaving", "a failing resolver fails the job so river retries it")
	assert.NotNil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinVerifiedID).VerifiedAt)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestVerifyJoinDomainWorkerLeavesAPendingDomainAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, dnstest.NewZone(t))).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinPendingID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinPendingID).LastCheckedAt, "pending domains are not re-checked")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestVerifyJoinDomainWorkerSurvivesAFailingMail(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.SystemMail.SetErr(errors.New("smtp down"))

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, dnstest.NewZone(t))).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainJtJoinVerifiedID).VerifiedAt, "the flip is stored")
}

func TestRecheckJoinDomainsWorkerQueuesOnlyVerifiedDomains(t *testing.T) {
	e := newRiverEnv(t)

	err := jobs.NewPeriodicWorker[jobs.RecheckJoinDomainsArgs](jobs.Deps{JoinDomains: joinModule(e.TestEnv, dnstest.NewZone(t))}).
		Work(e.workCtx(), job(jobs.RecheckJoinDomainsArgs{}))

	require.NoError(t, err)
	verifications := queuedArgs[jobs.VerifyJoinDomainArgs](t, e.TestEnv, "join_domain_verify")
	verifying := lo.Map(verifications, func(args jobs.VerifyJoinDomainArgs, _ int) int64 { return args.JoinDomainID })
	assert.Subset(t, verifying, []int64{fixtures.JoinDomainJtJoinVerifiedID, fixtures.JoinDomainVerifiedID, fixtures.JoinDomainHooliID})
	assert.NotContains(t, verifying, int64(fixtures.JoinDomainJtJoinPendingID), "a pending domain is not rechecked")
	assert.NotContains(t, verifying, int64(fixtures.JoinDomainPendingID), "a pending domain is not rechecked")
	kinds := e.queued(t)
	for _, k := range kinds {
		assert.Equal(t, "join_domain_verify", k)
	}
}

func TestJoinDomainsDueAreTheVerifiedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	mod := joinModule(env, dnstest.NewZone(t))

	// The limit takes every domain the fixtures hold, so only the selection decides.
	all, err := env.Unscoped.JoinDomain.Query().Count(t.Context())
	require.NoError(t, err)
	due, err := mod.Due(t.Context(), all)

	require.NoError(t, err)
	ids := lo.Map(due, func(d *ent.JoinDomain, _ int) int64 { return d.ID })
	assert.Subset(t, ids, []int64{fixtures.JoinDomainJtJoinVerifiedID, fixtures.JoinDomainVerifiedID, fixtures.JoinDomainHooliID})
	assert.NotContains(t, ids, int64(fixtures.JoinDomainJtJoinPendingID), "a pending domain is not due")
	assert.NotContains(t, ids, int64(fixtures.JoinDomainPendingID), "a pending domain is not due")
}

// The hourly tick and the check it queues for each verified domain are worked as production works
// them: the Instance's DNS publishes no record, so the domain stops being verified.
func TestTheRecheckOfTheJoinDomainsRevertsADomainThatPublishesNoRecord(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.RecheckJoinDomainsArgs{})

	env.PerformEnqueuedJobs(t, jobs.RecheckJoinDomainsArgs{}, jobs.VerifyJoinDomainArgs{})

	row := env.Unscoped.JoinDomain.GetX(t.Context(), fixtures.JoinDomainJtJoinVerifiedID)
	assert.Nil(t, row.VerifiedAt)
}
