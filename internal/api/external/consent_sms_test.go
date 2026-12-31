package external_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// smsDecision is Send-eligibility of a number on sms for a Broadcast in Acme.
func smsDecision(t *testing.T, env *testhelper.TestEnv, number string) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	return d
}

func smsConsent(destination string) *externalapi.CreateConfirmationInput {
	return &externalapi.CreateConfirmationInput{
		Channel:     externalapi.ConsentChannelSMS,
		Destination: destination,
		Wording:     "Yes, text me offers from Acme. Reply STOP to opt out.",
		Source:      "checkout form",
		Brand:       "Acme",
	}
}

// A number is not texted until an API client records the consent it collected; the evidence lands
// in sms.confirmed, never in email's email.confirmed, and the number becomes eligible on sms
// (ADR 0077).
func TestAnAPIAssertedSMSConfirmationRecordsItsEvidenceAndMakesTheNumberEligible(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	before := smsDecision(t, env, fixtures.ContactTexterPhone)

	createdAnswer, err := c.ConfirmationsCreate(t.Context(), smsConsent("+1 (415) 555-0810"), externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, skipreason.NoConfirmation, before.Reason)
	assert.Equal(t, fixtures.ContactTexterPhone, created.Destination)
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, created.Provenance)
	assert.Equal(t, "Acme", created.Brand.Value)
	after := smsDecision(t, env, fixtures.ContactTexterPhone)
	assert.True(t, after.Eligible)
	env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "provenance": "imported",
		"wording": "Yes, text me offers from Acme. Reply STOP to opt out.", "source": "checkout form", "brand": "Acme",
	})
	emailConfirmed := env.QueuedMatching(t, systemevent.EmailConfirmed, nil)
	assert.Empty(t, emailConfirmed, "email.confirmed is email's")
}

// A weaker provenance never replaces a stronger one: an import over a START keeps the START and
// records no second Event.
func TestAnImportedSMSConfirmationLeavesAStrongerOneStanding(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	standingAnswer, err := c.ConfirmationsCreate(t.Context(), smsConsent(fixtures.ConfirmationSmsKeywordDestination), externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	standing := standingAnswer.Response
	assert.Equal(t, externalapi.ConfirmationProvenanceKeyword, standing.Provenance)
	assert.True(t, standing.Wording.Null, "the START carries no wording")
	smsConfirmed := env.QueuedMatching(t, systemevent.SmsConfirmed, nil)
	assert.Empty(t, smsConfirmed)
}

// A stronger provenance replaces a weaker one with its own evidence.
func TestAnImportedConfirmationReplacesACarriedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	imported := smsConsent(fixtures.ConfirmationEmailCarriedDestination)
	imported.Channel = externalapi.ConsentChannelEmail

	standingAnswer, err := c.ConfirmationsCreate(t.Context(), imported, externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	standing := standingAnswer.Response
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, standing.Provenance)
	assert.Equal(t, "checkout form", standing.Source.Value)
	confirmed := env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{"email": fixtures.ConfirmationEmailCarriedDestination})
	assert.Equal(t, "imported", confirmed.Data["provenance"])
}

func TestAnSMSConfirmationIsRefusedOnTelegramWithoutACountryCodeOrWithoutEvidence(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	onTelegram := smsConsent("123456789")
	onTelegram.Channel = externalapi.ConsentChannelTelegram
	blankBrand := smsConsent(fixtures.ContactTexterPhone)
	blankBrand.Brand = "  "

	_, telegram := c.ConfirmationsCreate(t.Context(), onTelegram, externalapi.ConfirmationsCreateParams{})
	_, local := c.ConfirmationsCreate(t.Context(), smsConsent("(415) 555-0810"), externalapi.ConfirmationsCreateParams{})
	_, brand := c.ConfirmationsCreate(t.Context(), blankBrand, externalapi.ConfirmationsCreateParams{})

	testhelper.ExternalRefusal(t, telegram, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, local, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, brand, http.StatusBadRequest)
	decision := smsDecision(t, env, fixtures.ContactTexterPhone)
	assert.Equal(t, skipreason.NoConfirmation, decision.Reason)
}

// An SMS opt-out that reached the Workspace by another route blocks the number on every sender,
// even with a Confirmation, and recording consent afterwards does not lift it.
func TestAnOffChannelSMSOptOutBlocksTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	resAnswer, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination: "+1 415 555 0810",
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	res := resAnswer.Response
	_, err = c.ConfirmationsCreate(t.Context(), smsConsent(fixtures.ContactTexterPhone), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)

	created := res
	assert.Equal(t, externalapi.ConsentChannelSMS, created.Channel)
	assert.Equal(t, fixtures.ContactTexterPhone, created.Destination)
	assert.Equal(t, externalapi.SendingSource{Kind: externalapi.SendingSourceKindEverything}, created.SendingSource)
	decision := smsDecision(t, env, fixtures.ContactTexterPhone)
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
	unsubscribed := env.QueuedOne(t, systemevent.SmsUnsubscribed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "via": events.UnsubscribedByAPI,
	})
	assert.Equal(t, strconv.Itoa(fixtures.ContactTexterID), fmt.Sprint(unsubscribed.Data["contactId"]), "the Contact whose phone it is records the opt-out")
}

// An opt-out of everything on sms drops the number's Confirmation, however strong: stale consent
// never reactivates, so an import after it stands instead of the START it would not replace.
func TestAnSMSOptOutDropsTheNumbersConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination: fixtures.ConfirmationSmsKeywordDestination,
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	resAnswer, err := c.ConfirmationsCreate(t.Context(), smsConsent(fixtures.ConfirmationSmsKeywordDestination), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	res := resAnswer.Response

	standing := res
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, standing.Provenance)
}

func TestAnSMSOptOutIsForEverything(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:       externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination:   fixtures.ContactTexterPhone,
		SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts()),
	}, externalapi.UnsubscribesCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// The import (the batch upsert) records an imported Confirmation from an item's consent columns;
// an item without them leaves its number unreachable on sms, and consent without a phone fails
// that item alone.
func TestABatchUpsertRecordsSMSConsentFromItsItems(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	evidence := externalapi.NewOptImportedConsentEvidence(externalapi.ImportedConsentEvidence{
		Wording: "Text me offers", Source: "store signup sheet", Brand: "Acme",
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("sms-yes@example.com"), Phone: externalapi.NewOptNilString("+14155550830"), SMSConsent: evidence},
		{Email: externalapi.NewOptNilEmailAddress("sms-none@example.com"), Phone: externalapi.NewOptNilString("+14155550831")},
		{Email: externalapi.NewOptNilEmailAddress("sms-nophone@example.com"), SMSConsent: evidence},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := []externalapi.ContactBatchStatus{out.Results[0].Status, out.Results[1].Status, out.Results[2].Status}
	assert.Equal(t, []externalapi.ContactBatchStatus{
		externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed,
	}, statuses)
	withConsent := smsDecision(t, env, "+14155550830")
	assert.True(t, withConsent.Eligible)
	withoutConsent := smsDecision(t, env, "+14155550831")
	assert.Equal(t, skipreason.NoConfirmation, withoutConsent.Reason)
	smsConfirmed := env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{"phone": "+14155550830"})
	assert.Equal(t, "store signup sheet", smsConfirmed.Data["source"])
	emailConfirmed := env.QueuedMatching(t, systemevent.EmailConfirmed, nil)
	assert.Empty(t, emailConfirmed, "email.confirmed is email's")
}
