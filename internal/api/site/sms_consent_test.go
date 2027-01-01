package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// A member records, in the app, the consent a Contact's phone gave elsewhere (ADR 0066, 0077).
func TestAMemberRecordsTheSMSConsentOfAContactsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSMSConsentsCreateConfirmationParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactTexterID)}
	form := &siteapi.ConsentEvidence{Wording: "Text me about orders and offers", Source: "phone call", Brand: "Acme"}

	confirmed, err := mary.SiteSMSConsentsCreateConfirmation(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConfirmationProvenanceImported, confirmed.Confirmation.Value.Provenance)
	assert.Equal(t, siteapi.NewNilString("phone call"), confirmed.Confirmation.Value.Source)
	stored := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.AcmeID), confirmation.ChannelEQ(channels.SMS), confirmation.Destination(fixtures.ContactTexterPhone)).
		OnlyX(t.Context())
	evidence := lo.Map([]*string{stored.Wording, stored.Source, stored.Brand}, func(part *string, _ int) string { return lo.FromPtr(part) })
	assert.Equal(t, []string{form.Wording, form.Source, form.Brand}, evidence)
	decision, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{
		Channel: channels.SMS, Destination: fixtures.ContactTexterPhone, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	assert.True(t, decision.Eligible)
	env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "source": "phone call",
	})
	emailConfirmed := env.QueuedMatching(t, systemevent.EmailConfirmed, nil)
	assert.Empty(t, emailConfirmed, "email.confirmed is email's")
}

// An opt-out of everything that reached the member off-channel drops the phone's stale Confirmation.
func TestAMembersSMSOptOutDropsTheConsentOfAContactsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := optOutParams(fixtures.AcmeID, fixtures.ContactTexterConfirmedID)
	form := optOutOf(siteapi.ChannelStateChannelSMS, sendingsource.Everything())

	err := mary.SiteContactOptOutsCreate(t.Context(), form, params)

	require.NoError(t, err)
	confirmed := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.AcmeID), confirmation.Destination(fixtures.ContactTexterConfirmedPhone)).ExistX(t.Context())
	assert.False(t, confirmed)
	optOut := env.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.Destination(fixtures.ContactTexterConfirmedPhone), unsubscribe.SendingSourceEQ(sendingsource.KindEverything)).
		OnlyX(t.Context())
	assert.Equal(t, channels.SMS, optOut.Channel)
	assert.Equal(t, new(unsubscribevia.Manual), optOut.Via)
}

// The Contact's page reads the SMS of a phone nobody asked yet.
func TestSiteContactConsentsGetOfAPhoneWithNoConsent(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactTexterID)}

	sms := siteChannelOf(t, mary, params, siteapi.ChannelStateChannelSMS)

	assert.Equal(t, siteapi.NewNilString(fixtures.ContactTexterPhone), sms.Destination)
	assert.True(t, sms.Confirmation.Null)
	assert.Empty(t, sms.OptOuts)
}

func TestAnSMSOptOutIsRefusedForAContactWithoutAPhone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := optOutParams(fixtures.AcmeID, fixtures.ContactAliceID)
	form := optOutOf(siteapi.ChannelStateChannelSMS, sendingsource.Everything())
	before := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.AcmeID)).Order(ent.Asc(unsubscribe.FieldID)).IDsX(t.Context())

	err := john.SiteContactOptOutsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"channel"}, lo.Keys(refused.Fields))
	after := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.AcmeID)).Order(ent.Asc(unsubscribe.FieldID)).IDsX(t.Context())
	assert.Equal(t, before, after)
}

func TestSiteContactConsentsGetIsNotFoundForAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.TyrellMatrixConfirmedID)}

	_, err := john.SiteContactConsentsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteContactConsentsGetHasNoSMSWithoutAPhone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}

	consents, err := john.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	read := lo.Map(consents.Channels, func(c siteapi.ChannelConsent, _ int) siteapi.ChannelStateChannel { return c.Channel })
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, read)
}
