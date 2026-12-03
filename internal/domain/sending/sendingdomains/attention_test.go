package sendingdomains_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// notBulkReady is the id of each of the Workspace's Sending domains not ready for bulk mail.
func notBulkReady(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	domains, err := testhelper.Module[*sendingdomains.Module](env).NotBulkReady(t.Context(), env.DB.Scoped(workspaceID))
	require.NoError(t, err)
	return lo.Map(domains, func(d *ent.SendingDomain, _ int) int64 { return d.ID })
}

// A verified Sending domain whose last DMARC lookup found no record is not ready for bulk mail (ADR
// 0012) until a lookup finds the record. Fixtures: mail.acme.com is verified and its last lookup
// found a record.
func TestAVerifiedDomainWithoutADMARCRecordIsNotBulkReadyUntilOneIsFound(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).ClearDmarcFoundAt().Exec(t.Context()))
	missing := notBulkReady(t, env, fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).SetDmarcFoundAt(time.Now()).Exec(t.Context()))

	found := notBulkReady(t, env, fixtures.AcmeID)

	assert.Contains(t, missing, int64(fixtures.SendingDomainVerifiedID))
	assert.NotContains(t, found, int64(fixtures.SendingDomainVerifiedID))
}

// Only a verified, kept domain whose DMARC was looked up is judged: a domain whose DMARC lookup
// never ran or never succeeded (a DKIM check alone says nothing of DMARC), an unverified one (a
// lost verification is a problem of its own) and an archived one are not.
// Fixtures: none of Meridian's domains had a DMARC record found. mail.meridian.test is verified and its
// DKIM checked, but its DMARC never looked up; news.meridian.test is looked up but unverified; the
// archived old.meridian.test is verified and looked up.
func TestOnlyALookedUpVerifiedKeptDomainIsJudgedBulkReady(t *testing.T) {
	env := testhelper.Setup(t)

	judged := notBulkReady(t, env, fixtures.MeridianID)

	assert.Empty(t, judged)
}
