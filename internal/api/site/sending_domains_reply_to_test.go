package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The default Reply-To (ADR 0257) is set on create, read back, changed and cleared through the site
// API, and none of it touches the domain's verification.
func TestSiteSendingDomainsDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{
		Domain: "replies.example.com", DefaultReplyTo: siteapi.NewOptNilEmailAddress("Help@Example.com"),
	}, siteapi.SiteSendingDomainsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress("help@example.com"), created.DefaultReplyTo, "kept in Email case")

	plain, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: "plain.example.com"},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	assert.True(t, plain.DefaultReplyTo.IsNull(), "none unless set")

	params := siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: workspaceID, SendingDomainID: created.ID}
	changed, err := c.SiteSendingDomainsUpdate(ctx, &siteapi.UpdateSiteSendingDomainInput{
		DefaultReplyTo: siteapi.NewOptNilEmailAddress("team@example.com"),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress("team@example.com"), changed.DefaultReplyTo)
	assert.Equal(t, created.Verified, changed.Verified, "verification is untouched")
	assert.Equal(t, created.DkimRecord, changed.DkimRecord)

	kept, err := c.SiteSendingDomainsUpdate(ctx, &siteapi.UpdateSiteSendingDomainInput{}, params)
	require.NoError(t, err)
	assert.Equal(t, changed.DefaultReplyTo, kept.DefaultReplyTo, "a body that leaves it out keeps it")

	var nullReplyTo siteapi.OptNilEmailAddress
	nullReplyTo.SetToNull()
	cleared, err := c.SiteSendingDomainsUpdate(ctx, &siteapi.UpdateSiteSendingDomainInput{DefaultReplyTo: nullReplyTo}, params)
	require.NoError(t, err)
	assert.True(t, cleared.DefaultReplyTo.IsNull(), "null clears it")
}

func TestSiteSendingDomainsRefuseAnInvalidDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.SendingDomainUnverifiedID)

	for _, bad := range []string{"not an address", "Help Desk <help@example.com>", "a@example.com, b@example.com"} {
		_, err := c.SiteSendingDomainsUpdate(ctx, &siteapi.UpdateSiteSendingDomainInput{
			DefaultReplyTo: siteapi.NewOptNilEmailAddress(siteapi.EmailAddress(bad)),
		}, siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: workspaceID, SendingDomainID: id})
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest, "%q", bad)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/defaultReplyTo", "the problem names the field: %q", bad)
	}
}

// A verified domain stays verified, its DKIM record unchanged, when its default Reply-To is set.
func TestSiteSendingDomainsDefaultReplyToLeavesAVerifiedDomainVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsUpdateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainVerifiedID),
	}
	before, err := c.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams(params))
	require.NoError(t, err)
	require.True(t, before.Verified)

	after, err := c.SiteSendingDomainsUpdate(t.Context(), &siteapi.UpdateSiteSendingDomainInput{
		DefaultReplyTo: siteapi.NewOptNilEmailAddress("team@example.com"),
	}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress("team@example.com"), after.DefaultReplyTo)
	assert.True(t, after.Verified, "a verified domain stays verified")
	assert.Equal(t, before.DkimRecord, after.DkimRecord)
	assert.Equal(t, before.DkimSelector, after.DkimSelector)
}

func TestSiteSendingDomainsDefaultReplyToOfAnotherWorkspacesDomainIsNotReachable(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSendingDomainsUpdate(t.Context(), &siteapi.UpdateSiteSendingDomainInput{
		DefaultReplyTo: siteapi.NewOptNilEmailAddress("steal@example.com"),
	}, siteapi.SiteSendingDomainsUpdateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainGlobexID),
	})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSendingDomainsDefaultReplyToNeedsAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteSendingDomainsUpdate(t.Context(), &siteapi.UpdateSiteSendingDomainInput{
		DefaultReplyTo: siteapi.NewOptNilEmailAddress("a@example.com"),
	}, siteapi.SiteSendingDomainsUpdateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainUnverifiedID),
	})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
