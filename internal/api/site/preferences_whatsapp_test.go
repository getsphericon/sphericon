package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// texterOnWhatsApp is the unsubscribe link of a WhatsApp message to ContactTexter's number.
func texterOnWhatsApp() linktarget.Unsubscribe {
	return linktarget.Unsubscribe{
		Channel: channels.WhatsApp, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactTexterPhone, WorkspaceID: fixtures.AcmeID,
	}
}

// The unsubscribe link of a WhatsApp message opens the Preference page for the number (ADR 0121).
func TestThePreferencePageOfAWhatsAppMessageIsOfItsNumber(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: env.UnsubscribeToken(t, texterOnWhatsApp())}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSitePreferenceChannel(siteapi.SitePreferenceChannelWhatsapp), page.Channel)
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: "10"}), page.Destination)
}

// There the person leaves the Sending source of the message.
func TestThePreferencePageTakesAWhatsAppOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: env.UnsubscribeToken(t, texterOnWhatsApp())}
	form := &siteapi.SitePreferenceOptOutInput{}

	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), form, params)

	require.NoError(t, err)
	optOut := env.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.Destination(fixtures.ContactTexterPhone)).
		OnlyX(t.Context())
	assert.Equal(t, sendingsource.KindBroadcasts, optOut.SendingSource)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "via": "link", "scope": "broadcasts",
	})
}
