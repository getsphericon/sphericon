package sendingdomains_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// domains is the module over the test's database, its checks resolving through lookup.
func domains(env *testhelper.TestEnv, lookup domainname.TXTLookup) *sendingdomains.Module {
	return sendingdomains.New(env.Bus, nil, lookup, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), testhelper.Module[*config.Config](env).MailstreamAdviceFloor, time.Now)
}

// acme is the scope of the Workspace the checked fixture domains belong to.
func acme(env *testhelper.TestEnv) *scoped.Scoped { return scoped.New(env.DB, fixtures.AcmeID) }

// dkimLookup reports whether name is a DKIM record's, the lookup a check makes before its DMARC
// ones.
func dkimLookup(name string) bool { return strings.Contains(name, "._domainkey.") }

func TestDue_neverCheckedFirstAndArchivedSkipped(t *testing.T) {
	env := testhelper.Setup(t)

	// Fixtures: the verified domain has last_checked_at set; the unverified one is never
	// checked (NULL). NULLS FIRST must surface it ahead. The limit takes every domain the
	// fixtures hold, so the order alone decides where Acme's two land.
	all, err := env.Unscoped.SendingDomain.Query().Count(t.Context())
	require.NoError(t, err)
	due, err := sendingdomains.NewRecheckSchedule(env.Unscoped).Due(t.Context(), all)
	require.NoError(t, err)
	ids := lo.Map(due, func(d *ent.SendingDomain, _ int) int64 { return d.ID })
	require.Contains(t, ids, int64(fixtures.SendingDomainUnverifiedID))
	require.Contains(t, ids, int64(fixtures.SendingDomainVerifiedID))
	assert.Less(t, slices.Index(ids, int64(fixtures.SendingDomainUnverifiedID)), slices.Index(ids, int64(fixtures.SendingDomainVerifiedID)),
		"a never-checked domain is re-checked before an already-checked one")
	assert.NotContains(t, ids, int64(fixtures.SendingDomainArchivedID))
}

func TestVerify_becomesVerified(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	dom, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	require.False(t, sendingdomains.IsVerified(dom))

	lookup := dnstest.Resolver(t, map[string]mockdns.Zone{"sphericon._domainkey.news.acme.com.": {TXT: []string{dom.DkimPublicKey}}}).LookupTXT
	row, err := domains(env, lookup).Verify(ctx, acme(env), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.True(t, sendingdomains.IsVerified(row.Domain))

	reloaded, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.True(t, sendingdomains.IsVerified(reloaded))
	require.NotNil(t, reloaded.VerifiedAt)
	assert.Nil(t, reloaded.VerificationLostAt)
	require.NotNil(t, reloaded.LastCheckedAt)
	assert.Empty(t, env.SystemMail.Messages(), "becoming verified notifies nobody")
}

func TestVerify_flipsToUnverifiedWhenRecordGoneAndEmailsOwner(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := dnstest.Resolver(t, nil).LookupTXT

	row, err := domains(env, gone).Verify(ctx, acme(env), fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.False(t, sendingdomains.IsVerified(row.Domain))

	reloaded, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.False(t, sendingdomains.IsVerified(reloaded), "a verified domain loses verification when its DKIM DNS is gone")
	require.NotNil(t, reloaded.VerificationLostAt, "the loss is visible in the data")
	require.NotNil(t, reloaded.VerifiedAt, "when it was verified is kept")
	lostAt := *reloaded.VerificationLostAt

	msgs := env.SystemMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Equal(t, "Action required: sending domain mail.acme.com is no longer verified", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, "sphericon._domainkey.mail.acme.com")
	assert.Contains(t, msgs[0].Text, "is now blocked")

	// The flip self-clears: the next check finds it already unverified and tells nobody again.
	err = domains(env, gone).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	afterRecheck := env.SystemMail.Messages()
	assert.Equal(t, msgs, afterRecheck, "the recheck tells nobody again")
	again, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.True(t, lostAt.Equal(*again.VerificationLostAt), "a repeated check keeps the first loss moment")
}

func TestVerify_verifiedAgainClearsTheLoss(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	dom, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	err = domains(env, dnstest.Resolver(t, nil).LookupTXT).Recheck(ctx, acme(env), dom.ID)
	require.NoError(t, err)

	back := dnstest.Resolver(t, map[string]mockdns.Zone{"sphericon._domainkey.mail.acme.com.": {TXT: []string{dom.DkimPublicKey}}}).LookupTXT
	verified, err := domains(env, back).Verify(ctx, acme(env), dom.ID)

	require.NoError(t, err)
	assert.True(t, sendingdomains.IsVerified(verified.Domain))
	row, err := env.Unscoped.SendingDomain.Get(ctx, dom.ID)
	require.NoError(t, err)
	assert.True(t, sendingdomains.IsVerified(row))
	assert.Nil(t, row.VerificationLostAt)
	assert.True(t, row.VerifiedAt.After(*dom.VerifiedAt), "verified_at moves to the new verification")
}

func TestVerify_aFailingNoticeNeverFailsTheCheck(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.SystemMail.SetErr(errors.New("smtp down"))

	checked, err := domains(env, dnstest.Resolver(t, nil).LookupTXT).Verify(ctx, acme(env), fixtures.SendingDomainVerifiedID)

	require.NoError(t, err)
	assert.False(t, sendingdomains.IsVerified(checked.Domain))
	row, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.False(t, sendingdomains.IsVerified(row))
	assert.NotNil(t, row.VerificationLostAt)
}

func TestRecheck_withoutASystemSenderStillFlips(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	ctx := t.Context()
	m := sendingdomains.New(env.Bus, nil, dnstest.Resolver(t, nil).LookupTXT, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), testhelper.Module[*config.Config](env).MailstreamAdviceFloor, time.Now)

	err := m.Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)

	require.NoError(t, err)
	row, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.False(t, sendingdomains.IsVerified(row))
	assert.NotNil(t, row.VerificationLostAt)
}

