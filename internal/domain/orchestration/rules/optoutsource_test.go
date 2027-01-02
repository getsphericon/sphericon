package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An archived Automation is still a source a Record opt-out may leave, as the API's create of an
// Unsubscribe has it: only one the Workspace never had is unknown.
func TestAnArchivedAutomationIsAKnownSourceOfARecordOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	archived := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	s := scoped.New(env.DB, archived.WorkspaceID)
	m := testhelper.Module[*rules.Module](env)

	known, err := m.UnknownOptOutSource(t.Context(), s, []sendingsource.Source{sendingsource.Automation(archived.ID)})
	require.NoError(t, err)
	assert.Nil(t, known, "an archived Automation of the Workspace is known")

	missing, err := m.UnknownOptOutSource(t.Context(), s, []sendingsource.Source{sendingsource.Automation(archived.ID + 100000)})
	require.NoError(t, err)
	require.NotNil(t, missing)
	assert.Equal(t, archived.ID+100000, missing.AutomationID)
}

// A Record opt-out is refused when saved for a source its Channel does not take, or an Automation or a
// Topic the Workspace does not have.
func TestARecordOptOutIsSavedOnlyForASourceTheChannelTakesAndTheWorkspaceHas(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	create := func(channel channels.Channel, source sendingsource.Source) error {
		// test writes: the save under test of a Rule with a Record opt-out
		_, err := m.Create(ctx, s, rules.CreateInput{Name: "Opt out", TriggerEvents: testhelper.RuleMatchers("plan_chosen"), Actions: []ruleaction.Action{{Type: ruleaction.RecordOptOut, Channel: channel, SendingSource: source}}})
		return err
	}

	require.ErrorIs(t, create(channels.SMS, sendingsource.Broadcasts()), rules.ErrInvalid, "sms takes everything only")
	require.ErrorIs(t, create(channels.Telegram, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)), rules.ErrInvalid, "telegram takes everything only")
	require.ErrorIs(t, create(channels.Email, sendingsource.Source{}), rules.ErrInvalid, "a source is named")
	require.ErrorIs(t, create("fax", sendingsource.Everything()), rules.ErrInvalid, "the Channel is known")
	require.ErrorIs(t, create(channels.Email, sendingsource.Automation(999999)), rules.ErrInvalid, "an Automation the Workspace does not have")
	require.ErrorIs(t, create(channels.Email, sendingsource.Topic(999999)), rules.ErrInvalid, "a Topic the Workspace does not have")
	require.ErrorIs(t, create(channels.Email, sendingsource.Topic(fixtures.TopicGlobexID)), rules.ErrInvalid, "a Topic of another Workspace")
	require.ErrorIs(t, create(channels.SMS, sendingsource.Topic(fixtures.TopicPromotionsID)), rules.ErrInvalid, "sms takes everything only")
	require.NoError(t, create(channels.Email, sendingsource.Topic(fixtures.TopicPromotionsID)))
	require.NoError(t, create(channels.Email, sendingsource.Topic(fixtures.TopicArchivedID)), "an archived Topic is still a source to leave")
	require.NoError(t, create(channels.Email, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))
	require.NoError(t, create(channels.Telegram, sendingsource.Everything()))
	require.ErrorIs(t, create(channels.WhatsApp, sendingsource.Broadcasts()), rules.ErrInvalid, "whatsapp takes everything only")
	require.NoError(t, create(channels.WhatsApp, sendingsource.Everything()))
}
