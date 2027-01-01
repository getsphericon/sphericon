package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Contact created via `data_source` gave no consent, so no Automation mails it until a
// Confirmation is recorded, though the Workspace needs no Verified address (Reach does not).
func TestAnAutomationDoesNotMailAContactCreatedViaADataSourceWithNoConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, apitokens.ScopeEventsWrite))
	const address = "created-by-an-event@example.com"

	// test writes: the Event of an unknown address, which creates the Contact and enrolls it, is the operation under test.
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "active_reach", Email: externalapi.NewOptNilEmailAddress(address)}},
	})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, unfencedSteps(env))
	created, err := scoped.New(env.DB, fixtures.ReachID).Contact().Query().Where(contact.EmailEQ(address)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "data_source", string(created.CreatedVia))
	sent, err := scoped.New(env.DB, fixtures.ReachID).OutboundMessage().Query().Where(outboundmessage.DestinationEQ(address)).All(t.Context())
	require.NoError(t, err)
	messages := lo.Map(sent, func(m *ent.OutboundMessage, _ int) string {
		return string(m.DeliveryState) + " " + string(lo.FromPtr(m.SkippedReason))
	})
	assert.Equal(t, []string{"skipped no_confirmation"}, messages)
}