func TestRecheck_unknownDomainIsAnError(t *testing.T) {
	env := testhelper.Setup(t)

	err := domains(env, dnstest.Resolver(t, nil).LookupTXT).Recheck(t.Context(), acme(env), 424242)

	require.ErrorIs(t, err, sendingdomains.ErrNotFound)
}

func TestRecheck_resolverErrorDoesNotChangeState(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	lookup := dnstest.Resolver(t, map[string]mockdns.Zone{"sphericon._domainkey.mail.acme.com.": {Err: errors.New("servfail")}}).LookupTXT

	err = domains(env, lookup).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)
	require.ErrorContains(t, err, "server misbehaving")

	reloaded, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.True(t, sendingdomains.IsVerified(reloaded), "a transient resolver failure must not flip verified")
	assert.NotEqual(t, before.LastCheckedAt, reloaded.LastCheckedAt, "the attempt is stamped, so the re-check goes on to the other domains")
}

// A check judged on a row another check already changed is stale: the lookup runs between the
// check's read and its write, so a second check that flips the domain meanwhile is a concurrent
// one. The late check neither rewrites the row nor tells the Owners a second time.
func TestRecheck_staleCheckDoesNotReportASecondFlip(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := dnstest.Resolver(t, nil).LookupTXT
	concurrent := func(ctx context.Context, name string) ([]string, error) {
		if dkimLookup(name) {
			err := domains(env, gone).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)
			require.NoError(t, err)
		}
		return gone(ctx, name)
	}

	err := domains(env, concurrent).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)

	require.NoError(t, err)
	told := lo.Map(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To + ": " + m.Subject })
	assert.Equal(t, []string{fixtures.OwnerJohnEmail + ": Action required: sending domain mail.acme.com is no longer verified"}, told,
		"the owner is told once, by the check that won")
}

// A check judges the selector and key it read. An Owner who moves the selector of an unverified
// domain during the check's lookup makes the check stale: the record it found under the old
// selector verifies nothing, and the domain stays unverified under the new one (#1245).
func TestRecheck_aCheckUnderAMovedSelectorDoesNotVerify(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	dom, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	published := dnstest.Resolver(t, map[string]mockdns.Zone{
		dom.DkimSelector + "._domainkey." + dom.Domain + ".": {TXT: []string{dom.DkimPublicKey}},
	}).LookupTXT
	moving := func(ctx context.Context, name string) ([]string, error) {
		if dkimLookup(name) {
			_, err := domains(env, published).Update(ctx, acme(env), dom.ID, sendingdomains.UpdateInput{Selector: patch.Set("moved")})
			require.NoError(t, err)
		}
		return published(ctx, name)
	}

	err = domains(env, moving).Recheck(ctx, acme(env), dom.ID)

	require.NoError(t, err)
	row, err := env.Unscoped.SendingDomain.Get(ctx, dom.ID)
	require.NoError(t, err)
	assert.Equal(t, "moved", row.DkimSelector)
	assert.False(t, sendingdomains.IsVerified(row), "a record nobody checked under the new selector verifies nothing")
}

// Moving the selector of a verified domain loses its verification at once: the published record
// is under the old selector. It is the Owner's own edit, so no Owner is told (#1245).
func TestUpdate_movingTheSelectorOfAVerifiedDomainLosesItWithoutANotice(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	row, err := domains(env, dnstest.Resolver(t, nil).LookupTXT).Update(ctx, acme(env), fixtures.SendingDomainVerifiedID,
		sendingdomains.UpdateInput{Selector: patch.Set("moved")})

	require.NoError(t, err)
	assert.Equal(t, "moved", row.Domain.DkimSelector)
	assert.False(t, sendingdomains.IsVerified(row.Domain))
	assert.NotNil(t, row.Domain.VerificationLostAt)
	assert.Empty(t, env.SystemMail.Messages(), "the Owner who moved it is not told")
}

