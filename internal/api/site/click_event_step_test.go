package site_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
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

// textLink is the token of the one tracked link of the fixture text with the id.
func textLink(t *testing.T, env *testhelper.TestEnv, messageID int64) string {
	t.Helper()
	link, err := env.Unscoped.TrackedLink.Query().Where(trackedlink.OutboundMessageID(messageID)).Only(t.Context())
	require.NoError(t, err)
	return link.Token
}

// textClick is the properties of the one message.clicked Event the Contact has of the text with the id, each as
// its JSON.
func textClick(t *testing.T, env *testhelper.TestEnv, contactID, messageID int64) map[string]string {
	t.Helper()
	recorded, err := env.Unscoped.Event.Query().Where(event.ContactID(contactID), event.Action(systemevent.MessageClicked)).All(t.Context())
	require.NoError(t, err)
	about := testhelper.ID(messageID)
	clicks := lo.FilterMap(recorded, func(e *ent.Event, _ int) (map[string]string, bool) {
		encoded, err := json.Marshal(e.Properties)
		require.NoError(t, err)
		var properties map[string]json.RawMessage
		err = json.Unmarshal(encoded, &properties)
		require.NoError(t, err)
		return lo.MapValues(properties, func(raw json.RawMessage, _ string) string { return string(raw) }), string(properties["outboundMessageId"]) == about
	})
	messages := lo.Map(clicks, func(c map[string]string, _ int) string { return c["outboundMessageId"] })
	require.Equal(t, []string{about}, messages, "the one click of the text")
	return clicks[0]
}

// The fixture text of the Cartwheel cart Automation nobody followed yet is Ada's.
func TestAClickOfAnAutomationTextNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	token := textLink(t, env, fixtures.OutboundMessageCartwheelAdaCartID)

	env.FollowShortLink(t, token)

	click := textClick(t, env, fixtures.ContactCartwheelAdaID, fixtures.OutboundMessageCartwheelAdaCartID)
	assert.Equal(t, testhelper.ID(fixtures.AutomationCartwheelCartID), click[systemevent.AutomationIDProperty])
	assert.Equal(t, `"sms"`, click["channel"])
	assert.Equal(t, "false", click["machine"])
	assert.Equal(t, "1", click[systemevent.AutomationVersionProperty], "the version by its number")
	assert.Equal(t, `"000f3304-a000-4000-8000-000000000001"`, click[systemevent.AutomationStepIDProperty], "the Step that texted Ada, the cart Automation's only one")
}

// Ada's text of the Pennant offer was not followed yet.
func TestAClickOfABroadcastTextNamesNoVersionOrStep(t *testing.T) {
	env := testhelper.Setup(t)
	token := textLink(t, env, fixtures.OutboundMessagePennantAdaOfferID)

	env.FollowShortLink(t, token)

	click := textClick(t, env, fixtures.ContactPennantAdaID, fixtures.OutboundMessagePennantAdaOfferID)
	assert.Equal(t, testhelper.ID(fixtures.BroadcastPennantOfferID), click[systemevent.BroadcastIDProperty])
	assert.NotContains(t, click, systemevent.AutomationVersionProperty)
	assert.NotContains(t, click, systemevent.AutomationStepIDProperty)
}

// beaCartClick is the click of Bea's text of the Cartwheel cart Automation, a fixture Event, as the Event list
// and the Contact's export both show it.
func beaCartClick(t *testing.T, properties []siteapi.JSONObject) {
	t.Helper()
	about := testhelper.ID(fixtures.OutboundMessageCartwheelBeaCartID)
	clicks := lo.Filter(properties, func(p siteapi.JSONObject, _ int) bool { return string(p["outboundMessageId"]) == about })
	messages := lo.Map(clicks, func(p siteapi.JSONObject, _ int) string { return string(p["outboundMessageId"]) })
	require.Equal(t, []string{about}, messages, "the one click of the text")
	channel := testhelper.JSONValue[string](t, clicks[0]["channel"])
	machine := testhelper.JSONValue[bool](t, clicks[0]["machine"])
	automationID := testhelper.JSONValue[int64](t, clicks[0][systemevent.AutomationIDProperty])
	version := testhelper.JSONValue[int64](t, clicks[0][systemevent.AutomationVersionProperty])
	step := testhelper.JSONValue[string](t, clicks[0][systemevent.AutomationStepIDProperty])
	assert.Equal(t, "sms", channel)
	assert.False(t, machine)
	assert.Equal(t, int64(fixtures.AutomationCartwheelCartID), automationID)
	assert.Equal(t, int64(1), version)
	assert.Equal(t, "000f3304-a000-4000-8000-000000000001", step)
}

func TestTheEventListShowsTheVersionAndStepOfATextClick(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteEventsListParams{
		WorkspaceID: eid(fixtures.CartwheelID), Action: siteapi.NewOptString(systemevent.MessageClicked), ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactCartwheelBeaID)),
	}

	page, err := cleo.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	properties := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.JSONObject { return e.Properties.Value })
	beaCartClick(t, properties)
}

// The Contact's export shows the Event as the list does.
func TestTheContactExportShowsTheVersionAndStepOfATextClick(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.CartwheelID), ContactID: eid(fixtures.ContactCartwheelBeaID)}

	export, err := cleo.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	document := readSiteExport(t, export)
	clicks := lo.Filter(document.Events, func(e siteapi.ContactExportEvent, _ int) bool { return e.Action == systemevent.MessageClicked })
	properties := lo.Map(clicks, func(e siteapi.ContactExportEvent, _ int) siteapi.JSONObject { return e.Properties.Value })
	beaCartClick(t, properties)
}
