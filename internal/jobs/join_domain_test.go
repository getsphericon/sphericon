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
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	acmeJoinRecord = "_sphericon-join.acme.com"
	acmeJoinToken  = "sphericon-join=acme-verified-token"
)

func joinModule(env *testhelper.TestEnv, zone *dnstest.Zone) *joindomains.Module {
	return joindomains.New(env.Unscoped, env.Bus, zone.LookupTXT, time.Now)
}

func TestVerifyJoinDomainWorkerKeepsADomainWhoseRecordIsStillPublished(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	zone.PublishTXT(t, acmeJoinRecord, acmeJoinToken)
	members := env.DB.Scoped(fixtures.AcmeID).Membership().Query().IDsX(ctx)

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone)).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainVerifiedID}))

	require.NoError(t, err)
	row := env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainVerifiedID)
	assert.NotNil(t, row.VerifiedAt, "a published record keeps the domain verified")
	assert.WithinDuration(t, time.Now(), *row.LastCheckedAt, time.Minute)
	assert.Empty(t, env.SystemMail.Messages())
	kept := env.DB.Scoped(fixtures.AcmeID).Membership().Query().IDsX(ctx)
	assert.ElementsMatch(t, members, kept)
}

func TestVerifyJoinDomainWorkerRevertsADomainWhoseRecordIsGoneAndMailsTheOwnersOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	w := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone))
	members := env.DB.Scoped(fixtures.AcmeID).Membership().Query().IDsX(ctx)
	args := job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainVerifiedID})

	require.NoError(t, w.Work(ctx, args))
	require.NoError(t, w.Work(ctx, args), "the next tick finds it already unverified")

	row := env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainVerifiedID)
	assert.Nil(t, row.VerifiedAt)
	msgs := env.SystemMail.Messages()
	mailedTo := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, mailedTo, "one mail per loss")
	assert.Equal(t, "Action required: join domain acme.com is no longer verified", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, acmeJoinRecord)
	kept := env.DB.Scoped(fixtures.AcmeID).Membership().Query().IDsX(ctx)
	assert.ElementsMatch(t, members, kept, "Memberships stay")
}

func TestVerifyJoinDomainWorkerRevertsADomainWhoseRecordCarriesAnotherValue(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	zone.PublishTXT(t, acmeJoinRecord, "sphericon-join=someone-else")

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, zone)).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainVerifiedID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainVerifiedID).VerifiedAt)
}

func TestVerifyJoinDomainWorkerKeepsStateOnAResolverFailureAndRetries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	failing := dnstest.Resolver(t, map[string]mockdns.Zone{acmeJoinRecord + ".": {Err: errors.New("servfail")}})
	mod := joindomains.New(env.Unscoped, env.Bus, failing.LookupTXT, time.Now)

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, mod).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainVerifiedID}))

	require.Error(t, err, "a failing resolver fails the job so river retries it")
	assert.NotNil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainVerifiedID).VerifiedAt)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestVerifyJoinDomainWorkerLeavesAPendingDomainAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, dnstest.NewZone(t))).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainPendingID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainPendingID).LastCheckedAt, "pending domains are not re-checked")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestVerifyJoinDomainWorkerSurvivesAFailingMail(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.SystemMail.SetErr(errors.New("smtp down"))

	err := jobs.NewVerifyJoinDomainWorker(env.Unscoped, joinModule(env, dnstest.NewZone(t))).
		Work(ctx, job(jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.AcmeID, JoinDomainID: fixtures.JoinDomainVerifiedID}))

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.JoinDomain.GetX(ctx, fixtures.JoinDomainVerifiedID).VerifiedAt, "the flip is stored")
}

func TestRecheckJoinDomainsWorkerQueuesOnlyVerifiedDomains(t *testing.T) {
	e := newRiverEnv(t)
	ctx := t.Context()
	verified := e.Unscoped.JoinDomain.Query().Where(joindomain.VerifiedAtNotNil()).IDsX(ctx)
	require.NotEmpty(t, verified)

	err := jobs.NewRecheckJoinDomainsWorker(joinModule(e.TestEnv, dnstest.NewZone(t))).
		Work(e.workCtx(), job(jobs.RecheckJoinDomainsArgs{}))

	require.NoError(t, err)
	verifications := queuedArgs[jobs.VerifyJoinDomainArgs](t, e.TestEnv, "join_domain_verify")
	verifying := lo.Map(verifications, func(args jobs.VerifyJoinDomainArgs, _ int) int64 { return args.JoinDomainID })
	assert.ElementsMatch(t, verified, verifying)
	kinds := e.queued(t)
	for _, k := range kinds {
		assert.Equal(t, "join_domain_verify", k)
	}
}

func TestJoinDomainsDueAreTheVerifiedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	mod := joinModule(env, dnstest.NewZone(t))

	due, err := mod.Due(t.Context(), 100)

	require.NoError(t, err)
	ids := lo.Map(due, func(d *ent.JoinDomain, _ int) int64 { return d.ID })
	verified := env.Unscoped.JoinDomain.Query().Where(joindomain.VerifiedAtNotNil()).IDsX(t.Context())
	assert.ElementsMatch(t, verified, ids, "the pending domains are not due")
	assert.Subset(t, ids, []int64{fixtures.JoinDomainVerifiedID, fixtures.JoinDomainHooliID})
}
