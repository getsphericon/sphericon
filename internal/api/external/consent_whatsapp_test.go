package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func whatsAppConsent(destination string) *externalapi.CreateConfirmationInput {
	return &externalapi.CreateConfirmationInput{
		Channel:     externalapi.ConsentChannelWhatsapp,
		Destination: destination,
		Wording:     "Yes, send me offers from Acme on WhatsApp.",
		Source:      "checkout form",
		Brand:       "Acme",
	}
}

// A WhatsApp Confirmation an API client records keeps its evidence in whatsapp.confirmed and shows
// on the Contact whose phone the number is (ADR 0077).
func TestAnAPIAssertedWhatsAppConfirmationRecordsItsEvidenceAndShowsOnTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	before := channelOf(t, consentOf(t, c, fixtures.ContactTexterID), externalapi.ChannelStateChannelWhatsapp)

	created, err := c.ConfirmationsCreate(t.Context(), whatsAppConsent("+1 (415) 555-0810"), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	after := channelOf(t, consentOf(t, c, fixtures.ContactTexterID), externalapi.ChannelStateChannelWhatsapp)

	assert.Equal(t, externalapi.ChannelStateNeedsConfirmation, before.State)
	assert.Equal(t, externalapi.ChannelStateMayReceive, after.State)
	assert.Equal(t, fixtures.ContactTexterPhone, created.Response.Destination)
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, created.Response.Provenance)
	env.QueuedOne(t, systemevent.WhatsappConfirmed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "provenance": "imported",
		"wording": "Yes, send me offers from Acme on WhatsApp.", "source": "checkout form", "brand": "Acme",
	})
	smsConfirmed := env.QueuedMatching(t, systemevent.SmsConfirmed, nil)
	assert.Empty(t, smsConfirmed, "sms.confirmed is sms's")
}

// whatsAppDecision is Send eligibility of a number on whatsapp for a Broadcast in Acme.
func whatsAppDecision(t *testing.T, env *testhelper.TestEnv, number string) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.WhatsApp, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	return d
}

// An opt-out recorded by an API client records whatsapp.unsubscribed, leaves the number not
// eligible and shows in the Contact's consent history.
func TestAManualWhatsAppOptOutRecordsUnsubscribedAndStopsTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	_, err := c.ConfirmationsCreate(ctx, whatsAppConsent(fixtures.ContactTexterPhone), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	before := whatsAppDecision(t, env, fixtures.ContactTexterPhone)

	_, err = c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelWhatsapp), Destination: fixtures.ContactTexterPhone,
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	after := whatsAppDecision(t, env, fixtures.ContactTexterPhone)
	read := channelOf(t, consentOf(t, c, fixtures.ContactTexterID), externalapi.ChannelStateChannelWhatsapp)

	assert.True(t, before.Eligible)
	assert.False(t, after.Eligible)
	assert.Equal(t, skipreason.UnsubscribedEverything, after.Reason)
	assert.Equal(t, externalapi.ChannelStateOptedOut, read.State)
	kinds := lo.FlatMap(read.History, func(h externalapi.DestinationConsentHistory, _ int) []externalapi.ConsentHistoryKind {
		return lo.Map(h.Entries, func(e externalapi.ConsentHistoryEntry, _ int) externalapi.ConsentHistoryKind { return e.Kind })
	})
	texts := env.QueuedMatching(t, systemevent.SmsUnsubscribed, nil)
	assert.ElementsMatch(t, []externalapi.ConsentHistoryKind{externalapi.ConsentHistoryKindConfirmed, externalapi.ConsentHistoryKindOptedOut}, kinds)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "via": "api",
	})
	assert.Empty(t, texts, "sms is not stopped")
}

// A batch upsert records the WhatsApp consent an item carries, and fails an item that carries it
// with no phone.
func TestABatchUpsertRecordsTheWhatsAppConsentOfAnItem(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	evidence := externalapi.NewOptImportedConsentEvidence(externalapi.ImportedConsentEvidence{Wording: "Send me offers on WhatsApp", Source: "old platform", Brand: "Acme"})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("wa-yes@example.com"), Phone: externalapi.NewOptNilString("+14155550840"), WhatsappConsent: evidence},
		{Email: externalapi.NewOptNilEmailAddress("wa-nophone@example.com"), WhatsappConsent: evidence},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	statuses := []externalapi.ContactBatchStatus{out.Results[0].Status, out.Results[1].Status}
	decision := whatsAppDecision(t, env, "+14155550840")

	assert.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed}, statuses)
	assert.True(t, decision.Eligible)
	env.QueuedOne(t, systemevent.WhatsappConfirmed, map[string]any{
		"phone": "+14155550840", "provenance": "imported", "wording": "Send me offers on WhatsApp", "source": "old platform", "brand": "Acme",
	})
}

// `whatsapp is may_receive` matches a confirmed, not opted-out number only; `whatsapp is not none`
// matches every Contact with a phone number (ADR 0213).
func TestWhatsAppChannelStateConditions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeSegmentsRead)
	count := func(operator, state string) int64 {
		t.Helper()
		states := testhelper.JSONOf(t, &externalapi.ChannelStateLeafInput{
			Kind: externalapi.ChannelStateLeafInputKindChannelState, Channel: externalapi.ChannelStateChannelWhatsapp,
			Operator: externalapi.ChannelStateOperator(operator), States: []externalapi.ChannelState{externalapi.ChannelState(state)},
		})
		def := testhelper.GroupOf(t, conditiontree.And, emailIs(t, fixtures.ContactTexterEmail), states)
		out, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))})
		require.NoError(t, err)
		return int64(out.Count)
	}

	unconfirmed := []int64{count("is", "may_receive"), count("isNot", "none")}
	_, err := c.ConfirmationsCreate(ctx, whatsAppConsent(fixtures.ContactTexterPhone), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	confirmed := []int64{count("is", "may_receive"), count("isNot", "none")}
	_, err = c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelWhatsapp), Destination: fixtures.ContactTexterPhone,
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	optedOut := []int64{count("is", "may_receive"), count("isNot", "none")}

	assert.Equal(t, []int64{0, 1}, unconfirmed)
	assert.Equal(t, []int64{1, 1}, confirmed)
	assert.Equal(t, []int64{0, 1}, optedOut)
}

// An Engagement tracking decision on a WhatsApp number records the whatsapp pair, and SMS's
// consent is its own.
func TestAWhatsAppTrackingDecisionRecordsTheWhatsAppEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	_, err := c.EngagementTrackingRefusalsCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelWhatsapp, Destination: fixtures.ContactTexterPhone,
	}, externalapi.EngagementTrackingRefusalsCreateParams{})
	require.NoError(t, err)

	texts := env.QueuedMatching(t, systemevent.SmsEngagementTrackingDenied, nil)

	env.QueuedOne(t, systemevent.WhatsappEngagementTrackingDenied, map[string]any{
		"destination": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "provenance": "imported",
	})
	assert.Empty(t, texts)
}

// An Erasure keeps the number's WhatsApp opt-out, by the number's hash:
// whoever gets the number next is still opted out (ADR 0021).
func TestAnErasureKeepsAWhatsAppOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	_, err := c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelWhatsapp), Destination: fixtures.ContactTexterPhone,
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	err = c.PrivacyErasuresCreate(ctx, &externalapi.PrivacyErasureInput{Address: fixtures.ContactTexterPhone}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)

	decision := whatsAppDecision(t, env, fixtures.ContactTexterPhone)

	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
}
