package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// An archived Automation does not hold the type of a Custom field its Steps read, so the field may
// change type before the Automation comes back: Publish then refuses the Step, at its field.
func TestPublishRefusesAStepWhoseCustomFieldChangedTypeWhileArchived(t *testing.T) {
	for name, c := range map[string]struct {
		step    automationstep.Payload
		fieldID int64
		at      string
	}{
		"a Wait until on its date": {
			step: automationstep.WaitUntil{Until: automationstep.OnDate{Date: datetrigger.Date{
				Field: datetrigger.Field{Kind: datetrigger.CustomField, Key: fixtures.CustomFieldWonkaSeenAtKey}, Recurrence: localcalendar.Once, LocalTime: "10:00",
			}}},
			fieldID: fixtures.CustomFieldWonkaSeenAtID,
			at:      "steps.steps[0].until.field",
		},
		"a Branch that tests it as a number": {
			step: automationstep.Branch{
				Paths: []automationstep.BranchPath{{
					Condition: conditiontree.Branch{Group: groupOf(t, `{"kind":"customField","key":"score","test":{"kind":"number","operator":"gt","value":5}}`)},
					Steps:     []automationstep.Step{},
				}},
				Otherwise: automationstep.Root(),
			},
			fieldID: fixtures.CustomFieldWonkaScoreID,
			at:      "steps.steps[0].paths[0].condition.entries[0]",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			s := scoped.New(env.DB, fixtures.WonkaID)
			m := testhelper.Module[*automations.Module](env)
			// test writes: the draft whose Publish is under test
			a, err := m.Create(ctx, s, automations.CreateInput{
				Name: "Reads a field", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signed_up"}}, Steps: steps(c.step),
			})
			require.NoError(t, err)
			// test writes: archived, the Automation holds no field
			_, err = m.Archive(ctx, s, a.ID)
			require.NoError(t, err)
			// test writes: the field changes type under the archived Automation
			_, err = testhelper.Module[*customfieldretyping.UseCase](env).Update(ctx, s, c.fieldID, contacts.CustomFieldUpdateInput{Type: patch.Set(customfieldtype.String)})
			require.NoError(t, err)
			// test writes: only a kept Automation is published
			_, err = m.Unarchive(ctx, s, a.ID)
			require.NoError(t, err)

			_, err = m.Publish(ctx, s, a.ID, testhelper.AutomationRevisionIn(ctx, t, s, a.ID))

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			fields := refusedFields(t, err)
			assert.Equal(t, []string{c.at}, fields)
		})
	}
}
