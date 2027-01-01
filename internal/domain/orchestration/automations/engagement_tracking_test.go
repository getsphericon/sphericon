package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Destination's Engagement tracking consent is what the person decided, on every Channel (ADR
// 0120): its Events start, end and complete an Automation like any System event of what the
// person does.
func TestEngagementTrackingConsentTriggersExitsAndCompletes(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	pairs := [][2]string{
		{systemevent.EmailEngagementTrackingDenied, systemevent.EmailEngagementTrackingGranted},
		{systemevent.SmsEngagementTrackingDenied, systemevent.SmsEngagementTrackingGranted},
		{systemevent.TelegramEngagementTrackingDenied, systemevent.TelegramEngagementTrackingGranted},
	}

	for _, pair := range pairs {
		denied, granted := pair[0], pair[1]
		// test writes: the Create under test: it accepts the Engagement tracking Events as a Trigger and an exit
		onRefusal, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "On " + denied, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: denied}}, ExitEvents: []eventmatcher.Matcher{{Action: granted}},
		})
		require.NoError(t, err, denied)
		// test writes: the Create under test: it accepts the Engagement tracking Events as a Trigger and a goal
		onGrant, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "On " + granted, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: granted}}, ExitEvents: []eventmatcher.Matcher{},
			GoalEvent: &eventmatcher.Matcher{Action: denied},
		})
		require.NoError(t, err, granted)

		assert.NotZero(t, onRefusal.ID)
		assert.NotZero(t, onGrant.ID)
	}
}
