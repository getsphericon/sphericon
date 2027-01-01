package jobs_test

import (
	"testing"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Every consumer's job runs in the events queue (ADR 0101), whatever event it is queued for: the
// queue is declared by the job's args, so a consumer whose args forget it would share the default
// queue's workers with everything else.
func TestEveryConsumersJobRunsInTheEventsQueue(t *testing.T) {
	for _, name := range registry.Names() {
		env := events.Envelope{ID: "evt", Name: name, WorkspaceID: fixtures.AcmeID, Data: []byte(testhelper.Document(t, map[string]any{"action": name}))}
		ev, err := registry.Decode(env)
		require.NoError(t, err, name)
		published := events.PublishedOf(env, ev)
		wanting := lo.Filter(jobs.EventConsumers(), func(c events.Consumer, _ int) bool { return c.Wants(published) })
		for _, c := range wanting {
			args, err := c.Job(published)
			require.NoError(t, err)
			withOpts, ok := args.(river.JobArgsWithInsertOpts)
			require.True(t, ok, "%s: %s declares no InsertOpts", name, args.Kind())
			queue := withOpts.InsertOpts().Queue
			assert.Equal(t, events.QueueEvents, queue, "%s: %s", name, args.Kind())
		}
	}
}
