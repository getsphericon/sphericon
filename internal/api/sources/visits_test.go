package sources_test

import (
	"maps"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// pageAt is a Segment page that the person who names (a userId or an anonymousId) saw at the time of
// the day intakeNow is on, reached from referrer.
func pageAt(t *testing.T, clock string, who map[string]any, url, referrer string) string {
	t.Helper()
	message := map[string]any{
		"type": "page", "messageId": "page-" + clock + "-" + url,
		"timestamp":  intakeNow.Format(time.DateOnly) + "T" + clock + ":00.000Z",
		"properties": map[string]any{"url": url, "referrer": referrer},
	}
	maps.Copy(message, who)
	return testhelper.Document(t, message)
}

var (
	anonymousPerson = map[string]any{"anonymousId": "visit-browser"}
	namedPerson     = map[string]any{"userId": "user-1"}
)

// deliverMessages delivers the messages to the Segment source as one batch, in order.
func deliverMessages(t *testing.T, env *testhelper.TestEnv, messages ...string) {
	t.Helper()
	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: batchOf(t, messages...)})
}

// visit is the hour and minute a visit started at, and the properties of its Event.
type visit struct {
	at         string
	properties map[string]any
}

// visits is each visit of the Workspace, in the order they happened.
func visits(t *testing.T, env *testhelper.TestEnv) []visit {
	t.Helper()
	rows, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().
		Where(event.Action(systemevent.VisitStarted)).Order(event.ByOccurredAt()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Event, _ int) visit {
		return visit{row.OccurredAt.UTC().Format("15:04"), row.Properties}
	})
}

func TestThePagesOfAnEventSourceGiveTheVisitsTheTrackerWould(t *testing.T) {
	const search = "https://search.example/"
	for name, who := range map[string]map[string]any{"an anonymous person": anonymousPerson, "a Contact": namedPerson} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverMessages(t, env,
				pageAt(t, "08:00", who, "https://shop.example/?utm_source=news&token=t0ken", "https://search.example/?q=ann%40example.com"),
				// A single-page app keeps the referrer it was entered from.
				pageAt(t, "08:05", who, "https://shop.example/pricing", search),
				pageAt(t, "08:30", who, "https://shop.example/cart", "https://shop.example/pricing"),
				pageAt(t, "08:45", who, "https://shop.example/pay", ""),
				pageAt(t, "09:15", who, "https://shop.example/idle", "https://shop.example/pay"),
				pageAt(t, "09:20", who, "https://shop.example/entered", "https://blog.example/post"),
				pageAt(t, "09:25", who, "https://shop.example/campaign?utm_source=social", ""),
			)

			got := visits(t, env)
			assert.Equal(t, []visit{
				{"08:00", map[string]any{"referrer": "https://search.example/", "url": "https://shop.example/", "utm_source": "news"}},
				{"09:15", map[string]any{"referrer": "https://shop.example/pay", "url": "https://shop.example/idle"}},
				{"09:20", map[string]any{"referrer": "https://blog.example/post", "url": "https://shop.example/entered"}},
				{"09:25", map[string]any{"url": "https://shop.example/campaign", "utm_source": "social"}},
			}, got)
		})
	}
}

func TestAPageSentAgainStartsNoSecondVisit(t *testing.T) {
	env := setup(t)
	page := pageAt(t, "08:00", anonymousPerson, "https://shop.example/", "")

	deliverMessages(t, env, page, page)

	got := visits(t, env)
	assert.Equal(t, []visit{{"08:00", map[string]any{"url": "https://shop.example/"}}}, got)
}

func TestAnOlderPageThatArrivesLateIsOfTheVisitAroundIt(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt(t, "08:10", anonymousPerson, "https://shop.example/second", "https://shop.example/"),
		pageAt(t, "08:00", anonymousPerson, "https://shop.example/", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []visit{{"08:10", map[string]any{"referrer": "https://shop.example/", "url": "https://shop.example/second"}}}, got)
}

