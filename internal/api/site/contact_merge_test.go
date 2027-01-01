package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// mergeToken is the token of the preview of the merge of choice into the Contact.
func mergeToken(t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64, choice contactmerge.Choice) string {
	t.Helper()
	preview, err := testhelper.Module[*contactmerge.UseCase](env).Preview(t.Context(), scoped.New(env.DB, workspaceID), contactID, choice)
	require.NoError(t, err)
	return preview.Token
}

// mergedInto merges the other Contact into the kept one, as the Owner userID does.
func mergedInto(t *testing.T, env *testhelper.TestEnv, workspaceID, kept, other, userID int64) {
	t.Helper()
	choice := contactmerge.Choice{OtherID: other}
	token := mergeToken(t, env, workspaceID, kept, choice)
	// test writes: a sequence under test: what the merge keeps of the other person is what the later export or erasure must reach
	err := testhelper.Module[*contactmerge.UseCase](env).Merge(t.Context(), scoped.New(env.DB, workspaceID), kept,
		contactmerge.Confirmation{Choice: choice, Token: token, UserID: userID})
	require.NoError(t, err)
}

func TestSiteContactMergesPreviewNamesTheDroppedKeys(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID), TakeEmail: true}

	preview, err := john.SiteContactMergesPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{"email"}, preview.DroppedKeys)
}

// Bob takes Owen's address with how it was verified, by a press of Confirm in a Captured message, and
// Owen's name, which Bob lacks.
func TestSiteContactMergesCreateMovesTheChosenAddressAndFillsTheEmptyFields(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeInput{
		Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactOptedOutOfBroadcastsID), TakeEmail: true},
		Token: mergeToken(t, env, fixtures.AcmeID, fixtures.ContactBobID,
			contactmerge.Choice{OtherID: fixtures.ContactOptedOutOfBroadcastsID, TakeEmail: true}),
	}

	err := john.SiteContactMergesCreate(t.Context(), form, params)

	require.NoError(t, err)
	bob := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	assert.Equal(t, fixtures.ContactOptedOutOfBroadcastsEmail, bob.Email.String())
	assert.Equal(t, new(emailverifiedvia.Person), bob.EmailVerifiedVia)
	assert.True(t, bob.EmailVerifiedCaptured)
	assert.Equal(t, new("Owen"), bob.FirstName)
	otherExists := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactOptedOutOfBroadcastsID)).ExistX(t.Context())
	assert.False(t, otherExists)
}

// The merge is recorded as the deletion of the other Contact.
func TestSiteContactMergesCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeInput{
		Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID)},
		Token:  mergeToken(t, env, fixtures.AcmeID, fixtures.ContactBobID, contactmerge.Choice{OtherID: fixtures.ContactAliceID}),
	}

	err := john.SiteContactMergesCreate(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.ContactDelete)
	require.Equal(t, []auditaction.Action{auditaction.ContactDelete}, auditActions(entries))
	assert.Equal(t, testhelper.ID(fixtures.ContactAliceID), entries[0].TargetID)
}

func TestSiteContactMergesPreviewIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactMergesPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID)}

	_, err := mary.SiteContactMergesPreview(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteContactMergesCreateIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeInput{Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID)}}

	err := mary.SiteContactMergesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// A merge is confirmed on what its preview showed: an edit of the Contact since refuses it.
func TestSiteContactMergesCreateRefusesAnEditSinceThePreview(t *testing.T) {
	env := testhelper.Setup(t)
	token := mergeToken(t, env, fixtures.AcmeID, fixtures.ContactBobID, contactmerge.Choice{OtherID: fixtures.ContactAliceID})
	// test writes: a sequence under test: the edit made after the preview is what the merge is refused for
	_, err := testhelper.Module[*contacts.Module](env).Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactBobID,
		contacts.UpdateInput{Origin: createdvia.Manual, FirstName: patch.Set("Robert")})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteContactMergeInput{Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID)}, Token: token}

	err = john.SiteContactMergesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	aliceExists := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).ExistX(t.Context())
	assert.True(t, aliceExists)
}

