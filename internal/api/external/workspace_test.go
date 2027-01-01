package external_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workspaceOf reads the Workspace a token of Acme acts in. Any token reads it: the Workspace
// a token acts in is no scope's secret, as me_get is not.
func workspaceOf(t *testing.T, env *testhelper.TestEnv) *externalapi.WorkspaceResource {
	t.Helper()
	return workspaceOfID(t, env, fixtures.AcmeID)
}

// workspaceOfID is workspaceOf for a token of the Workspace with the id.
func workspaceOfID(t *testing.T, env *testhelper.TestEnv, id int64) *externalapi.WorkspaceResource {
	t.Helper()
	res, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, id, apitokens.ScopeContactsRead)).WorkspaceGet(t.Context())
	require.NoError(t, err)
	ws := res
	return &ws.Response
}

// An agent reads the Send cap the platform set on its Workspace (ADR 0067) and the Workspace's
// sends over the last 24 hours, to explain or plan around a slow send.
func TestExternalWorkspaceCarriesItsSendCapAndTheLast24HourSends(t *testing.T) {
	env := testhelper.Setup(t)

	ws := workspaceOfID(t, env, fixtures.AllowanceID)

	assert.Equal(t, entityIDString(fixtures.AllowanceID), ws.ID)
	assert.Equal(t, fixtures.AllowanceName, ws.Name)
	want := externalapi.NewNilSendCap(externalapi.SendCap{
		PerDay: 5000,
		// Three sends inside the window: two through the default Integration and one through the
		// SES one; the older one is outside it.
		SentLast24h: 3,
	})
	assert.Equal(t, want, ws.SendCap)
}

func TestExternalWorkspaceWithoutASendCapReadsNull(t *testing.T) {
	env := testhelper.Setup(t)

	ws := workspaceOf(t, env)

	assert.True(t, ws.SendCap.IsNull(), "got %+v", ws.SendCap)
}

// On an Instance without Send caps a stored value has no effect, so none is shown either.
func TestExternalWorkspaceOnAnInstanceWithoutSendCapsReadsNull(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

	ws := workspaceOfID(t, env, fixtures.AllowanceID)

	assert.True(t, ws.SendCap.IsNull(), "got %+v", ws.SendCap)
}

// An agent reads whether marketing email needs a Verified address (ADR 0428) and has no operation
// that changes it: only a person does, in the frontend. Acme has the rule on, as a new Workspace
// does, Dunder off.
func TestExternalWorkspaceCarriesTheVerifiedAddressRule(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID int64
		want        bool
	}{
		"Acme":   {fixtures.AcmeID, true},
		"Dunder": {fixtures.DunderID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			ws := workspaceOfID(t, env, tc.workspaceID)

			assert.Equal(t, tc.want, ws.RequireVerifiedAddress)
		})
	}
}

// An agent reads the Workspace's sending rules (ADR 0134, ADR 0137) to explain a marketing message
// that waits or is skipped; only a person changes them, in the frontend.
func TestExternalReadsTheWorkspacesSendingRules(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).WorkspaceSendingRules(t.Context())
	require.NoError(t, err)
	ws := res

	wantCap := externalapi.FrequencyCap{Channel: externalapi.FrequencyCapChannelSMS, Country: externalapi.NilCountryCode{Null: true},
		MaxMessages: externalapi.NewNilFrequencyCapMaxMessages(3), PeriodMinutes: externalapi.NewNilFrequencyCapPeriodMinutes(1440)}
	assert.Equal(t, []externalapi.FrequencyCap{wantCap}, ws.FrequencyCaps)
	channels := lo.Map(ws.SendingWindows, func(w externalapi.SendingWindow, _ int) externalapi.SendingWindowChannel { return w.Channel })
	require.Equal(t, []externalapi.SendingWindowChannel{externalapi.SendingWindowChannelSMS, externalapi.SendingWindowChannelWhatsapp}, channels)
	window := ws.SendingWindows[0]
	assert.True(t, window.Country.Null)
	allDay := lo.Map([]externalapi.Weekday{
		externalapi.WeekdayMonday, externalapi.WeekdayTuesday, externalapi.WeekdayWednesday, externalapi.WeekdayThursday,
		externalapi.WeekdayFriday, externalapi.WeekdaySaturday, externalapi.WeekdaySunday,
	}, func(day externalapi.Weekday, _ int) externalapi.SendingWindowHours {
		return externalapi.SendingWindowHours{Day: day, StartMinute: 0, EndMinute: 1440}
	})
	assert.Equal(t, allDay, window.Hours, "Acme's SMS window in the fixtures is open all day")
}

// The Workspace resource no longer embeds the rules: they are read from their own resource.
func TestExternalWorkspaceHasNoSendingRules(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).WorkspaceGet(t.Context())
	require.NoError(t, err)
	raw, err := json.Marshal(res.Response)
	require.NoError(t, err)

	assert.NotContains(t, string(raw), "sendingRules")
}

// The rules answered are those of the token's own Workspace: Globex's token reads Globex's cap for
// Germany, which Acme's token does not.
func TestExternalSendingRulesAreTheTokensOwnWorkspacesRules(t *testing.T) {
	germany := externalapi.FrequencyCap{Channel: externalapi.FrequencyCapChannelSMS, Country: externalapi.NewNilCountryCode("DE"),
		MaxMessages: externalapi.NewNilFrequencyCapMaxMessages(1), PeriodMinutes: externalapi.NewNilFrequencyCapPeriodMinutes(60)}
	for name, tc := range map[string]struct {
		workspaceID int64
		holds       bool
	}{
		"Globex": {fixtures.GlobexID, true},
		"Acme":   {fixtures.AcmeID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeContactsRead))

			res, err := c.WorkspaceSendingRules(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.holds, slices.Contains(res.FrequencyCaps, germany))
		})
	}
}

// The rules are read-only on /api: a write is a method the contract does not offer there (ADR 0137).
func TestExternalSendingRulesOfferNoWrite(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

			rec := send(t, env, bearer, method, "/api/workspace/sending-rules", `{}`, map[string]string{"Content-Type": "application/json", "If-Match": `"1"`})

			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
		})
	}
}
