package sources_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// pageAt is a Segment page that the person who names (a userId or an anonymousId) saw at the time of
// the day intakeNow is on, reached from referrer.
func pageAt(clock, who, url, referrer string) string {
	at := intakeNow.Format(time.DateOnly) + "T" + clock + ":00.000Z"
	return fmt.Sprintf(`{"type":"page","messageId":"page-%s-%s",%s,"timestamp":%q,"properties":{"url":%q,"referrer":%q}}`, clock, url, who, at, url, referrer)
}

const (
	anonymousPerson = `"anonymousId":"visit-browser"`
	namedPerson     = `"userId":"user-1"`
)

// deliverMessages delivers each message to the Segment source, in order.
func deliverMessages(t *testing.T, env *testhelper.TestEnv, messages ...string) {
	t.Helper()
	for _, message := range messages {
		deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: message})
	}
}

// visits is "<time> <properties>" of each visit of the Workspace, in the order they happened.
func visits(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.StarkID).Event().Query().
		Where(event.Action(systemevent.VisitStarted)).Order(event.ByOccurredAt()).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, row := range rows {
		properties, err := json.Marshal(row.Properties)
		require.NoError(t, err)
		out[i] = row.OccurredAt.UTC().Format("15:04") + " " + string(properties)
	}
	return out
}

func TestThePagesOfAnEventSourceGiveTheVisitsTheTrackerWould(t *testing.T) {
	const search = "https://search.example/"
	for name, who := range map[string]string{"an anonymous person": anonymousPerson, "a Contact": namedPerson} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverMessages(t, env,
				pageAt("08:00", who, "https://shop.example/?utm_source=news&token=t0ken", search+"?q=ann%40example.com"),
				// A single-page app keeps the referrer it was entered from.
				pageAt("08:05", who, "https://shop.example/pricing", search),
				pageAt("08:30", who, "https://shop.example/cart", "https://shop.example/pricing"),
				pageAt("08:45", who, "https://shop.example/pay", ""),
				pageAt("09:15", who, "https://shop.example/idle", "https://shop.example/pay"),
				pageAt("09:20", who, "https://shop.example/entered", "https://blog.example/post"),
				pageAt("09:25", who, "https://shop.example/campaign?utm_source=social", ""),
			)

			got := visits(t, env)
			assert.Equal(t, []string{
				`08:00 {"referrer":"https://search.example/","url":"https://shop.example/","utm_source":"news"}`,
				`09:15 {"referrer":"https://shop.example/pay","url":"https://shop.example/idle"}`,
				`09:20 {"referrer":"https://blog.example/post","url":"https://shop.example/entered"}`,
				`09:25 {"url":"https://shop.example/campaign","utm_source":"social"}`,
			}, got)
		})
	}
}

func TestAPageSentAgainStartsNoSecondVisit(t *testing.T) {
	env := setup(t)
	page := pageAt("08:00", anonymousPerson, "https://shop.example/", "")

	deliverMessages(t, env, page, page)

	got := visits(t, env)
	assert.Equal(t, []string{`08:00 {"url":"https://shop.example/"}`}, got)
}

func TestAnOlderPageThatArrivesLateIsOfTheVisitAroundIt(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt("08:10", anonymousPerson, "https://shop.example/second", "https://shop.example/"),
		pageAt("08:00", anonymousPerson, "https://shop.example/", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []string{`08:10 {"referrer":"https://shop.example/","url":"https://shop.example/second"}`}, got)
}

func TestOnlyWhatABrowserDidKeepsAVisitOfAContactOn(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt("08:00", namedPerson, "https://shop.example/", ""),
		// The customer's server names the Contact too, and says nothing of a browser.
		`{"type":"track","event":"Invoice Paid","messageId":"invoice-1","userId":"user-1","timestamp":"2026-12-11T08:50:00.000Z","properties":{}}`,
		pageAt("09:00", namedPerson, "https://shop.example/", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []string{`08:00 {"url":"https://shop.example/"}`, `09:00 {"url":"https://shop.example/"}`}, got)
}

func TestAnEventOfAVisitorKeepsItsVisitOn(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt("08:00", anonymousPerson, "https://shop.example/", ""),
		`{"type":"track","event":"Video Played","messageId":"video-1","anonymousId":"visit-browser","timestamp":"2026-12-11T08:20:00.000Z","properties":{}}`,
		pageAt("08:45", anonymousPerson, "https://shop.example/pricing", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []string{`08:00 {"url":"https://shop.example/"}`}, got)
}

func TestAnEventAfterAPauseBringsNoVisitBack(t *testing.T) {
	env := setup(t)
	const search = "https://search.example/"

	deliverMessages(t, env,
		pageAt("08:00", anonymousPerson, "https://shop.example/", search),
		`{"type":"track","event":"Video Played","messageId":"video-1","anonymousId":"visit-browser","timestamp":"2026-12-11T09:00:00.000Z","properties":{}}`,
		pageAt("09:05", anonymousPerson, "https://shop.example/", search),
	)

	got := visits(t, env)
	assert.Equal(t, []string{
		`08:00 {"referrer":"https://search.example/","url":"https://shop.example/"}`,
		`09:05 {"referrer":"https://search.example/","url":"https://shop.example/"}`,
	}, got)
}

func TestALatePageAfterAPauseIsOfTheVisitThatFollows(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt("08:00", anonymousPerson, "https://shop.example/", ""),
		pageAt("08:50", anonymousPerson, "https://shop.example/second", "https://shop.example/first"),
		pageAt("08:45", anonymousPerson, "https://shop.example/first", ""),
	)

	got := visits(t, env)
	assert.Equal(t, []string{
		`08:00 {"url":"https://shop.example/"}`,
		`08:50 {"referrer":"https://shop.example/first","url":"https://shop.example/second"}`,
	}, got)
}

func TestAPageWithoutAWebAddressAndAScreenStartNoVisit(t *testing.T) {
	env := setup(t)

	deliverMessages(t, env,
		pageAt("08:00", anonymousPerson, "/pricing", ""),
		strings.Replace(pageAt("08:01", anonymousPerson, "https://shop.example/", ""), `"page"`, `"screen"`, 1),
	)

	got := visits(t, env)
	assert.Empty(t, got)
}

// A source sends its history again after an outage: it is recorded, and nothing reacts to it.
func TestAVisitReadFromHistoryIsHistory(t *testing.T) {
	env := setup(t)
	old := intakeNow.AddDate(0, 0, -10).Format(time.RFC3339)

	deliverMessages(t, env, fmt.Sprintf(
		`{"type":"page","messageId":"old-page","anonymousId":"visit-browser","timestamp":%q,"properties":{"url":"https://shop.example/"}}`, old))

	got := visits(t, env)
	assert.Equal(t, []string{`12:00 {"url":"https://shop.example/"}`}, got)
	told := testhelper.Queued[*contactevents.VisitStarted](t, env, systemevent.VisitStarted)
	assert.Empty(t, told, "no webhook, Rule or Automation is told")
}
