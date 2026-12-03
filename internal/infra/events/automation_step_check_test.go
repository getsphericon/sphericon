package events_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// clickedStep is a Step id; the CHECK reads only whether it is set.
const clickedStep = automationstep.ID("0245f8a8-d748-5892-a036-75c8761fefa4")

// The database refuses, whatever code writes it (events_automation_step_check, ADR 0191), a click
// of an Automation's message that does not name the version and the Step that sent it, a version
// without its Step, and a Step on an Event of no Automation or of a Broadcast.
func TestTheDatabaseRefusesAnEventWithABrokenAutomationStep(t *testing.T) {
	cases := map[string]func(c *ent.EventScopedCreate){
		"an Automation's click without its version and Step": func(c *ent.EventScopedCreate) {
			c.SetAction(systemevent.SmsClicked).SetAutomationID(fixtures.AutomationWelcomeSeriesID)
		},
		"an Automation's click without its Step": func(c *ent.EventScopedCreate) {
			c.SetAction(systemevent.EmailClicked).SetAutomationID(fixtures.AutomationWelcomeSeriesID).
				SetAutomationVersionID(fixtures.AutomationWelcomeSeriesVersionID)
		},
		"an Automation's click without its version": func(c *ent.EventScopedCreate) {
			c.SetAction(systemevent.TelegramClicked).SetAutomationID(fixtures.AutomationWelcomeSeriesID).
				SetAutomationStepID(clickedStep)
		},
		"a Step of no Automation": func(c *ent.EventScopedCreate) {
			c.SetAction(systemevent.EmailOpened).
				SetAutomationVersionID(fixtures.AutomationWelcomeSeriesVersionID).SetAutomationStepID(clickedStep)
		},
		"a Step on a Broadcast's Event": func(c *ent.EventScopedCreate) {
			c.SetAction(systemevent.EmailClicked).SetBroadcastID(fixtures.BroadcastSentID).
				SetAutomationID(fixtures.AutomationWelcomeSeriesID).
				SetAutomationVersionID(fixtures.AutomationWelcomeSeriesVersionID).SetAutomationStepID(clickedStep)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// test writes: the refused insert is the operation under test.
			create := env.DB.Scoped(fixtures.AcmeID).Event().Create().SetSubjectID("someone@example.com")
			change(create)
			err := create.Exec(t.Context())
			require.Error(t, err)
			assert.True(t, ent.IsConstraintError(err), "a constraint refuses it: %v", err)
		})
	}
}
