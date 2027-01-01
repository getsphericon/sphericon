package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

func TestPathPreviewCountsEarlierSendsOnlyWithinTheWalk(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.CapEmail1ID)
	m := testhelper.Module[*automations.Module](env)
	in := automations.PathPreviewInput{ContactID: fixtures.ContactCapEmail1ReaderID, Draft: true}
	for range 2 {
		preview, err := m.PathPreview(t.Context(), s, fixtures.AutomationCapEmailPairID, in)
		require.NoError(t, err)
		kinds := lo.Map(preview.Steps, func(step automations.PathPreviewStep, _ int) automationstep.Kind { return step.Kind })
		require.Equal(t, []automationstep.Kind{automationstep.KindEmail, automationstep.KindEmail}, kinds)
		first, second := preview.Steps[0], preview.Steps[1]
		require.NotNil(t, first.Send)
		require.NotNil(t, second.Send)
		require.Equal(t, outboundmessages.PreviewSent, first.Send.Verdict)
		require.Equal(t, outboundmessages.PreviewDeferred, second.Send.Verdict)
		assert.Equal(t, new(deferralcause.FrequencyCap), second.Send.DeferralCause)
		until := first.ReachedAt.Add(24 * time.Hour)
		assert.Equal(t, &until, second.Send.DeferredUntil)
	}
}

// previewedStep is the first Step of the kind on the previewed path.
func previewedStep(preview automations.PathPreviewResult, kind automationstep.Kind) (automations.PathPreviewStep, bool) {
	return lo.Find(preview.Steps, func(step automations.PathPreviewStep) bool { return step.Kind == kind })
}

// The Steps after a Wait for event assumed to arrive read the author's sample of the Event: a Branch
// tests it. Without a sample, or with the wait assumed to time out, the Event is empty.
func TestPathPreviewReadsTheSampleOfAnAwaitedEventInABranch(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)
	steps := liveVersionOf(t, env, fixtures.AutomationAwaitedJudgedID).Steps.Steps
	wait, branch := steps[0], steps[1].Payload.(automationstep.Branch)
	over100, otherwise := branch.Paths[0].ID, branch.Otherwise.ID
	for name, c := range map[string]struct {
		outcome automations.WaitOutcome
		samples map[string]map[string]any
		want    automationstep.ID
	}{
		"a sample over 100":                 {automations.WaitArrived, map[string]map[string]any{"purchase": {"total": 150}}, over100},
		"a sample under 100":                {automations.WaitArrived, map[string]map[string]any{"purchase": {"total": 50}}, otherwise},
		"no sample":                         {automations.WaitArrived, nil, otherwise},
		"a sample of a wait that times out": {automations.WaitTimedOut, map[string]map[string]any{"purchase": {"total": 150}}, otherwise},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := m.PathPreview(t.Context(), s, fixtures.AutomationAwaitedJudgedID, automations.PathPreviewInput{
				ContactID:      fixtures.ContactOrScenariosAdaID,
				WaitOutcomes:   map[string]automations.WaitOutcome{wait.ID.String(): c.outcome},
				AwaitedSamples: c.samples,
			})

			require.NoError(t, err)
			judged, found := previewedStep(preview, automationstep.KindBranch)
			require.True(t, found)
			assert.Equal(t, &c.want, judged.PathID)
		})
	}
}

// A message after the wait prints the sample's properties.
func TestPathPreviewPrintsTheSampleOfAnAwaitedEventInAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)
	wait := liveVersionOf(t, env, fixtures.AutomationAwaitedTextID).Steps.Steps[0]

	preview, err := m.PathPreview(t.Context(), s, fixtures.AutomationAwaitedTextID, automations.PathPreviewInput{
		ContactID:      fixtures.ContactOrScenariosTessaID,
		WaitOutcomes:   map[string]automations.WaitOutcome{wait.ID.String(): automations.WaitArrived},
		AwaitedSamples: map[string]map[string]any{"purchase": {"product": "Lamp"}},
	})

	require.NoError(t, err)
	sms, found := previewedStep(preview, automationstep.KindSMS)
	require.True(t, found)
	require.NotNil(t, sms.Send)
	require.NotNil(t, sms.Send.Text)
	assert.Contains(t, *sms.Send.Text, "Thanks for Lamp")
}
