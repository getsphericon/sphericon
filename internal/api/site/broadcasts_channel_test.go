package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast takes the Channel of the endpoint it is created on (ADR 0080, ADR 0210), and its
// summary names it; its content is read on that Channel's own endpoint.
func TestSiteBroadcastHasTheChannelItIsCreatedOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Launch",
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hello")}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	summary, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: created.ID})
	require.NoError(t, err)
	read, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: created.ID})
	require.NoError(t, err)

	assert.Equal(t, siteapi.BroadcastChannelEmail, summary.Channel)
	assert.Equal(t, "Hello", read.Variants[0].Subject)
}

// A Broadcast's content names the Channel of its endpoint: a create whose content names none, or
// an update whose content names another Channel, is refused, stores nothing and leaves the
// Broadcast its Channel and content (ADR 0080).
func TestSiteBroadcastContentOfAnotherChannelIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	in := &siteapi.SiteCreateEmailBroadcastInput{Name: "No channel", Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{}), SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID))}
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	subject := env.Unscoped.BroadcastVariant.GetX(ctx, fixtures.BroadcastDraftID).Subject

	noChannel := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		delete(body["variants"].([]any)[0].(map[string]any), "channel")
	})))
	_, unnamed := noChannel.SiteEmailBroadcastsCreate(ctx, in, params)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	update := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, nil)
	elsewhere := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["variants"].([]any)[0].(map[string]any)["channel"] = "telegram"
	})))
	_, converted := elsewhere.SiteEmailBroadcastsUpdate(ctx, update, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)})
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("No channel")).IDsX(ctx)
	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	testhelper.SiteRefusal(t, unnamed, http.StatusBadRequest)
	testhelper.SiteRefusal(t, converted, http.StatusBadRequest)
	assert.Empty(t, stored, "a refused create stores nothing")
	assert.Equal(t, before.Channel, after.Channel)
	assert.Equal(t, subject, env.Unscoped.BroadcastVariant.GetX(ctx, fixtures.BroadcastDraftID).Subject)
}

// A Broadcast sends only through an Integration of its Channel (ADR 0074): one of another Channel
// is refused on create and on update, and a refused update changes nothing.
func TestSiteBroadcastRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	sms := siteapi.NewOptNilEntityID(idStr(fixtures.IntegrationAcmeSmsID))
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, created := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "Through SMS",
		Variants:      testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{}),
		IntegrationID: sms,
		SegmentID:     siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	_, updated := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.IntegrationID = siteapi.NewNilEntityID(sms.Value)
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)})
	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	refusedCreate := testhelper.SiteRefusal(t, created, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedCreate), "another channel")
	testhelper.SiteRefusal(t, updated, http.StatusBadRequest)
	assert.Equal(t, before.IntegrationID, after.IntegrationID, "a refused update changes nothing")
}

// The list filters by Channel: email lists the email Broadcasts, telegram the Telegram one, sms
// the SMS ones, and together they are all of them.
func TestSiteBroadcastsListFiltersByChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	ctx := t.Context()
	list := func(channel ...siteapi.BroadcastChannel) *siteapi.SiteBroadcastsListOK {
		t.Helper()
		got, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqListsID), Channel: channel})
		require.NoError(t, err)
		page := got
		return page
	}

	everyList := list()
	emailList := list(siteapi.BroadcastChannelEmail)
	telegramList := list(siteapi.BroadcastChannelTelegram)
	smsList := list(siteapi.BroadcastChannelSMS)
	channels := lo.Uniq(lo.Map(emailList.Items, func(b siteapi.SiteBroadcastSummary, _ int) siteapi.BroadcastChannel { return b.Channel }))

	assert.Equal(t, []siteapi.BroadcastChannel{siteapi.BroadcastChannelEmail}, channels)
	names := func(l *siteapi.SiteBroadcastsListOK) []string {
		return lo.Map(l.Items, func(b siteapi.SiteBroadcastSummary, _ int) string { return string(b.Name) })
	}
	assert.ElementsMatch(t, []string{fixtures.BroadcastSqListsEmailOneName, fixtures.BroadcastSqListsEmailTwoName}, names(emailList))
	assert.Equal(t, []string{fixtures.BroadcastSqListsTelegramName}, names(telegramList))
	assert.ElementsMatch(t, []string{fixtures.BroadcastSqListsSmsOneName, fixtures.BroadcastSqListsSmsTwoName, fixtures.BroadcastSqListsSmsThreeName}, names(smsList))
	assert.EqualValues(t, 6, everyList.TotalItems, "together they are all of them")
}
