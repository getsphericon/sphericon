package site_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A click Event names what sent the message it is about (ADR 0191): an Automation's text names the
// Automation, the version by its number (as the contract names a version) and the Step id that sent
// it, as the Event resource shows them; a Broadcast's text names the Broadcast and neither of the
// others.

// lacunaCartStep is the Step of the cart Automation's version that texts the cart
// (fixtures/automation_versions.yml, AutomationLacunaSmsCartVersion).
const lacunaCartStep = "7742a000-0000-4000-8000-000000000001"

// textClickOf is the one sms.clicked Event of the Lacuna Contact, as the Event list shows it.
func textClickOf(t *testing.T, env *testhelper.TestEnv, contactID int64) siteapi.JsonObject {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	page, err := lena.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), Action: siteapi.NewOptString(systemevent.SmsClicked),
		ContactId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](contactID)),
	})
	require.NoError(t, err)
	actions := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) string { return e.Action })
	require.Equal(t, []string{systemevent.SmsClicked}, actions, "the one click")
	require.False(t, page.Items[0].Properties.Null)
	return page.Items[0].Properties.Value
}

// quoted is a property's value as JSON text.
func quoted(s string) string { return `"` + s + `"` }

// exportedTextClickOf is the one sms.clicked Event of the Lacuna Contact, as the Contact's export
// shows it.
func exportedTextClickOf(t *testing.T, env *testhelper.TestEnv, contactID int64) siteapi.JsonObject {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	res, err := lena.SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), ID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](contactID)),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)
	clicks := lo.Filter(doc.Events, func(e siteapi.ContactExportEvent, _ int) bool { return e.Action == systemevent.SmsClicked })
	require.NotEmpty(t, clicks)
	require.Equal(t, clicks[:1], clicks, "the one click")
	require.False(t, clicks[0].Properties.Null)
	return clicks[0].Properties.Value
}

func TestAClickOfAnAutomationTextNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaBeaPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)

	listed := textClickOf(t, env, fixtures.ContactLacunaBeaID)
	exported := exportedTextClickOf(t, env, fixtures.ContactLacunaBeaID)

	assert.JSONEq(t, strconv.FormatInt(fixtures.AutomationLacunaSmsCartID, 10), string(listed[systemevent.AutomationIDProperty]))
	assert.JSONEq(t, `1`, string(listed[systemevent.AutomationVersionProperty]), "the version by its number")
	assert.JSONEq(t, quoted(lacunaCartStep), string(listed[systemevent.AutomationStepIDProperty]))
	assert.Equal(t, listed, exported, "the export shows the Event as the list does")
}

func TestAClickOfABroadcastTextNamesNoVersionOrStep(t *testing.T) {
	env := testhelper.Setup(t)
	sendLacunaOffer(t, env)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)

	click := textClickOf(t, env, fixtures.ContactLacunaBeaID)

	assert.JSONEq(t, strconv.FormatInt(fixtures.BroadcastLacunaSmsOfferID, 10), string(click[systemevent.BroadcastIDProperty]))
	assert.NotContains(t, lo.Keys(click), systemevent.AutomationVersionProperty)
	assert.NotContains(t, lo.Keys(click), systemevent.AutomationStepIDProperty)
}
