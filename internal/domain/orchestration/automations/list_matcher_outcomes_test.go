package automations_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExitAndGoalEventsMatchOneQualifyingProduct(t *testing.T) {
	for _, tc := range []struct {
		sku     string
		outcome automationrun.ProgressState
	}{
		{"X", automationrun.ProgressStateExited},
		{"Y", automationrun.ProgressStateGoalReached},
	} {
		t.Run(string(tc.outcome), func(t *testing.T) {
			env := testhelper.Setup(t)
			run := env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunEndingClosingID)
			const automationID = fixtures.AutomationEndingClosingID
			now := time.Now()
			split := map[string]any{"products": []map[string]any{{"sku": tc.sku, "quantity": 1}, {"sku": "Z", "quantity": 3}}}
			match := map[string]any{"products": []map[string]any{{"sku": "Z", "quantity": 1}, {"sku": tc.sku, "quantity": 2}}}

			// test writes: each purchase's effect on the existing Enrollment is under test.
			handStored(t, env, run.ContactID, endingClosingClosed, collected(run.ContactID, endingClosingClosed, now, split))
			afterSplit := onlyRunOf(t, env, automationID, run.ContactID)
			assert.Equal(t, automationrun.ProgressStateActive, afterSplit)
			handStored(t, env, run.ContactID, endingClosingClosed, collected(run.ContactID, endingClosingClosed, now.Add(time.Second), match))
			afterMatch := onlyRunOf(t, env, automationID, run.ContactID)
			assert.Equal(t, tc.outcome, afterMatch)
		})
	}
}

func TestWaitForEventMatchesOneProductOnTheArrivingEvent(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsForBigOrderID)
	const action = "order.completed"
	split := map[string]any{"products": []map[string]any{{"sku": "Y", "quantity": 1}, {"sku": "Z", "quantity": 3}}}
	match := map[string]any{"products": []map[string]any{{"sku": "Z", "quantity": 1}, {"sku": "Y", "quantity": 2}}}

	// The triggering Event has Y × 3. Only a qualifying arriving Event should wake the Enrollment.
	w.clock.Advance(time.Minute)
	// test writes: the arrival of each purchase is the operation under test.
	handStored(t, w.env, w.contact.ID, action, collected(w.contact.ID, action, w.clock.Now(), split))
	afterSplit := w.standsOn(t, w.runID)
	assert.Equal(t, w.wait, afterSplit)
	w.clock.Advance(time.Minute)
	handStored(t, w.env, w.contact.ID, action, collected(w.contact.ID, action, w.clock.Now(), match))
	afterMatch := w.standsOn(t, w.runID)
	outcome := w.outcome(t, w.runID)
	assert.Equal(t, w.arrived, afterMatch)
	assert.Equal(t, "arrived", outcome)
}
