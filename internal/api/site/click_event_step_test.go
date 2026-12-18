package site_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackedlink"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A click Event names what sent the message it is about (ADR 0191): an Automation's text names the
// Automation, the version by its number (as the contract names a version) and the Step id that sent
// it, as the Event resource shows them; a Broadcast's text names the Broadcast and neither of the
// others.

// followTextOf follows the one tracked link of the fixture text with the id, as its reader did, so the
// click is recorded now.
func followTextOf(t *testing.T, env *testhelper.TestEnv, messageID int64) {
	t.Helper()
	link := env.Unscoped.TrackedLink.Query().Where(trackedlink.OutboundMessageID(messageID)).OnlyX(t.Context())
	env.FollowShortLink(t, link.Token)
}

// textClickOf is the one message.clicked Event of the Contact in the Workspace, as its Owner's Event list
// shows it.
func textClickOf(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID, contactID, messageID int64) siteapi.JsonObject {
	t.Helper()
	lena := env.SiteActor(t, owner)
	page, err := lena.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), Action: siteapi.NewOptString(systemevent.MessageClicked),
		ContactId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](contactID)),
	})
	require.NoError(t, err)
	clicks := lo.FilterMap(page.Items, func(e siteapi.SiteEventResource, _ int) (siteapi.JsonObject, bool) {
		return e.Properties.Value, !e.Properties.Null && isClickOfText(e.Properties.Value, messageID)
	})
	require.NotEmpty(t, clicks)
	require.Equal(t, clicks[:1], clicks, "the one click of the text")
	return clicks[0]
}

// isClickOfText is whether the properties of a click Event name the text with the id.
func isClickOfText(properties siteapi.JsonObject, messageID int64) bool {
	return string(properties["outboundMessageId"]) == strconv.FormatInt(messageID, 10)
}

// The fixture texts nobody followed yet (fixtures/outbound_messages.yml): Ada's text of the Cartwheel
// cart Automation and of the Pennant offer.
const (
	cartwheelAdaCartText = fixtures.OutboundMessageCartwheelAdaCartID
	pennantAdaOfferText  = fixtures.OutboundMessagePennantAdaOfferID
)

// quoted is a property's value as JSON text.
func quoted(s string) string { return `"` + s + `"` }

// exportedTextClickOf is the one message.clicked Event of the Contact in the Workspace, as the Contact's
// export shows it.
func exportedTextClickOf(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID, contactID, messageID int64) siteapi.JsonObject {
	t.Helper()
	lena := env.SiteActor(t, owner)
	// test writes: the Contact export is the operation under test: the caller asserts the version and step a text click names
	res, err := lena.SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), ID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](contactID)),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)
	clicks := lo.Filter(doc.Events, func(e siteapi.ContactExportEvent, _ int) bool { return e.Action == systemevent.MessageClicked })
	clicks = lo.Filter(clicks, func(e siteapi.ContactExportEvent, _ int) bool {
		return !e.Properties.Null && isClickOfText(e.Properties.Value, messageID)
	})
	require.NotEmpty(t, clicks)
	require.Equal(t, clicks[:1], clicks, "the one click of the text")
	return clicks[0].Properties.Value
}

func TestAClickOfAnAutomationTextNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	// Ada's cart text of the Cartwheel cart Automation was not followed yet: she follows it now.
	followTextOf(t, env, cartwheelAdaCartText)

	listed := textClickOf(t, env, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID, fixtures.ContactCartwheelAdaID, cartwheelAdaCartText)
	exported := exportedTextClickOf(t, env, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID, fixtures.ContactCartwheelAdaID, cartwheelAdaCartText)

	assert.JSONEq(t, strconv.FormatInt(fixtures.AutomationCartwheelCartID, 10), string(listed[systemevent.AutomationIDProperty]))
	assert.JSONEq(t, `"sms"`, string(listed["channel"]))
	assert.JSONEq(t, `false`, string(listed["machine"]))
	assert.JSONEq(t, `1`, string(listed[systemevent.AutomationVersionProperty]), "the version by its number")
	step := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationCartwheelCartID).Steps[0].ID
	assert.JSONEq(t, quoted(step.String()), string(listed[systemevent.AutomationStepIDProperty]), "the Step that texted Ada, the cart Automation's only one")
	assert.Equal(t, listed, exported, "the export shows the Event as the list does")
}

func TestAClickOfABroadcastTextNamesNoVersionOrStep(t *testing.T) {
	env := testhelper.Setup(t)
	// Ada's text of the Pennant offer was not followed yet: she follows it now.
	followTextOf(t, env, pennantAdaOfferText)

	click := textClickOf(t, env, fixtures.PennantOwnerPiaEmail, fixtures.PennantID, fixtures.ContactPennantAdaID, pennantAdaOfferText)

	assert.JSONEq(t, strconv.FormatInt(fixtures.BroadcastPennantOfferID, 10), string(click[systemevent.BroadcastIDProperty]))
	assert.NotContains(t, lo.Keys(click), systemevent.AutomationVersionProperty)
	assert.NotContains(t, lo.Keys(click), systemevent.AutomationStepIDProperty)
}
