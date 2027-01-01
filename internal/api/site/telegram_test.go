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

// Fixtures: Liam has a chat of his own with Acme's bot.
func TestContactBindingsListItsChats(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramListBindingsParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	bindings, err := john.SiteTelegramListBindings(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(bindings, func(b siteapi.SiteBindingResource, _ int) siteapi.EntityID { return b.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.BindingLiamID)}, ids)
	assert.Equal(t, "acme_fixture_bot", bindings[0].BotUsername.Value)
	assert.Equal(t, "Acme bot", bindings[0].IntegrationName)
}

// A Contact's card lists its own chats, never one of its Visitor's (ADR 0171): Emma's only chat is
// her phone Visitor's, though a Binding of a Visitor reaches its Contact. Bob has none at all.
func TestContactBindingsAreItsOwn(t *testing.T) {
	for name, contactID := range map[string]int64{"a chat of its Visitor": fixtures.ContactEmmaID, "no chat": fixtures.ContactBobID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTelegramListBindingsParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(contactID)}

			bindings, err := john.SiteTelegramListBindings(t.Context(), params)

			require.NoError(t, err)
			assert.Empty(t, bindings)
		})
	}
}

func TestTheSiteIssuesAStartLinkForAContact(t *testing.T) {
	env := testhelper.Setup(t)
	env.Telegram.AddBotToken(testhelper.AcmeTelegramBotID, testhelper.AcmeTelegramUsername, testhelper.AcmeTelegramToken)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramCreateStartLinkParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.IssueTelegramStartLinkInput{IntegrationID: siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeTelegramID))}

	link, err := john.SiteTelegramCreateStartLink(t.Context(), form, params)

	require.NoError(t, err)
	assert.Contains(t, link.URL, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
}
