package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// A Sending domain decides which domain mail is sent as and which host serves tracking links, so
// every write needs an Owner or an Admin.
func TestSiteSendingDomainsWritesAreRefusedToAMember(t *testing.T) {
	workspace, domain := eid(fixtures.AcmeID), eid(fixtures.SendingDomainVerifiedID)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"add": func(ctx context.Context, mary *siteapi.Client) error {
			form := fakeNewSendingDomainForm(gofakeit.New(1))
			// test writes: the refused creation is the operation under test
			_, err := mary.SiteSendingDomainsCreate(ctx, form, siteapi.SiteSendingDomainsCreateParams{WorkspaceID: workspace})
			return err
		},
		"update": func(ctx context.Context, mary *siteapi.Client) error {
			form := &siteapi.UpdateSiteSendingDomainInput{DefaultReplyTo: siteapi.NewOptNilEmailAddress("a@example.com")}
			// test writes: the refused edit is the operation under test
			_, err := mary.SiteSendingDomainsUpdate(ctx, form, siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: workspace, SendingDomainID: domain})
			return err
		},
		"verify": func(ctx context.Context, mary *siteapi.Client) error {
			// test writes: the refused check is the operation under test
			_, err := mary.SiteSendingDomainsVerify(ctx, siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: workspace, SendingDomainID: domain})
			return err
		},
		"delete": func(ctx context.Context, mary *siteapi.Client) error {
			// test writes: the refused delete is the operation under test
			return mary.SiteSendingDomainsDelete(ctx, siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: workspace, SendingDomainID: domain})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := call(t.Context(), mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainVerifiedID)
			require.NoError(t, err)
			assert.Equal(t, new(emailaddress.Address("help@mail.acme.com")), stored.DefaultReplyTo)
			assert.Nil(t, stored.VerificationLostAt, "no check ran")
			assert.Nil(t, stored.DiscardedAt)
			added := sendingDomainsOfAcmeNamed(t, env, fakeNewSendingDomainForm(gofakeit.New(1)).Domain)
			assert.Empty(t, added)
		})
	}
}

// Reading a Sending domain is open to a member.
func TestSiteSendingDomainsAMemberReadsOne(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainVerifiedID)}

	domain, err := mary.SiteSendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.SendingDomainVerifiedDomain, domain.Domain)
	assert.False(t, domain.DmarcCheckedAt.Null, "a read shows when the last check looked for DMARC")
	assert.False(t, domain.DmarcFoundAt.Null, "and when it found the record")
}

// An Admin has a domain checked. Its records are not published (the test's DNS has none), so it stays unverified.
func TestSiteSendingDomainsAnAdminVerifiesOne(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainUnverifiedID)}

	domain, err := alice.SiteSendingDomainsVerify(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.Verified)
	assert.False(t, domain.LastCheckedAt.Null, "the check is done when it answers")
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.NotNil(t, stored.LastCheckedAt)
	assert.Nil(t, stored.VerifiedAt)
}
