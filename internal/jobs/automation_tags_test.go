package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// Fixture automation 104 applies "engaged" then removes "vip"; run 1100 enrolls
// contact 1 (who has vip and newsletter). Tag steps send nothing.
func TestAutomationTagSteps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := newMailbox()

	queueStep(t, env, 1100)
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent())
	names, err := env.Unscoped.Tag.Query().
		Where(tag.HasContactsWith(contact.ID(fixtures.ContactAliceID))).
		Order(ent.Asc(tag.FieldName)).
		Select(tag.FieldName).
		Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"engaged", "newsletter"}, names)
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunTagOnEngagementAliceID).ProgressState)
}
