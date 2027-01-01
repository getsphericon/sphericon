package external_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// smsDecision is Send-eligibility of a number on sms for a Broadcast in Acme.
func smsDecision(t *testing.T, env *testhelper.TestEnv, number string) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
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
	storedID, err := scoped.New(env.DB, fixtures.AcmeID).Confirmation().Query().Where(confirmation.DestinationEQ(fixtures.ContactTexterPhone)).OnlyID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, entityIDString(storedID), created.ID)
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
	stored, err := env.Unscoped.Confirmation.Get(t.Context(), fixtures.ConfirmationSmsKeywordID)
	require.NoError(t, err)
	assert.Equal(t, provenance.Keyword, stored.Provenance)
	assert.Empty(t, stored.Wording)
	smsConfirmed := env.QueuedMatching(t, systemevent.SmsConfirmed, nil)
	assert.Empty(t, smsConfirmed)
}

// A stronger provenance replaces a weaker one with its own evidence.
func TestAnImportedConfirmationReplacesACarriedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	const address = fixtures.ConfirmationEmailCarriedDestination
	imported := smsConsent(address)
	imported.Channel = externalapi.ConsentChannelEmail

	answer, err := c.ConfirmationsCreate(t.Context(), imported, externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	rows, err := scoped.New(env.DB, fixtures.AcmeID).Confirmation().Query().Where(confirmation.DestinationEQ(address)).All(t.Context())
	require.NoError(t, err)
	stored := lo.Map(rows, func(r *ent.Confirmation, _ int) string {
		return fmt.Sprintf("%s %s %q %q %q", entityIDString(r.ID), r.Provenance, lo.FromPtr(r.Wording), lo.FromPtr(r.Source), lo.FromPtr(r.Brand))
	})
	assert.Equal(t, []string{fmt.Sprintf(`%s imported %q "checkout form" "Acme"`, answer.Response.ID, imported.Wording)}, stored)
	env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{"email": address, "provenance": "imported"})
}

// Consent to text is refused on Telegram, for a number with no country code and without its evidence,
// and none is stored.
func TestAnSMSConfirmationIsRefused(t *testing.T) {
	onTelegram := smsConsent("123456789")
	onTelegram.Channel = externalapi.ConsentChannelTelegram
	blankBrand := smsConsent(fixtures.ContactTexterPhone)
	blankBrand.Brand = "  "

	for name, form := range map[string]*externalapi.CreateConfirmationInput{
		"on Telegram":            onTelegram,
		"without a country code": smsConsent("(415) 555-0810"),
		"without a brand":        blankBrand,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			confirmations := scoped.New(env.DB, fixtures.AcmeID).Confirmation().Query()
			before, err := confirmations.Clone().IDs(t.Context())
			require.NoError(t, err)

			_, err = c.ConfirmationsCreate(t.Context(), form, externalapi.ConfirmationsCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			after, err := confirmations.Clone().IDs(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, before, after)
			published := env.QueuedMessages(t, systemevent.SmsConfirmed, systemevent.EmailConfirmed)
			assert.Empty(t, published)
		})
	}
}

// An SMS opt-out that reached the Workspace by another route blocks the number on every sender, and
// the Contact whose phone it is records it.
func TestAnOffChannelSMSOptOutBlocksTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	createdAnswer, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination: "+1 415 555 0810",
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	created := createdAnswer.Response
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

// Recording consent after an opt-out does not lift it.
func TestAnSMSConfirmationDoesNotLiftAnOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.ConfirmationsCreate(t.Context(), smsConsent(fixtures.ContactOptlineTextLeftPhone), externalapi.ConfirmationsCreateParams{})

	require.NoError(t, err)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.SMS, fixtures.ContactOptlineTextLeftPhone, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
}

// An opt-out of everything on sms drops the number's Confirmation, however strong: stale consent
// never reactivates.
func TestAnSMSOptOutDropsTheNumbersConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination: fixtures.ConfirmationSmsKeywordDestination,
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	kept, err := env.Unscoped.Confirmation.Query().Where(confirmation.ID(fixtures.ConfirmationSmsKeywordID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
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
	standing := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactTexterPhone)
	assert.Empty(t, standing)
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
