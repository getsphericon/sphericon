package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A Broadcast's From is on a verified Sending domain of the Workspace (ADR 0010).
func TestSiteBroadcastsCreateWithAFromOnAVerifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.FromEmail = siteapi.NewOptNilEmailAddress("news@" + fixtures.SendingDomainVerifiedDomain)

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "news@"+fixtures.SendingDomainVerifiedDomain, created.FromEmail)
}

// Any other domain is refused on the From, and the refusal names it.
func TestSiteBroadcastsCreateRefusesAFromOnNoVerifiedDomain(t *testing.T) {
	for name, domain := range map[string]string{
		"unverified":          fixtures.SendingDomainUnverifiedDomain,
		"another Workspace's": fixtures.SendingDomainGlobexDomain,
		"archived":            fixtures.SendingDomainArchivedDomain,
		"unknown":             "nowhere.example",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))
			form.FromEmail = siteapi.NewOptNilEmailAddress(siteapi.EmailAddress("news@" + domain))

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields["fromEmail"], domain)
		})
	}
}

// Nor can an update change the From to one, or to what is not one bare address.
func TestSiteBroadcastsUpdateRefusesAFromItCannotSendFrom(t *testing.T) {
	for name, from := range map[string]string{
		"unverified domain": "news@" + fixtures.SendingDomainUnverifiedDomain,
		"no bare address":   "a b@" + fixtures.SendingDomainVerifiedDomain,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			form.FromEmail = from

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), "fromEmail")
		})
	}
}

// The From written back unchanged is not checked again, so a draft whose domain lost its
// verification stays editable.
func TestSiteBroadcastsUpdateKeepsAFromWhoseDomainLostVerification(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftFromLostDomainID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.FromEmail = "hello@" + fixtures.SendingDomainLostDomain

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.FromEmail, updated.FromEmail)
	assert.Equal(t, form.Variants[0].Subject, updated.Variants[0].Subject)
}

// The editor sends the From as typed (ADR 0206): the server trims it, and a sender name of spaces
// only goes back to the Integration's default.
func TestSiteBroadcastsUpdateTrimsTheFrom(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.FromEmail = "  news@" + fixtures.SendingDomainVerifiedDomain + " "
	form.Variants[0].FromName = "   "

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "news@"+fixtures.SendingDomainVerifiedDomain, updated.FromEmail)
	assert.Empty(t, updated.Variants[0].FromName)
	variant := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)
	assert.Nil(t, variant.FromName, "the answer does not tell no name from an empty one")
}

// A Broadcast is not scheduled from a From on no verified Sending domain (ADR 0233): the refusal is on
// the From field and names the From it would send from, and the Broadcast stays a draft.
func TestSiteBroadcastsScheduleRefusesAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftFromLostDomainID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields["fromEmail"], "hello@lost.acme.com")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftFromLostDomainID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

// Send arms a Broadcast as Schedule does (ADR 0233), so it refuses the same From.
func TestSiteBroadcastsSendRefusesAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftFromLostDomainID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields["fromEmail"], "hello@lost.acme.com")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftFromLostDomainID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

// Send also refuses a Send route that cannot send, where the Broadcast was once held after the send,
// and an SMS text with nothing to send.
func TestSiteBroadcastsSendRefusesWhatCannotBeSent(t *testing.T) {
	for name, tc := range map[string]struct {
		id     int64
		status int
	}{
		"disabled Send route": {fixtures.BroadcastDraftOnDisabledSesID, http.StatusConflict},
		"blank SMS":           {fixtures.BroadcastSmsBlankDraftID, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}
			form := &siteapi.RevisionInput{Revision: 1}

			_, err := john.SiteBroadcastsSend(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), tc.id)
			assert.Equal(t, sendstate.Draft, stored.SendState)
		})
	}
}
