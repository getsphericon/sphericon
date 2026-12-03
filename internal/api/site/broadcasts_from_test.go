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

// A Broadcast's From is a verified Sending domain of the Workspace (ADR 0010): setting another
// one is a 422 on create and on update, empty stays valid, and an update that leaves the From
// alone is not re-validated, so a draft whose domain lost verification stays editable.
func TestSiteBroadcastsFromEmailMustBeAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	createParams := siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID}
	updateParams := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.BroadcastDraftID}

	create := func(from string) error {
		_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
			Name:      "from check",
			Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{FromEmail: siteapi.NewOptNilEmailAddress(siteapi.EmailAddress(from))}),
			SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
		}, createParams)
		return err
	}
	require.NoError(t, create("news@"+fixtures.SendingDomainVerifiedDomain))
	for _, from := range []string{
		"news@" + fixtures.SendingDomainUnverifiedDomain,
		"news@" + fixtures.SendingDomainGlobexDomain,
		"news@" + fixtures.SendingDomainArchivedDomain,
		"news@nowhere.example",
	} {
		testhelper.SiteRefusal(t, create(from), http.StatusUnprocessableEntity, from)
	}
	refused := create("news@" + fixtures.SendingDomainUnverifiedDomain)
	problem := testhelper.SiteRefusal(t, refused, http.StatusUnprocessableEntity)
	assert.Contains(t, problem.Detail.Or(""), fixtures.SendingDomainUnverifiedDomain, "the refusal names the domain")

	_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{Name: "no from", Content: testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}), SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID)}, createParams)
	require.NoError(t, err)

	_, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(updateParams.ID))),
		Content: testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{FromEmail: siteapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainUnverifiedDomain)}),
	}, updateParams)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	_, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(updateParams.ID))),
		Content: testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{FromEmail: siteapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainVerifiedDomain)}),
	}, updateParams)
	require.NoError(t, err)

	// The draft's From lost its verification: the subject is still editable, with or without
	// the unchanged From in the request.
	lost := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.BroadcastDraftFromLostDomainID}
	for _, in := range []*siteapi.UpdateBroadcastInput{
		{Content: testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("New subject")})},
		{Content: testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{
			Subject:   siteapi.NewOptString("Newer subject"),
			FromEmail: siteapi.NewOptNilEmailAddress("hello@" + fixtures.SendingDomainLostDomain),
		})},
	} {
		in.Revision = siteapi.Revision(env.BroadcastRevision(ctx, t, int64(lost.ID)))
		_, err := c.SiteBroadcastsUpdate(ctx, in, lost)
		require.NoError(t, err)
	}
}