// The webhook of a merge names the Contact kept, and nothing of the other person's.
func TestSiteContactMergesCreateIsDeliveredToTheWebhookEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactMergesCreateParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactBystanderID)}
	form := &siteapi.SiteContactMergeInput{
		Choice: siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactErasableID)},
		Token:  mergeToken(t, env, fixtures.InitechID, fixtures.ContactBystanderID, contactmerge.Choice{OtherID: fixtures.ContactErasableID}),
	}

	err := olga.SiteContactMergesCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	delivery := env.Unscoped.WebhookDelivery.Query().
		Where(webhookdelivery.WebhookEndpointID(fixtures.WebhookInitechID), webhookdelivery.EventType(systemevent.ContactMerged)).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.ContactBystanderID)), delivery.ContactID)
	assert.NotContains(t, string(delivery.Body), fixtures.ContactErasableEmail)
	assert.NotContains(t, string(delivery.Body), fixtures.ContactErasablePhone)
}

// The Data export of the kept Contact holds the history of both.
func TestSiteContactDataExportsCreateHoldsTheEventsOfAMergedContact(t *testing.T) {
	env := testhelper.Setup(t)
	mergedInto(t, env, fixtures.InitechID, fixtures.ContactBystanderID, fixtures.ContactErasableID, fixtures.InitechOwnerOlgaID)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactBystanderID)}

	export, err := olga.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	doc := readSiteExport(t, export)
	eventIDs := lo.Map(doc.Events, func(e siteapi.ContactExportEvent, _ int) int64 { return testhelper.Key(e.ID) })
	assert.Contains(t, eventIDs, int64(fixtures.EventErasableCustomID))
}

// Liam's Recipient of a Broadcast both received is detached by the merge, and is still in the export of
// the kept Contact, through its message.
func TestSiteContactDataExportsCreateHoldsTheDetachedRecipientOfAMergedContact(t *testing.T) {
	env := testhelper.Setup(t)
	mergedInto(t, env, fixtures.AcmeID, fixtures.ContactEmmaID, fixtures.ContactLiamID, fixtures.OwnerJohnID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactEmmaID)}

	export, err := john.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	doc := readSiteExport(t, export)
	recipientIDs := lo.Map(doc.BroadcastRecipients, func(r siteapi.ContactExportBroadcastRecipient, _ int) int64 { return testhelper.Key(r.ID) })
	assert.Contains(t, recipientIDs, int64(fixtures.BroadcastRecipientSentID))
}

// The erasure of the kept Contact removes the history the merge brought to it.
func TestSiteContactsDeleteErasesTheHistoryOfAMergedContact(t *testing.T) {
	env := testhelper.Setup(t)
	mergedInto(t, env, fixtures.InitechID, fixtures.ContactBystanderID, fixtures.ContactErasableID, fixtures.InitechOwnerOlgaID)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactBystanderID)}

	err := olga.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	eventExists := env.Unscoped.Event.Query().Where(event.ID(fixtures.EventErasableCustomID)).ExistX(t.Context())
	assert.False(t, eventExists)
	confirmationExists := env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationErasableID)).ExistX(t.Context())
	assert.False(t, confirmationExists)
}

// The phone the merge dropped still refuses tracking: the erasure of the kept Contact leaves its hash.
func TestSiteContactsDeleteHashesTheTrackingRefusalOfTheDroppedPhone(t *testing.T) {
	env := testhelper.Setup(t)
	mergedInto(t, env, fixtures.InitechID, fixtures.ContactErasableID, fixtures.ContactRefuserID, fixtures.InitechOwnerOlgaID)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactErasableID)}

	err := olga.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	refusal := env.Unscoped.EngagementTrackingConsent.GetX(t.Context(), fixtures.TrackingRefuserSMSID)
	assert.Equal(t, phone.Erased(fixtures.ContactRefuserPhone), refusal.Destination)
	assert.Nil(t, refusal.ErasureContactID)
}
