package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Live events say why they rejected something in the Instance's language, while the API that was
// called goes on answering in English (ADR 0381).
func TestARejectedLiveEventsReasonIsInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	key := issueKey(t, admin, "segment")
	post := func(path, header, value, body string) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(header, value)
		return env.Serve(req).Body.String()
	}

	wrongType := post("/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `{"events":[{"visitorId":"v-1","action":7}]}`)
	post("/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `{"events":`)
	// JSON that fails at its root names no property to say it of.
	post("/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `[]`)
	withoutID := post("/sources/segment", "Authorization", "Bearer "+key.Key, `{"type":"track","anonymousId":"v-3","event":"Seen"}`)
	// test writes: collecting an Event that claims a reserved action is the operation under test
	answered, err := env.CollectAcme(t).CollectEventsCreate(ctx, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v-4", Action: systemevent.EmailOpened, ClientEventID: "reserved-1"}},
	})
	require.NoError(t, err)

	listed, err := admin.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{WorkspaceID: acme()})
	require.NoError(t, err)
	reasons := lo.Map(listed.Items, func(a siteapi.SiteTrackingAttempt, _ int) string { return a.Reason })
	assert.Empty(t, lo.Filter(reasons, func(reason string, _ int) bool { return strings.Contains(reason, "decode") }), "the decoder's English")
	wrongValue := i18n.TIn(i18n.Spanish, i18n.ProblemInvalidType, nil)
	rejected := func(why i18n.Text) string {
		return i18n.Joined(": ", i18n.Msg(i18n.ErrorsEventRejected, nil), why).In(i18n.Spanish)
	}
	undecoded := i18n.TIn(i18n.Spanish, i18n.ErrorsLiveRequestUndecoded, nil)
	noID := rejected(i18n.Msg(i18n.ErrorsEventMessageIdRequired, nil))
	reserved := rejected(i18n.Msg(i18n.ErrorsEventActionReserved, map[string]any{"Action": systemevent.EmailOpened}))
	assert.Subset(t, reasons, []string{"/events/0/action: " + wrongValue, undecoded, noID, reserved})
	assert.Contains(t, answered.Results[0].Error.Value.Detail.Value, `action "email.opened" is reserved for the system`)
	assert.NotContains(t, wrongType+withoutID, wrongValue)
}
