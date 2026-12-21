package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: Liam has a chat of his own; Emma has none of her own but her phone (a Visitor of
// hers) does, and a Binding of a Visitor reaches its Contact.
// A Contact's card lists its own chats, never one of its Visitor's (ADR 0171): Emma's only chat is
// her phone Visitor's.
func TestContactBindingsAreItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	list := func(contactID int64) []siteapi.SiteBindingResource {
		bound, err := owner.SiteTelegramListBindings(t.Context(), siteapi.SiteTelegramListBindingsParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](contactID),
		})
		require.NoError(t, err)
		return bound
	}

	liams := list(fixtures.ContactLiamID)
	emmas := list(101)
	noones := list(fixtures.ContactBobID)

	liamBindingIDs := lo.Map(liams, func(b siteapi.SiteBindingResource, _ int) siteapi.EntityID { return b.ID })
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.BindingLiamID)}, liamBindingIDs)
	assert.Equal(t, "acme_fixture_bot", liams[0].BotUsername.Or(""))
	assert.Equal(t, "Acme bot", liams[0].IntegrationName)
	assert.Empty(t, emmas)
	assert.Empty(t, noones)
}

func TestTheSiteIssuesAStartLinkForAContact(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	id := bot.Integration.ID

	link, err := owner.SiteTelegramCreateStartLink(t.Context(),
		&siteapi.IssueTelegramStartLinkInput{IntegrationID: siteapi.NewOptNilEntityID(id)},
		siteapi.SiteTelegramCreateStartLinkParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactBobID)})

	require.NoError(t, err)
	assert.Contains(t, link.URL, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
}
