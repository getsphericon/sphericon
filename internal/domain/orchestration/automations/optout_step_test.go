package automations_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A Record opt-out is refused when saved for a source its Channel does not take, or an Automation the
// Workspace does not have.
func TestARecordOptOutStepIsRefusedForASourceTheChannelDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	create := func(channel channels.Channel, source sendingsource.Source) error {
		// test writes: the save under test of an Automation with a Record opt-out
		_, err := m.Create(ctx, s, automations.CreateInput{
			Name: "Opt out", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "demo.requested"}},
			Steps: steps(automationstep.OptOut{Channel: channel, SendingSource: source}),
		})
		return err
	}

	require.ErrorIs(t, create(channels.SMS, sendingsource.Broadcasts()), automations.ErrInvalidStep, "sms takes everything only")
	require.ErrorIs(t, create(channels.Telegram, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)), automations.ErrInvalidStep)
	require.ErrorIs(t, create(channels.Email, sendingsource.Source{}), automations.ErrInvalidStep, "a source is named")
	require.ErrorIs(t, create("fax", sendingsource.Everything()), automations.ErrInvalidStep, "the Channel is known")
	require.ErrorIs(t, create(channels.Email, sendingsource.Automation(999999)), automations.ErrInvalidStep, "an Automation the Workspace does not have")
	require.ErrorIs(t, create(channels.Email, sendingsource.Topic(999999)), automations.ErrInvalidStep, "a Topic the Workspace does not have")
	require.ErrorIs(t, create(channels.Email, sendingsource.Topic(fixtures.TopicGlobexID)), automations.ErrInvalidStep, "a Topic of another Workspace")
	require.ErrorIs(t, create(channels.SMS, sendingsource.Topic(fixtures.TopicPromotionsID)), automations.ErrInvalidStep, "sms takes everything only")
	require.NoError(t, create(channels.Email, sendingsource.Topic(fixtures.TopicArchivedID)), "an archived Topic is still a source to leave")
	require.NoError(t, create(channels.Email, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))
	require.NoError(t, create(channels.Telegram, sendingsource.Everything()))
}
