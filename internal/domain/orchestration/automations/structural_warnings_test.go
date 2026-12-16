package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

func TestAWarningFollowsEveryPathThatCanSendBeforeWaiting(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		version, want := flowBeforeWaiting(rt)

		got := automations.StructuralWarnings(version)

		assert.ElementsMatch(rt, want, got)
	})
}

func flowBeforeWaiting(rt *rapid.T) (*ent.AutomationVersion, []automations.StructuralWarning) {
	wait := automationstep.New(automationstep.Wait{Seconds: 60})
	paths := make([]automationstep.SplitPath, 2)
	want := make([]automations.StructuralWarning, 0)
	rejoinsWithoutWait := false
	for i := range paths {
		send := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.SMS{Text: "Hello"}}
		switch rapid.IntRange(0, 2).Draw(rt, "path layout") {
		case 0:
			paths[i] = automationstep.SplitPath{Weight: 50, Steps: []automationstep.Step{send}}
			rejoinsWithoutWait = true
			want = append(want, automations.StructuralWarning{Code: "send_before_wait", StepID: &send.ID})
		case 1:
			paths[i] = automationstep.SplitPath{Weight: 50, Steps: []automationstep.Step{send, wait}}
			want = append(want, automations.StructuralWarning{Code: "send_before_wait", StepID: &send.ID})
		case 2:
			paths[i] = automationstep.SplitPath{Weight: 50, Steps: []automationstep.Step{wait, send}}
		}
	}
	after := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.Telegram{Text: "Hello"}}
	if rejoinsWithoutWait {
		want = append(want, automations.StructuralWarning{Code: "send_before_wait", StepID: &after.ID})
	}
	version := &ent.AutomationVersion{
		TriggerAction: "Cart Viewed",
		Goal:          &eventmatcher.Matcher{Action: orders.ActionCompleted},
		Steps:         automationstep.Root(automationstep.New(automationstep.Split{Paths: paths}), after),
	}

	return version, want
}