// A check looks the DMARC record up next to DKIM and keeps when it found one: publishing the
// record makes the domain bulk-ready, withdrawing it clears that, and a record at the
// organizational domain counts as one at the domain.
func TestRecheck_aPublishedDMARCRecordMakesTheDomainBulkReady(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	zone := dnstest.NewZone(t)
	m := domains(env, zone.LookupTXT)
	// check runs a check of news.acme.com and reads when its DMARC record was found.
	check := func() *time.Time {
		t.Helper()
		err := m.Recheck(ctx, acme(env), fixtures.SendingDomainUnverifiedID)
		require.NoError(t, err)
		row, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
		require.NoError(t, err)
		return row.DmarcFoundAt
	}

	none := check()
	assert.Nil(t, none, "news.acme.com publishes no DMARC record")
	looked, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.NotNil(t, looked.DmarcCheckedAt, "a lookup that found nothing is still a lookup")

	zone.PublishTXT(t, "_dmarc.news.acme.com.", "v=DMARC1; p=none;")
	first := check()
	require.NotNil(t, first)

	again := check()
	require.NotNil(t, again)
	assert.Equal(t, *first, *again, "a repeated check keeps the moment it was first found")

	zone.WithdrawTXT("_dmarc.news.acme.com.")
	withdrawn := check()
	assert.Nil(t, withdrawn, "a check that finds no record clears it")

	zone.PublishTXT(t, "_dmarc.acme.com.", "v=DMARC1; p=quarantine;")
	organizational := check()
	assert.NotNil(t, organizational, "the organizational domain's record covers news.acme.com")
}

// A failed DMARC lookup changes nothing: neither what the domain's DMARC was known to be, nor its
// DKIM result, nor the check, which still succeeds.
func TestRecheck_aFailedDMARCLookupChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	require.NotNil(t, before.DmarcFoundAt)
	lookup := dnstest.Resolver(t, map[string]mockdns.Zone{
		"sphericon._domainkey.mail.acme.com.": {TXT: []string{before.DkimPublicKey}},
		"_dmarc.mail.acme.com.":               {Err: errors.New("servfail")},
	}).LookupTXT

	err = domains(env, lookup).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)

	require.NoError(t, err)
	after, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	require.NotNil(t, after.DmarcFoundAt)
	assert.Equal(t, *before.DmarcFoundAt, *after.DmarcFoundAt)
	assert.Equal(t, before.DmarcCheckedAt, after.DmarcCheckedAt, "a failed lookup is not a lookup")
	verified := sendingdomains.IsVerified(after)
	assert.True(t, verified)
	require.NotNil(t, after.LastCheckedAt)
	assert.NotEqual(t, *before.LastCheckedAt, *after.LastCheckedAt, "the DKIM check was stored")
}

// A domain whose DMARC lookups have only failed was never looked up: its DKIM check is stored, but
// nothing says its DMARC record is missing.
func TestRecheck_aFirstDMARCLookupThatFailsLeavesTheDomainUnjudged(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	lookup := dnstest.Resolver(t, map[string]mockdns.Zone{
		"_dmarc.news.acme.com.": {Err: errors.New("servfail")},
	}).LookupTXT

	err := domains(env, lookup).Recheck(ctx, acme(env), fixtures.SendingDomainUnverifiedID)

	require.NoError(t, err)
	row, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.NotNil(t, row.LastCheckedAt, "the DKIM check was stored")
	assert.Nil(t, row.DmarcCheckedAt)
	assert.Nil(t, row.DmarcFoundAt)
}

// A check queued before its domain was deleted checks again when it runs (ADR 0099): a deleted
// domain is not kept working, so the check stores nothing and tells no Owner it lost verification.
func TestRecheck_aDeletedDomainChangesNothingAndNotifiesNoOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainArchivedID)
	require.NoError(t, err)
	require.True(t, sendingdomains.IsVerified(before), "the deleted fixture domain was verified")

	err = domains(env, dnstest.Resolver(t, nil).LookupTXT).Recheck(ctx, acme(env), fixtures.SendingDomainArchivedID)

	require.NoError(t, err)
	after, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainArchivedID)
	require.NoError(t, err)
	assert.Equal(t, before.LastCheckedAt, after.LastCheckedAt)
	assert.Equal(t, before.VerificationLostAt, after.VerificationLostAt)
	assert.Equal(t, before.DmarcCheckedAt, after.DmarcCheckedAt)
	assert.Empty(t, env.SystemMail.Messages())
}

// A domain deleted while its DNS is being looked up is not judged by the check either.
func TestRecheck_aDomainDeletedDuringTheCheckNotifiesNoOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := dnstest.Resolver(t, nil).LookupTXT
	deleting := func(ctx context.Context, name string) ([]string, error) {
		if dkimLookup(name) {
			// test writes: a deletion during the DNS lookup is the concurrent writer the check is run against
			env.Unscoped.SendingDomain.UpdateOneID(fixtures.SendingDomainVerifiedID).SetDiscardedAt(time.Now()).ExecX(ctx)
		}
		return gone(ctx, name)
	}

	err := domains(env, deleting).Recheck(ctx, acme(env), fixtures.SendingDomainVerifiedID)

	require.NoError(t, err)
	row, err := env.Unscoped.SendingDomain.Get(ctx, fixtures.SendingDomainVerifiedID)
	require.NoError(t, err)
	assert.Nil(t, row.VerificationLostAt)
	assert.Empty(t, env.SystemMail.Messages())
}
