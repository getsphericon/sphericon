package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The unsubscribe link of a WhatsApp message opens the Preference page for the number, where the
// person leaves one Sending source or everything (ADR 0121).
func TestThePreferencePageTakesAWhatsAppOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.WhatsApp, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactTexterPhone, WorkspaceID: fixtures.AcmeID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, link, "/e/u/")
	visitor := env.SiteAnonymous(t)

	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	after, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewOptSitePreferenceChannel(siteapi.SitePreferenceChannelWhatsapp), page.Channel)
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: "10"}), page.Destination)
	broadcasts := siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}
	assert.Contains(t, after.Sources, siteapi.SitePreferenceSource{Source: broadcasts, State: siteapi.SitePreferenceSourceStateOptedOut})
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "via": "link", "scope": "broadcasts",
	})
}
