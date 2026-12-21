package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAutomationChannelReportAgreesAcrossSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	id := testhelper.ID(fixtures.AutomationLedgerID)
	token := env.ScopedBearerFor(t, fixtures.LedgerID, apitokens.ScopeAutomationsRead)

	site, err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LedgerID), AutomationID: siteapi.EntityID(id),
	})
	require.NoError(t, err)
	external, err := env.ExternalWithToken(t, token).AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: externalapi.EntityID(id)})
	require.NoError(t, err)
	mcp := call(t, env.MCPClient(t, token), "automations_report", map[string]any{"automationId": id})
	require.False(t, mcp.IsError, mcp.Text)

	// The newest definition has only an Email Step. Send history keeps the other Channels.
	const want = `[
	  {"channel":"email","delivered":1,"bounced":0,"complained":0,"captured":1,"clicks":1,"unsubscribed":1,
	   "opens":{"value":0,"confidence":"low"},"machineOpens":{"value":0,"confidence":"low"}},
	  {"channel":"telegram","clicks":0,"unsubscribed":2},
	  {"channel":"sms","delivered":0,"undelivered":1,"clicks":0,"unsubscribed":1}
	]`
	siteJSON, err := json.Marshal(site.Channels)
	require.NoError(t, err)
	externalJSON, err := json.Marshal(external.Channels)
	require.NoError(t, err)
	mcpJSON, err := json.Marshal(decode(t, mcp.Text)["channels"])
	require.NoError(t, err)

	assert.JSONEq(t, want, string(siteJSON))
	assert.JSONEq(t, want, string(externalJSON))
	assert.JSONEq(t, want, string(mcpJSON))
	emailV1 := `{"channel":"email","delivered":1,"bounced":0,"complained":0,"captured":0,"clicks":1,"unsubscribed":1,
		"opens":{"value":0,"confidence":"low"},"machineOpens":{"value":0,"confidence":"low"}}`
	emailV2 := `{"channel":"email","delivered":0,"bounced":0,"complained":0,"captured":1,"clicks":0,"unsubscribed":0,
		"opens":{"value":0,"confidence":"low"},"machineOpens":{"value":0,"confidence":"low"}}`
	sms := `{"channel":"sms","delivered":0,"undelivered":1,"clicks":0,"unsubscribed":1}`
	telegram := `{"channel":"telegram","clicks":0,"unsubscribed":2}`
	// Version 2 reuses the first version's SMS Step ID for Email. Each Channel keeps its own total.
	const emailStep = "5d0b1c6e-2f4a-5b8e-9c71-15560a000003"
	const reusedStep = "5d0b1c6e-2f4a-5b8e-9c71-15560a000004"
	const telegramStep = "5d0b1c6e-2f4a-5b8e-9c71-15560a000005"
	wantSteps := []stepReportFigures{
		{StepID: reusedStep, Sent: 1, Figures: json.RawMessage(emailV2)},
		{StepID: emailStep, Sent: 1, Figures: json.RawMessage(emailV1)},
		{StepID: reusedStep, Sent: 1, Figures: json.RawMessage(sms)},
		{StepID: telegramStep, Sent: 2, Figures: json.RawMessage(telegram)},
	}
	wantVersions := []stepReportFigures{
		{Version: 1, StepID: emailStep, Sent: 1, Figures: json.RawMessage(emailV1)},
		{Version: 1, StepID: reusedStep, Sent: 1, Figures: json.RawMessage(sms)},
		{Version: 1, StepID: telegramStep, Sent: 2, Figures: json.RawMessage(telegram)},
		{Version: 2, StepID: reusedStep, Sent: 1, Figures: json.RawMessage(emailV2)},
	}
	mcpReport := decode(t, mcp.Text)
	assertStepReportFigures(t, wantSteps, site.Steps, external.Steps, mcpReport["steps"])
	assertStepReportFigures(t, wantVersions, site.VersionSteps, external.VersionSteps, mcpReport["versionSteps"])
}

func TestAutomationChannelReportLeavesOutUnusedChannels(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	got := call(t, s, "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationCartwheelCartID)})

	require.False(t, got.IsError, got.Text)
	raw, err := json.Marshal(decode(t, got.Text)["channels"])
	require.NoError(t, err)
	assert.JSONEq(t, `[{"channel":"sms","delivered":0,"undelivered":0,"clicks":1,"unsubscribed":0}]`, string(raw))
}

type stepReportFigures struct {
	StepID  string          `json:"stepId"`
	Version int             `json:"version,omitempty"`
	Sent    int             `json:"sent"`
	Figures json.RawMessage `json:"figures"`
}

func assertStepReportFigures(t *testing.T, want []stepReportFigures, reports ...any) {
	t.Helper()
	expected, err := json.Marshal(want)
	require.NoError(t, err)
	for _, report := range reports {
		raw, err := json.Marshal(report)
		require.NoError(t, err)
		var got []stepReportFigures
		require.NoError(t, json.Unmarshal(raw, &got))
		actual, err := json.Marshal(got)
		require.NoError(t, err)
		assert.JSONEq(t, string(expected), string(actual))
	}
}
