package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

func TestPathPreviewCountsEarlierSendsOnlyWithinTheWalk(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.CapEmail1ID)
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
