package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workspaceOf reads the Workspace a token of Acme acts in. Any token reads it: the Workspace
// a token acts in is no scope's secret, as whoami is not.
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

// An agent reads whether the Workspace requires confirmed opt-in (ADR 0013) and has no operation
// that changes it: only a person turns it on, in the console.
func TestExternalWorkspaceCarriesConfirmedOptIn(t *testing.T) {
	env := testhelper.Setup(t)
	before := workspaceOf(t, env)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: changing the opt-in settings through /site is what the /api read is compared before and after
	_, err := owner.SiteWorkspacesUpdateConfirmationEmail(t.Context(), &siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: "hello@mail.acme.com",
	}, siteapi.SiteWorkspacesUpdateConfirmationEmailParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	// test writes: changing the opt-in settings through /site is what the /api read is compared before and after
	_, err = owner.SiteWorkspacesSetConfirmedOptIn(t.Context(), &siteapi.SiteSetConfirmedOptInInput{
		Enabled: true,
	}, siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	after := workspaceOf(t, env)

	assert.False(t, before.RequireConfirmedOptIn)
	assert.True(t, after.RequireConfirmedOptIn)
}

// An agent reads the Workspace's sending rules (ADR 0134, ADR 0137) to explain a marketing message
// that waits or is skipped; only a person changes them, in the console.
func TestExternalReadsTheWorkspacesSendingRules(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).WorkspaceSendingRules(t.Context())
	require.NoError(t, err)
	ws := res

	wantCap := externalapi.FrequencyCap{Channel: externalapi.FrequencyCapChannelSMS, Country: externalapi.NilCountryCode{Null: true},
		MaxMessages: externalapi.NewNilFrequencyCapMaxMessages(3), PeriodMinutes: externalapi.NewNilFrequencyCapPeriodMinutes(1440)}
	assert.Equal(t, []externalapi.FrequencyCap{wantCap}, ws.FrequencyCaps)
	channels := lo.Map(ws.SendingWindows, func(w externalapi.SendingWindow, _ int) externalapi.SendingWindowChannel { return w.Channel })
	require.Equal(t, []externalapi.SendingWindowChannel{externalapi.SendingWindowChannelSMS}, channels)
	window := ws.SendingWindows[0]
	assert.True(t, window.Country.Null)
	allDay := lo.Map([]externalapi.Weekday{
		externalapi.WeekdayMonday, externalapi.WeekdayTuesday, externalapi.WeekdayWednesday, externalapi.WeekdayThursday,
		externalapi.WeekdayFriday, externalapi.WeekdaySaturday, externalapi.WeekdaySunday,
	}, func(day externalapi.Weekday, _ int) externalapi.SendingWindowHours {
		return externalapi.SendingWindowHours{Day: day, StartMinute: 0, EndMinute: 1440}
	})
	assert.Equal(t, allDay, window.Hours, "Acme's window in the fixtures is open all day")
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
	env := testhelper.Setup(t)
	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead))

	res, err := globex.WorkspaceSendingRules(t.Context())
	require.NoError(t, err)

	wantCap := externalapi.FrequencyCap{Channel: externalapi.FrequencyCapChannelSMS, Country: externalapi.NewNilCountryCode("DE"),
		MaxMessages: externalapi.NewNilFrequencyCapMaxMessages(1), PeriodMinutes: externalapi.NewNilFrequencyCapPeriodMinutes(60)}
	assert.Contains(t, res.FrequencyCaps, wantCap, "Globex's own cap for Germany")

	acme, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).WorkspaceSendingRules(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, acme.FrequencyCaps, wantCap, "Acme's rules hold no cap of Globex's")
}

// The rules are read-only on /api: a write is a method the contract does not offer there (ADR 0137).
func TestExternalSendingRulesOfferNoWrite(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	headers := map[string]string{"Content-Type": "application/json", "If-Match": `"1"`}

	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete} {
		rec := send(t, env, bearer, method, "/api/workspace/sending-rules", `{}`, headers)

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "%s: %s", method, rec.Body.String())
	}
}
