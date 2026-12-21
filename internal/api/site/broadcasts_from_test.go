package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A Broadcast's From is a verified Sending domain of the Workspace (ADR 0010): setting another
// one is a 400 on create and on update, empty stays valid, and an update that writes the From back
// unchanged is not re-validated, so a draft whose domain lost verification stays editable.
func TestSiteBroadcastsFromEmailMustBeAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	createParams := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	updateParams := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)}

	create := func(from string) error {
		_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
			Name:      "from check",
			Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{FromEmail: siteapi.NewOptNilEmailAddress(siteapi.EmailAddress(from))}),
			SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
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
		testhelper.SiteRefusal(t, create(from), http.StatusBadRequest, from)
	}
	refused := create("news@" + fixtures.SendingDomainUnverifiedDomain)
	problem := testhelper.SiteRefusal(t, refused, http.StatusBadRequest)
	assert.Contains(t, problem.Detail.Or(""), fixtures.SendingDomainUnverifiedDomain, "the refusal names the domain")

	_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "no from", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID))}, createParams)
	require.NoError(t, err)

	fromEdit := func(from string) *siteapi.SiteUpdateEmailBroadcastInput {
		return testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(updateParams.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
			in.Content.FromEmail = from
		})
	}
	_, err = c.SiteEmailBroadcastsUpdate(ctx, fromEdit("news@"+fixtures.SendingDomainUnverifiedDomain), updateParams)
	unverified := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(unverified.Errors), "/content/fromEmail", "the refusal is placed on the From")
	_, err = c.SiteEmailBroadcastsUpdate(ctx, fromEdit("a b@"+fixtures.SendingDomainVerifiedDomain), updateParams)
	notAnAddress := testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a From is one bare address")
	assert.Contains(t, testhelper.FieldDetails(notAnAddress.Errors), "/content/fromEmail")
	_, err = c.SiteEmailBroadcastsUpdate(ctx, fromEdit("news@"+fixtures.SendingDomainVerifiedDomain), updateParams)
	require.NoError(t, err)

	// The draft's From lost its verification: the subject is still editable, the unchanged From
	// written back with it.
	lost := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftFromLostDomainID)}
	res, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(lost.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		require.Equal(t, "hello@"+fixtures.SendingDomainLostDomain, in.Content.FromEmail)
		in.Content.Subject = "New subject"
	}), lost)
	require.NoError(t, err)
	assert.Equal(t, "New subject", res.Content.Subject)
}

// The editor sends the From as typed (ADR 0206): the server trims it, and a sender name of spaces
// only goes back to the Integration's default.
func TestSiteBroadcastsTrimTheFromTheEditorSends(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromEmail = "  news@" + fixtures.SendingDomainVerifiedDomain + " "
		in.Content.FromName = "   "
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)})

	require.NoError(t, err)
	assert.Equal(t, "news@"+fixtures.SendingDomainVerifiedDomain, res.Content.FromEmail)
	assert.Empty(t, res.Content.FromName)
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).FromName)
}

// A Broadcast is not scheduled from a From on no verified Sending domain (ADR 0233): the site API
// refuses with a 400 on the From field, naming the From it would send from, and the Broadcast stays
// a draft.
func TestSiteSchedulingABroadcastFromAnUnverifiedFromIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDraftFromLostDomainID)

	_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, id)), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details := testhelper.FieldDetails(refused.Errors)
	require.Contains(t, details, "/content/fromEmail")
	assert.Contains(t, details["/content/fromEmail"][0], "hello@lost.acme.com")
	row := env.Unscoped.Broadcast.GetX(ctx, id)
	assert.Equal(t, sendstate.Draft, row.SendState)
}

// Send arms a Broadcast as Schedule does (ADR 0233): a Send route that cannot send is refused (it
// was held after the send), as are an unverified From override and an SMS text with nothing to send.
func TestSiteSendingABroadcastRefusesWhatScheduleRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	send := func(id int64) error {
		_, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, id))},
			siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
		return err
	}

	disabled := send(fixtures.BroadcastDraftOnDisabledSesID)
	blank := send(fixtures.BroadcastSmsBlankDraftID)
	lost := send(fixtures.BroadcastDraftFromLostDomainID)

	testhelper.SiteRefusal(t, disabled, http.StatusConflict, "the disabled Send route")
	testhelper.SiteRefusal(t, blank, http.StatusBadRequest, "the SMS with nothing to send")
	unverified := testhelper.SiteRefusal(t, lost, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(unverified.Errors), "/content/fromEmail")
	draft, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceId: idStr(fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftFromLostDomainID),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, draft.SendState)
	emailRow := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftOnDisabledSesID)
	smsRow := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSmsBlankDraftID)
	assert.Equal(t, sendstate.Draft, emailRow.SendState)
	assert.Equal(t, sendstate.Draft, smsRow.SendState)
}
