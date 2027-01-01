package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Trigger on a System event with no Channel chosen stands for every Channel the Event has.
func TestSiteAutomationsCreateKeepsATriggerOfNoChosenChannel(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Trigger = testhelper.SiteTrigger(systemevent.EmailConfirmed)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	selection := created.Draft.Value.Trigger.OneOf.EventTrigger.Selection.OneOf
	require.True(t, selection.IsAutomationStartSystemSelection())
	assert.Equal(t, systemevent.EmailConfirmed, string(selection.AutomationStartSystemSelection.Action))
	assert.Empty(t, selection.AutomationStartSystemSelection.Channels)
}

// Publish freezes the Channels the choice stands for on the live version.
func TestSiteAutomationsPublishFreezesTheChannelsOfTheTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryOnConfirmedID)}
	form := &siteapi.RevisionInput{Revision: 1}

	published, err := dora.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	armed := published.Live.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, armed.Channels)
}
