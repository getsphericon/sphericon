package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func smsParams(contactID int64) siteapi.SiteContactConsentsGetParams {
	return siteapi.SiteContactConsentsGetParams{WorkspaceId: fixtures.AcmeID, ContactId: siteapi.EntityId(contactID)}
}

// A member records, in the app, the consent a Contact's phone gave elsewhere and then an opt-out
// that reached them off-channel; the Contact card reads each (ADR 0066, 0077).
func TestAMemberRecordsSMSConsentAndAnOptOutForAContactsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	before := siteChannelOf(t, member, smsParams(fixtures.ContactTexterID), siteapi.ChannelStateChannelSMS)
	confirmed, err := member.SiteSmsConsentsConfirm(ctx, &siteapi.ConsentEvidence{
		Wording: "Text me about orders and offers", Source: "phone call", Brand: "Acme",
	}, siteapi.SiteSmsConsentsConfirmParams{WorkspaceId: fixtures.AcmeID, ContactId: siteapi.EntityId(fixtures.ContactTexterID)})
	require.NoError(t, err)
	eligible, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.SMS, Destination: fixtures.ContactTexterPhone, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	stopped, err := member.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelSMS, sendingsource.Everything()), optOutParams(fixtures.AcmeID, fixtures.ContactTexterID))
	require.NoError(t, err)
	read := siteChannelOf(t, member, smsParams(fixtures.ContactTexterID), siteapi.ChannelStateChannelSMS)
	answered, ok := lo.Find(stopped.Channels, func(c siteapi.ChannelConsent) bool { return c.Channel == siteapi.ChannelStateChannelSMS })
	require.True(t, ok, "the answer is the consent after the opt-out")

	assert.Equal(t, siteapi.NewNilString(fixtures.ContactTexterPhone), before.Destination)
	assert.True(t, before.Confirmation.Null, "no consent yet")
	assert.Empty(t, before.OptOuts, "no opt-out yet")

	after := confirmed
	assert.Equal(t, siteapi.ConfirmationProvenanceImported, after.Confirmation.Value.Provenance)
	assert.Equal(t, "phone call", after.Confirmation.Value.Source.Value)
	assert.True(t, eligible.Eligible)
	env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "source": "phone call",
	})
	marketingConfirmed := env.QueuedMatching(t, systemevent.MarketingConfirmed, nil)
	assert.Empty(t, marketingConfirmed, "marketing.confirmed is email's")

	assert.Equal(t, read, answered)
	assert.True(t, read.Confirmation.Null, "the opt-out drops the stale consent")
	vias := lo.Map(read.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via })
	assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaManual)}, vias, "the page reads the opt-out")
	assert.Equal(t, siteapi.ChannelStateOptedOut, read.State)
}

func TestSMSConsentIsRefusedForAContactWithoutAPhoneAndNotFoundInAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, noPhone := owner.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelSMS, sendingsource.Everything()), optOutParams(fixtures.AcmeID, fixtures.ContactAliceID))
	_, foreign := owner.SiteContactConsentsGet(ctx, smsParams(fixtures.TyrellMatrixConfirmedID))
	none, err := owner.SiteContactConsentsGet(ctx, smsParams(fixtures.ContactAliceID))
	require.NoError(t, err)

	testhelper.SiteRefusal(t, noPhone, http.StatusUnprocessableEntity)
	testhelper.SiteRefusal(t, foreign, http.StatusNotFound)
	channelsRead := lo.Map(none.Channels, func(c siteapi.ChannelConsent, _ int) siteapi.ChannelStateChannel { return c.Channel })
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, channelsRead, "no phone, so no SMS")
}
