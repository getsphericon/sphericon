package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SMS and Telegram take Engagement tracking consent as email does (ADR 0120): an SMS Destination is
// the phone number in E.164, a Telegram one the user id a Binding names.

// channelTracking is an observation of a Destination on channel through /api, occurring now.
func channelTracking(channel externalapi.EngagementTrackingChannel, destination string) *externalapi.RecordEngagementTrackingInput {
	return &externalapi.RecordEngagementTrackingInput{Channel: channel, Destination: destination}
}

// provenancesOf are the provenances of the Contact's Events of the action.
func provenancesOf(t *testing.T, env *testhelper.TestEnv, contactID int64, action string) []any {
	t.Helper()
	return lo.FilterMap(env.StoredEvents(t, action), func(e *ent.Event, _ int) (any, bool) {
		return e.Properties["provenance"], lo.FromPtr(e.ContactID) == contactID
	})
}

// A refusal of a Contact's phone through /api is the consent of its SMS Destination, and its
// Event is in the Contact's history; its email keeps its own.
func TestARefusalOfTrackingOfAPhoneIsTheContactsSMSConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	recorded, err := c.EngagementTrackingRefusalsCreate(t.Context(), channelTracking(externalapi.EngagementTrackingChannelSMS, "+1 415 555 0810"), externalapi.EngagementTrackingRefusalsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactTexterPhone, recorded.Response.Consent.Destination, "the number in E.164")
	sms := storedTracking(t, env, fixtures.AcmeID, fixtures.ContactTexterPhone)
	assert.Equal(t, []string{"sms denied imported"}, sms)
	email := storedTracking(t, env, fixtures.AcmeID, fixtures.ContactTexterEmail)
	assert.Empty(t, email, "each Destination keeps its own choice")
	provenances := provenancesOf(t, env, fixtures.ContactTexterID, systemevent.SmsEngagementTrackingDenied)
	assert.Equal(t, []any{"imported"}, provenances)
}

// A refusal of a Telegram user id is the consent of the chat of the Contact Bound to it, and its
// Event is in that Contact's history.
func TestARefusalOfTrackingOfATelegramUserIsTheContactsChatConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.EngagementTrackingRefusalsCreate(t.Context(), channelTracking(externalapi.EngagementTrackingChannelTelegram, fixtures.BindingLiamDestination), externalapi.EngagementTrackingRefusalsCreateParams{})

	require.NoError(t, err)
	stored := storedTracking(t, env, fixtures.AcmeID, fixtures.BindingLiamDestination)
	assert.Equal(t, []string{"telegram denied imported"}, stored)
	provenances := provenancesOf(t, env, fixtures.ContactLiamID, systemevent.TelegramEngagementTrackingDenied)
	assert.Equal(t, []any{"imported"}, provenances)
}

// Only the person lifts a refusal, on SMS and Telegram as on email.
func TestAGrantOverARefusalOfAPhoneOrAChatIsAConflict(t *testing.T) {
	for name, tc := range map[string]struct {
		channel     externalapi.EngagementTrackingChannel
		destination string
		stored      []string
	}{
		"a phone": {externalapi.EngagementTrackingChannelSMS, fixtures.ContactOptlineTrackingPhoneDeniedPhone, []string{"sms denied imported"}},
		"a chat":  {externalapi.EngagementTrackingChannelTelegram, "74840001", []string{"telegram denied imported"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsWrite)

			_, err := c.EngagementTrackingGrantsCreate(t.Context(), channelTracking(tc.channel, tc.destination), externalapi.EngagementTrackingGrantsCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusConflict)
			stored := storedTracking(t, env, fixtures.OptlineID, tc.destination)
			assert.Equal(t, tc.stored, stored)
		})
	}
}

// A contact upsert item may carry the consent of its phone; one that carries it without a phone
// fails alone.
func TestABatchUpsertRecordsTheTrackingConsentOfItsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	refusal := externalapi.NewOptContactEngagementTrackingInput(externalapi.ContactEngagementTrackingInput{
		SMS: externalapi.NewOptEngagementTrackingObservationInput(externalapi.EngagementTrackingObservationInput{State: externalapi.EngagementTrackingStateDenied}),
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Phone: externalapi.NewOptNilString("+14155550833"), EngagementTracking: refusal},
		{Email: externalapi.NewOptNilEmailAddress("tracking-no-phone@example.com"), EngagementTracking: refusal},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })
	assert.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed}, statuses)
	assert.Equal(t, "the contact has no phone", out.Results[1].Error.Value.Detail.Or(""))
	created, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.PhoneEQ("+14155550833")).OnlyID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(out.Results[0].ContactID.Value), created, "the item answers the Contact it created")
	stored := storedTracking(t, env, fixtures.AcmeID, "+14155550833")
	assert.Equal(t, []string{"sms denied imported"}, stored)
}

// Erasure keeps a refusal of a number (by its hash, as it keeps an opt-out), so a Contact made
// again with the number is still not tracked, and drops a grant, so it follows the default.
func TestErasureKeepsARefusalOfTrackingOfANumberAndDropsAGrant(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		number  string
		kept    []string
	}{
		"a refusal": {fixtures.ContactOptlineTrackingPhoneDeniedID, fixtures.ContactOptlineTrackingPhoneDeniedPhone, []string{"sms denied imported"}},
		"a grant":   {fixtures.ContactOptlineTrackingPhoneGrantedID, fixtures.ContactOptlineTrackingPhoneGrantedPhone, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsErase)

			err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(tc.contact)})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t)
			byNumber := storedTracking(t, env, fixtures.OptlineID, tc.number)
			assert.Empty(t, byNumber)
			hashed := storedTracking(t, env, fixtures.OptlineID, phone.Hash(tc.number))
			assert.Equal(t, tc.kept, hashed)
		})
	}
}
