package external_test

import (
	"testing"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"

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

// A WhatsApp Confirmation an API client records keeps its evidence in whatsapp.confirmed, on the
// Contact whose phone the number is, and makes the number eligible (ADR 0077).
func TestAnAPIAssertedWhatsAppConfirmationRecordsItsEvidence(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	before := whatsAppDecision(t, env, fixtures.ContactTexterPhone)

	created, err := c.ConfirmationsCreate(t.Context(), whatsAppConsent("+1 (415) 555-0810"), externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, skipreason.NoConfirmation, before.Reason)
	assert.Equal(t, fixtures.ContactTexterPhone, created.Response.Destination)
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, created.Response.Provenance)
	after := whatsAppDecision(t, env, fixtures.ContactTexterPhone)
	assert.True(t, after.Eligible)
	env.QueuedOne(t, systemevent.WhatsappConfirmed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "provenance": "imported",
		"wording": "Yes, send me offers from Acme on WhatsApp.", "source": "checkout form", "brand": "Acme",
	})
	smsConfirmed := env.QueuedMatching(t, systemevent.SmsConfirmed, nil)
	assert.Empty(t, smsConfirmed, "sms.confirmed is sms's")
}

// A Contact whose number holds a Confirmation reads may_receive on WhatsApp.
func TestTheConsentReadShowsAConfirmedWhatsAppNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineWhatsAppConfirmedID)})

	require.NoError(t, err)
	whatsApp := channelOf(t, read, externalapi.ChannelStateChannelWhatsapp)
	assert.Equal(t, externalapi.ChannelStateMayReceive, whatsApp.State)
}

// whatsAppDecision is Send eligibility of a number on whatsapp for a Broadcast in Acme.
func whatsAppDecision(t *testing.T, env *testhelper.TestEnv, number string) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.WhatsApp, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	return d
}

// An opt-out recorded by an API client records whatsapp.unsubscribed and leaves the number not
// eligible, though it is confirmed.
func TestAManualWhatsAppOptOutRecordsUnsubscribedAndStopsTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const number = fixtures.ContactOptlineWhatsAppConfirmedPhone
	marketing := eligibility.Marketing(sendingsource.Broadcasts())
	before := eligibleIn(t, env, fixtures.OptlineID, channels.WhatsApp, number, marketing)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelWhatsapp), Destination: number,
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	assert.True(t, before.Eligible)
	after := eligibleIn(t, env, fixtures.OptlineID, channels.WhatsApp, number, marketing)
	assert.Equal(t, skipreason.UnsubscribedEverything, after.Reason)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": number, "contactId": fixtures.ContactOptlineWhatsAppConfirmedID, "via": "api",
	})
	texts := env.QueuedMatching(t, systemevent.SmsUnsubscribed, nil)
	assert.Empty(t, texts, "sms is not stopped")
}

// A number that opted out reads opted_out, with its Confirmation and the opt-out in its history.
func TestTheConsentReadShowsAWhatsAppOptOutInItsHistory(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineWhatsAppLeftID)})

	require.NoError(t, err)
	whatsApp := channelOf(t, read, externalapi.ChannelStateChannelWhatsapp)
	assert.Equal(t, externalapi.ChannelStateOptedOut, whatsApp.State)
	kinds := lo.FlatMap(whatsApp.History, func(h externalapi.DestinationConsentHistory, _ int) []externalapi.ConsentHistoryKind {
		return lo.Map(h.Entries, func(e externalapi.ConsentHistoryEntry, _ int) externalapi.ConsentHistoryKind { return e.Kind })
	})
	assert.ElementsMatch(t, []externalapi.ConsentHistoryKind{externalapi.ConsentHistoryKindConfirmed, externalapi.ConsentHistoryKindOptedOut}, kinds)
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
	isMayReceive, isNotNone := externalapi.ChannelStateOperator("is"), externalapi.ChannelStateOperator("isNot")
	mayReceive, none := externalapi.ChannelState("may_receive"), externalapi.ChannelState("none")
	for name, tc := range map[string]struct {
		email    string
		operator externalapi.ChannelStateOperator
		state    externalapi.ChannelState
		count    int32
	}{
		"unconfirmed may receive": {fixtures.ContactOptlineWhatsAppUnconfirmedEmail, isMayReceive, mayReceive, 0},
		"unconfirmed has a state": {fixtures.ContactOptlineWhatsAppUnconfirmedEmail, isNotNone, none, 1},
		"confirmed may receive":   {"whatsapp-confirmed@optline.test", isMayReceive, mayReceive, 1},
		"confirmed has a state":   {"whatsapp-confirmed@optline.test", isNotNone, none, 1},
		"opted out may receive":   {"whatsapp-left@optline.test", isMayReceive, mayReceive, 0},
		"opted out has a state":   {"whatsapp-left@optline.test", isNotNone, none, 1},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			states := testhelper.JSONOf(t, &externalapi.ChannelStateLeafInput{
				Kind: externalapi.ChannelStateLeafInputKindChannelState, Channel: externalapi.ChannelStateChannelWhatsapp,
				Operator: tc.operator, States: []externalapi.ChannelState{tc.state},
			})
			def := testhelper.GroupOf(t, conditiontree.And, emailIs(t, tc.email), states)
			form := &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))}

			preview, err := c.SegmentsPreview(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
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
	c := optline(t, env, apitokens.ScopeContactsErase)
	const number = fixtures.ContactOptlineWhatsAppLeftPhone

	err := c.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyErasureInput{Address: number}, externalapi.PrivacyErasuresCreateParams{})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.WhatsApp, number, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
	held, err := scoped.New(env.DB, fixtures.OptlineID).Contact().Query().Where(contact.PhoneEQ(number)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, held, "the number is erased")
}