func TestOnlyWhatABrowserDidKeepsAVisitOfAContactOn(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt(t, "08:00", namedPerson, "https://shop.example/", ""),
		// The customer's server names the Contact too, and says nothing of a browser.
		`{"type":"track","event":"Invoice Paid","messageId":"invoice-1","userId":"user-1","timestamp":"2026-12-11T08:50:00.000Z","properties":{}}`,
		pageAt(t, "09:00", namedPerson, "https://shop.example/", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []visit{{"08:00", map[string]any{"url": "https://shop.example/"}}, {"09:00", map[string]any{"url": "https://shop.example/"}}}, got)
}

func TestAnEventOfAVisitorKeepsItsVisitOn(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt(t, "08:00", anonymousPerson, "https://shop.example/", ""),
		`{"type":"track","event":"Video Played","messageId":"video-1","anonymousId":"visit-browser","timestamp":"2026-12-11T08:20:00.000Z","properties":{}}`,
		pageAt(t, "08:45", anonymousPerson, "https://shop.example/pricing", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []visit{{"08:00", map[string]any{"url": "https://shop.example/"}}}, got)
}

func TestAnEventAfterAPauseBringsNoVisitBack(t *testing.T) {
	env := setup(t)
	const search = "https://search.example/"

	deliverMessages(t, env,
		pageAt(t, "08:00", anonymousPerson, "https://shop.example/", search),
		`{"type":"track","event":"Video Played","messageId":"video-1","anonymousId":"visit-browser","timestamp":"2026-12-11T09:00:00.000Z","properties":{}}`,
		pageAt(t, "09:05", anonymousPerson, "https://shop.example/", search),
	)

	got := visits(t, env)
	assert.Equal(t, []visit{
		{"08:00", map[string]any{"referrer": "https://search.example/", "url": "https://shop.example/"}},
		{"09:05", map[string]any{"referrer": "https://search.example/", "url": "https://shop.example/"}},
	}, got)
}

func TestALatePageAfterAPauseIsOfTheVisitThatFollows(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt(t, "08:00", anonymousPerson, "https://shop.example/", ""),
		pageAt(t, "08:50", anonymousPerson, "https://shop.example/second", "https://shop.example/first"),
		pageAt(t, "08:45", anonymousPerson, "https://shop.example/first", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []visit{
		{"08:00", map[string]any{"url": "https://shop.example/"}},
		{"08:50", map[string]any{"referrer": "https://shop.example/first", "url": "https://shop.example/second"}},
	}, got)
}

func TestAPageWithoutAWebAddressAndAScreenStartNoVisit(t *testing.T) {
	env := setup(t)

	page := pageAt(t, "08:01", anonymousPerson, "https://shop.example/", "")
	screen := testhelper.EditJSON(t, page, func(message map[string]any) { message["type"] = "screen" })

	deliverMessages(t, env,
		pageAt(t, "08:00", anonymousPerson, "/pricing", ""),
		screen,
	)

	got := visits(t, env)
	assert.Empty(t, got)
}

// A source sends its history again after an outage: it is recorded, and nothing reacts to it.
func TestAVisitReadFromHistoryIsHistory(t *testing.T) {
	env := setup(t)
	old := intakeNow.AddDate(0, 0, -10).Format(time.RFC3339)

	deliverMessages(t, env, testhelper.Document(t, map[string]any{
		"type": "page", "messageId": "old-page", "anonymousId": "visit-browser", "timestamp": old,
		"properties": map[string]any{"url": "https://shop.example/"},
	}))

	got := visits(t, env)
	assert.Equal(t, []visit{{"12:00", map[string]any{"url": "https://shop.example/"}}}, got)
	told := testhelper.Queued[*contactevents.VisitStarted](t, env, systemevent.VisitStarted)
	assert.Empty(t, told, "no webhook, Rule or Automation is told")
}
