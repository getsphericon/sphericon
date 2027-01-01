package site_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func viewName(action string) string { return strings.ReplaceAll(action, ".", "_") }

// sample is a property of the type, as an Event stores it and as a view's column reads it.
func sample(t *testing.T, property systemevent.PropertyType) (stored, read any) {
	t.Helper()
	switch property {
	case systemevent.PropertyInteger:
		return 7, int64(7)
	case systemevent.PropertyNumber:
		return 7.5, 7.5
	case systemevent.PropertyBoolean:
		return true, true
	case systemevent.PropertyObjects:
		return []any{map[string]any{"kind": "topic"}}, []json.RawMessage{json.RawMessage(`{"kind":"topic"}`)}
	case systemevent.PropertyText:
		return "said", "said"
	}
	require.Failf(t, "no sample", "of %q", property)
	return nil, nil
}

// rowsByID are the rows of a table or a view of the customer's database.
func (d *feedDriver) rowsByID(name string) map[int64]map[string]any {
	return lo.KeyBy(d.database().Rows(name), func(row map[string]any) int64 {
		id, _ := row["id"].(int64)
		return id
	})
}

// recordEveryAction stores an Event of each System event with every property the contract declares for it, and
// answers what the view of its action shows of it: the Event's id and a column for each property. The typed
// columns, which these Events name nothing in, are left out, and so are the mark of a captured message, whose Events
// no feed has, and that of a machine in a view of opens or clicks.
func (d *feedDriver) recordEveryAction() map[string]map[string]any {
	d.t.Helper()
	want := map[string]map[string]any{}
	for _, action := range systemevent.Actions {
		properties, columns := map[string]any{}, map[string]any{}
		for _, property := range systemevent.PropertiesOf(action) {
			stored, read := sample(d.t, property.Type)
			properties[property.Key] = stored
			if !property.ContactAddress {
				columns[lo.SnakeCase(property.Key)] = read
			}
		}
		columns = lo.OmitByKeys(columns, []string{"broadcast_id", "automation_id", "channel", events.CapturedProperty})
		if events.IsEngagement(action) {
			delete(columns, events.MachineProperty)
		}
		columns["id"] = d.record(func(create *ent.EventScopedCreate) { create.SetAction(action).SetProperties(properties) }).ID
		want[action] = columns
	}
	return want
}

// shown is what the views hold of the Events recorded, in the columns wanted of each.
func (d *feedDriver) shown(want map[string]map[string]any) map[string]map[string]any {
	return lo.MapValues(want, func(columns map[string]any, action string) map[string]any {
		id, _ := columns["id"].(int64)
		return lo.PickByKeys(d.rowsByID(viewName(action))[id], lo.Keys(columns))
	})
}

// The actions and their properties are those the contract declares, read from what is generated of it.
func TestSiteWarehouseFeedHasAViewForEverySystemEvent(t *testing.T) {
	d := newFeedDriver(t)
	want := d.recordEveryAction()
	d.settle()

	d.started()

	assert.Equal(t, want, d.shown(want))
	require.Contains(t, want[systemevent.MessageClicked], "sending_domain")
	for _, action := range systemevent.Actions {
		assert.NotContains(t, d.rowsByID(viewName(action))[want[action]["id"].(int64)], events.CapturedProperty, action)
	}
}

func TestSiteWarehouseFeedSendsNoAddressOrPhoneOfASystemEvent(t *testing.T) {
	const email, telegramUser, oldPhone, newPhone = "moved.from@example.com", "7000123456", "+15550123", "+15550124"
	d := newFeedDriver(t)
	recorded := func(action string, properties map[string]any) int64 {
		return d.record(func(create *ent.EventScopedCreate) { create.SetAction(action).SetProperties(properties) }).ID
	}
	sent := recorded(systemevent.MessageSent, map[string]any{"destination": email, "surface": "said"})
	recorded(systemevent.MessageClicked, map[string]any{"destination": email})
	recorded(systemevent.TelegramUnsubscribed, map[string]any{"destination": telegramUser})
	recorded(systemevent.WhatsappNumberChanged, map[string]any{"oldPhone": oldPhone, "newPhone": newPhone})
	bounced := recorded(systemevent.EmailBounced, map[string]any{
		"bounceKind": "hard", "statusCode": "5.1.1", "reason": "550 5.1.1 <" + email + ">: user unknown",
	})
	recorded(systemevent.EmailDelayed, map[string]any{"reason": "451 4.7.1 " + email + " is greylisted"})
	recorded(systemevent.EmailDropped, map[string]any{"reason": "on the suppression list: " + email})
	refused := recorded(systemevent.MessageUndelivered, map[string]any{"reason": "dead_number", "errorCode": "30005"})
	own := recorded("account.invited", map[string]any{"email": "invited@example.com"})
	d.settle()

	d.started()

	tables := append([]string{"events"}, lo.Map(systemevent.Actions, func(action string, _ int) string { return viewName(action) })...)
	held, err := json.Marshal(lo.Map(tables, func(name string, _ int) []map[string]any { return d.database().Rows(name) }))
	require.NoError(t, err)
	for _, address := range []string{email, telegramUser, oldPhone, newPhone} {
		assert.NotContains(t, string(held), address)
	}
	rows := d.rowsByID("events")
	kept, _ := rows[sent]["properties"].(json.RawMessage)
	assert.JSONEq(t, `{"surface":"said"}`, string(kept))
	diagnosed, _ := rows[bounced]["properties"].(json.RawMessage)
	assert.JSONEq(t, `{"bounceKind":"hard","statusCode":"5.1.1"}`, string(diagnosed))
	coded, _ := rows[refused]["properties"].(json.RawMessage)
	assert.JSONEq(t, `{"reason":"dead_number","errorCode":"30005"}`, string(coded), "a code of ours quotes nobody")
	custom, _ := rows[own]["properties"].(json.RawMessage)
	assert.JSONEq(t, `{"email":"invited@example.com"}`, string(custom), "a customer's own event goes whole")
}

