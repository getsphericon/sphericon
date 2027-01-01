package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The "re-check now" of a Sending domain answers with its DMARC lookup: when it looked and when it
// found the record (ADR 0012); the organizational domain's record covers mail.acme.com. A missing
// record never gates sending. What the Needs attention report makes of them is the use case's.
func TestARecheckAnswersWithTheDMARCLookup(t *testing.T) {
	now := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		domainID int64
		host     string
		records  []string
		foundAt  time.Time
	}{
		// The fixtures hold a record found before, which the lookup no longer finds.
		"no record": {fixtures.SendingDomainVerifiedID, "mail.acme.com", nil, time.Time{}},
		// The fixtures hold no lookup of this domain at all.
		"a record on the organization's domain": {fixtures.SendingDomainUnverifiedID, "news.acme.com", []string{"v=DMARC1; p=none;"}, now},
	} {
		t.Run(name, func(t *testing.T) {
			zone := dnstest.NewZone(t)
			env := testhelper.Setup(t, testhelper.WithTXTLookup(zone.LookupTXT), testhelper.WithClock(func() time.Time { return now }))
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), tc.domainID)
			require.NoError(t, err)
			zone.PublishTXT(t, "sphericon._domainkey."+tc.host+".", stored.DkimPublicKey)
			for _, record := range tc.records {
				zone.PublishTXT(t, "_dmarc.acme.com.", record)
			}
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(tc.domainID)}

			domain, err := john.SiteSendingDomainsVerify(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, domain.Verified, "DMARC never gates sending")
			answeredAt := time.Time(domain.DmarcCheckedAt.Value).UTC()
			assert.Equal(t, now, answeredAt, "the DMARC lookup answered")
			assert.Equal(t, tc.foundAt.IsZero(), domain.DmarcFoundAt.Null)
			answeredFoundAt := time.Time(domain.DmarcFoundAt.Value).UTC()
			assert.Equal(t, tc.foundAt, answeredFoundAt)
			checked, err := env.Unscoped.SendingDomain.Get(t.Context(), tc.domainID)
			require.NoError(t, err)
			require.NotNil(t, checked.DmarcCheckedAt)
			assert.Equal(t, now, checked.DmarcCheckedAt.UTC())
			found := lo.FromPtr(checked.DmarcFoundAt).UTC()
			assert.Equal(t, tc.foundAt, found)
		})
	}
}
