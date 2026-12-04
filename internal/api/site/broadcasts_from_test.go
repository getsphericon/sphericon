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
// one is a 422 on create and on update, empty stays valid, and an update that writes the From back
// unchanged is not re-validated, so a draft whose domain lost verification stays editable.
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

	fromEdit := func(from string) *siteapi.SiteUpdateBroadcastInput {
		return testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(updateParams.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
			testhelper.SiteEmailIn(in).FromEmail = from
		})
	}
	_, err = c.SiteBroadcastsUpdate(ctx, fromEdit("news@"+fixtures.SendingDomainUnverifiedDomain), updateParams)
	unverified := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, unverified.Errors.Or(nil), "content.fromEmail", "the refusal is placed on the From")
	_, err = c.SiteBroadcastsUpdate(ctx, fromEdit("a b@"+fixtures.SendingDomainVerifiedDomain), updateParams)
	notAnAddress := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity, "a From is one bare address")
	assert.Contains(t, notAnAddress.Errors.Or(nil), "content.fromEmail")
	_, err = c.SiteBroadcastsUpdate(ctx, fromEdit("news@"+fixtures.SendingDomainVerifiedDomain), updateParams)
	require.NoError(t, err)

	// The draft's From lost its verification: the subject is still editable, the unchanged From
	// written back with it.
	lost := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.BroadcastDraftFromLostDomainID}
	res, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(lost.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		require.Equal(t, "hello@"+fixtures.SendingDomainLostDomain, testhelper.SiteEmailIn(in).FromEmail)
		testhelper.SiteEmailIn(in).Subject = "New subject"
	}), lost)
	require.NoError(t, err)
	assert.Equal(t, "New subject", testhelper.SiteEmailOf(res).Subject)
}

// The editor sends the From as typed (ADR 0206): the server trims it, and a sender name of spaces
// only goes back to the Integration's default.
func TestSiteBroadcastsTrimTheFromTheEditorSends(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).FromEmail = "  news@" + fixtures.SendingDomainVerifiedDomain + " "
		testhelper.SiteEmailIn(in).FromName = "   "
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)})

	require.NoError(t, err)
	assert.Equal(t, "news@"+fixtures.SendingDomainVerifiedDomain, testhelper.SiteEmailOf(res).FromEmail)
	assert.Empty(t, testhelper.SiteEmailOf(res).FromName)
	assert.Nil(t, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).FromName)
}
