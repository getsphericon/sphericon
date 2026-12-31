package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestAMergeMovesTheChosenAddressAndFillsTheSurvivorsEmptyFields(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	chosen := linkedContact{fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ContactAliceID, fixtures.ContactAliceEmail}
	chosen.confirms(t, env, true)
	proof := chosen.verification(t, env)
	require.True(t, proof.Value.Captured)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactAliceID), TakeEmail: true}
	preview, err := actor.SiteContactMergesPreview(t.Context(), &choice, params)
	require.NoError(t, err)
	assert.Equal(t, []string{"email"}, preview.DroppedKeys)
	err = actor.SiteContactMergesCreate(t.Context(), &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(params))
	require.NoError(t, err)
	got, err := actor.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams(params))
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, got.Email)
	assert.Equal(t, proof, got.EmailVerification)
	assert.Equal(t, "Alice", got.FirstName)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactDelete)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.ContactDelete}, actions)
	assert.Equal(t, string(choice.OtherID), entries[0].TargetID)
	aliceExists := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).ExistX(t.Context())
	assert.False(t, aliceExists)
}

func TestARegularMemberCannotPreviewOrMergeContacts(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactAliceID)}
	_, err := actor.SiteContactMergesPreview(t.Context(), &choice, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	err = actor.SiteContactMergesCreate(t.Context(), &siteapi.SiteContactMergeInput{Choice: choice}, siteapi.SiteContactMergesCreateParams(params))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestAMergeRefusesAnEditSinceThePreview(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactAliceID)}
	preview, err := actor.SiteContactMergesPreview(ctx, &choice, params)
	require.NoError(t, err)
	body := testhelper.SiteContactEdit(ctx, t, actor, fixtures.AcmeID, fixtures.ContactBobID, func(in *siteapi.SiteUpdateContactInput) {
		in.FirstName = "Robert"
	})
	updated, err := actor.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams(params))
	require.NoError(t, err)
	assert.Equal(t, "Robert", updated.FirstName)
	err = actor.SiteContactMergesCreate(ctx, &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(params))
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	aliceExists := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).ExistX(ctx)
	assert.True(t, aliceExists)
}

func TestMergeWebhookExportAndErasureFollowTheSurvivor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.InitechID), ContactID: idStr(fixtures.ContactBystanderID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactErasableID)}
	preview, err := actor.SiteContactMergesPreview(ctx, &choice, params)
	require.NoError(t, err)
	err = actor.SiteContactMergesCreate(ctx, &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(params))
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	delivery := env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WebhookEndpointID(fixtures.WebhookInitechID), webhookdelivery.EventType(systemevent.ContactMerged)).OnlyX(ctx)
	assert.Equal(t, new(int64(fixtures.ContactBystanderID)), delivery.ContactID)
	assert.NotContains(t, string(delivery.Body), fixtures.ContactErasableEmail)
	assert.NotContains(t, string(delivery.Body), fixtures.ContactErasablePhone)
	export, err := actor.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams(params))
	require.NoError(t, err)
	doc := readSiteExport(t, export)
	assert.True(t, slices.ContainsFunc(doc.Events, func(e siteapi.ContactExportEvent) bool { return testhelper.Key(e.ID) == fixtures.EventErasableCustomID }))
	require.NoError(t, actor.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams(params)))
	eventExists := env.Unscoped.Event.Query().Where(event.ID(fixtures.EventErasableCustomID)).ExistX(ctx)
	assert.False(t, eventExists)
	confirmationExists := env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationErasableID)).ExistX(ctx)
	assert.False(t, confirmationExists)
}

func TestMergedExportIncludesTheDetachedRecipientThroughItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.AcmeID), ContactID: idStr(fixtures.ContactEmmaID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactLiamID)}
	preview, err := actor.SiteContactMergesPreview(ctx, &choice, params)
	require.NoError(t, err)
	err = actor.SiteContactMergesCreate(ctx, &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(params))
	require.NoError(t, err)
	export, err := actor.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams(params))
	require.NoError(t, err)
	doc := readSiteExport(t, export)
	included := slices.ContainsFunc(doc.BroadcastRecipients, func(r siteapi.ContactExportBroadcastRecipient) bool {
		return testhelper.Key(r.ID) == fixtures.BroadcastRecipientSentID
	})
	assert.True(t, included)
}

func TestErasingTheSurvivorHashesTrackingRefusalsOnTheDroppedPhone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: idStr(fixtures.InitechID), ContactID: idStr(fixtures.ContactErasableID)}
	choice := siteapi.SiteContactMergeChoice{OtherID: idStr(fixtures.ContactRefuserID)}
	preview, err := actor.SiteContactMergesPreview(ctx, &choice, params)
	require.NoError(t, err)
	err = actor.SiteContactMergesCreate(ctx, &siteapi.SiteContactMergeInput{Choice: choice, Token: preview.Token}, siteapi.SiteContactMergesCreateParams(params))
	require.NoError(t, err)
	before := env.Unscoped.EngagementTrackingConsent.GetX(ctx, fixtures.TrackingRefuserSMSID)
	assert.Equal(t, fixtures.ContactRefuserPhone, before.Destination)
	require.NoError(t, actor.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams(params)))
	after := env.Unscoped.EngagementTrackingConsent.GetX(ctx, fixtures.TrackingRefuserSMSID)
	assert.Equal(t, phone.Erased(fixtures.ContactRefuserPhone), after.Destination)
	assert.Nil(t, after.ErasureContactID)
}
