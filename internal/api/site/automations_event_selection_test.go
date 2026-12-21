package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSiteAutomationRefusesErasureAsTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	editor := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: creating an Automation must refuse a history-only System event.
	_, err := editor.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "On Erasure", Trigger: forgedCustomerTrigger(systemevent.ContactErased),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: acme()})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteAutomationPublishFreezesConfirmationChannel(t *testing.T) {
	env := testhelper.Setup(t)
	editor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// test writes: create the Trigger with the implicit all-Channels choice before Publish.
	created, err := editor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "When email consent is confirmed", Trigger: testhelper.SiteTrigger(systemevent.EmailConfirmed),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	draft := created.Draft.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection
	assert.Nil(t, draft.Channels)

	// test writes: Publish freezes the actual selected Channel on the armed version.
	live, err := editor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: acme(), AutomationID: created.ID})
	require.NoError(t, err)
	armed := live.Live.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, armed.Channels)
}

// forgedCustomerTrigger constructs the open arm even for a name reserved by the system.
func forgedCustomerTrigger(action string) siteapi.AutomationTriggerInput {
	trigger := testhelper.SiteTrigger("unused")
	trigger.OneOf.EventTriggerInput.Selection.OneOf.CustomerEventSelectionInput.Action = action
	return trigger
}