// Every run names the views again, so a property an event gains reaches a view of a table made before.
func TestSiteWarehouseFeedDescribesItsViewsInEveryRun(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	name := viewName(systemevent.MessageClicked)
	before := d.database().Rows(name)
	require.NotEmpty(t, before)
	d.database().Drop(name)

	d.nextLoad()

	assert.Equal(t, before, d.database().Rows(name))
}

func TestSiteWarehouseFeedViewCountsTheClicksTheReportCounts(t *testing.T) {
	const (
		person  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
		scanner = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	)
	d := newFeedDriver(t)
	click := func(messageID int64, userAgent string) {
		link, err := d.env.Tracker.ClickURL(d.env.Tracked(t, messageID), "https://initech.test/offer")
		require.NoError(t, err)
		hit := engagement.Hit{UserAgent: userAgent, Address: "192.0.2.10", MayRecord: func() bool { return true }}
		_, err = testhelper.Module[*engagement.Recorder](d.env).Click(t.Context(), link[len(d.env.Tracker.Origin()+paths.LinkClick):], hit)
		require.NoError(t, err)
	}
	click(fixtures.OutboundMessageErasableBroadcastID, person)
	click(fixtures.OutboundMessageBystanderID, scanner)
	// The report reads the stamps the clicks' jobs write.
	d.env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	d.settle()

	d.started()

	names := lo.SliceToMap(d.database().Rows("broadcasts"), func(row map[string]any) (any, any) { return row["id"], row["name"] })
	clickers := lo.Uniq(lo.FilterMap(d.database().Rows(viewName(systemevent.MessageClicked)), func(row map[string]any, _ int) (any, bool) {
		return row["contact_id"], names[row["broadcast_id"]] == fixtures.BroadcastInitechName
	}))
	assert.Equal(t, []any{int64(fixtures.ContactErasableID)}, clickers)
	report, err := d.owner.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: d.initech, BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastInitechID),
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1, report.Stats.ClickedCount, "the one person the view holds")
	machines := lo.FilterMap(d.database().Rows("events"), func(row map[string]any, _ int) (any, bool) {
		return row["contact_id"], row["action"] == systemevent.MessageClicked && row["machine"] == true
	})
	assert.Equal(t, []any{int64(fixtures.ContactBystanderID)}, machines, "the table keeps what the view leaves out")
}

// named are the names a table of names holds, by id.
func (d *feedDriver) named(table string) map[int64]string {
	return lo.SliceToMap(d.database().Rows(table), func(row map[string]any) (int64, string) {
		id, _ := row["id"].(int64)
		name, _ := row["name"].(string)
		return id, name
	})
}

func TestSiteWarehouseFeedSendsTheNamesWholeInEveryRun(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	broadcasts, err := d.scope().Broadcast().QueryWithArchived().All(t.Context())
	require.NoError(t, err)
	automations, err := d.scope().Automation().QueryWithArchived().All(t.Context())
	require.NoError(t, err)
	wantBroadcasts := lo.SliceToMap(broadcasts, func(b *ent.Broadcast) (int64, string) { return b.ID, b.Name })
	wantAutomations := lo.SliceToMap(automations, func(a *ent.Automation) (int64, string) { return a.ID, a.Name })
	require.Equal(t, wantBroadcasts, d.named("broadcasts"))
	require.Equal(t, wantAutomations, d.named("automations"))

	require.Contains(t, wantAutomations, int64(fixtures.AutomationInitechArchivedID), "an archived one keeps its row")
	broadcast, automation := int64(fixtures.BroadcastInitechID), int64(fixtures.AutomationInitechID)
	// test writes: a rename and an archive while the feed runs are the subject
	require.NoError(t, d.scope().Broadcast().UpdateOneID(broadcast).SetName("Renamed newsletter").Exec(t.Context()))
	// test writes: the same of an Automation
	require.NoError(t, d.scope().Automation().UpdateOneID(automation).SetName("Renamed automation").Exec(t.Context()))
	require.NoError(t, d.scope().Broadcast().Archive(t.Context(), broadcast, time.Now()))
	require.NoError(t, d.scope().Automation().Archive(t.Context(), automation, time.Now()))
	d.nextLoad()

	wantBroadcasts[broadcast], wantAutomations[automation] = "Renamed newsletter", "Renamed automation"
	assert.Equal(t, wantBroadcasts, d.named("broadcasts"))
	assert.Equal(t, wantAutomations, d.named("automations"))
}
