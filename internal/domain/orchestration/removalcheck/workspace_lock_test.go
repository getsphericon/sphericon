package removalcheck_test

import (
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
)

// Every write that creates a use a Removal check reads (Live use or Definition use), and the
// archive of a Segment, which a draft's schedule copies the Condition of, waits for the Workspace's
// lock (ADR 0099), so a removal that holds it never passes its check on a use made meanwhile. Each
// removal that runs the Removal check is raced against the writes it reads in its use case's own
// test. What each write answers once it runs is its own module's concern; here it only has to wait.
func TestEveryWriteThatCreatesAUseWaitsForTheWorkspaceLock(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	sends := testhelper.Module[*broadcasts.Module](env)
	segs := testhelper.Module[*segments.Module](env)
	save := testhelper.Module[*segmentsaving.UseCase](env)
	ruleset := testhelper.Module[*rules.Module](env)
	autos := testhelper.Module[*automations.Module](env)
	renamed := new("Renamed")

	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"archive a Segment", func() error { _, err := segs.Archive(ctx, s, fixtures.SegmentRetiredID); return err }},
		// test writes: the Segment create under test: it waits for the Workspace's lock
		{"create a Segment", func() error { _, err := save.Create(ctx, s, segments.CreateInput{Name: "New"}); return err }},
		{"update a Segment", func() error {
			// test writes: the Segment update is the write under test: it must wait for the Workspace lock
			_, err := save.Update(ctx, s, fixtures.SegmentActiveID, segments.UpdateInput{Revision: new(testhelper.SegmentRevisionIn(ctx, t, s, fixtures.SegmentActiveID)), Name: patch.Set("Renamed")})
			return err
		}},
		{"schedule a Broadcast", func() error {
			// test writes: the Broadcast schedule is the write under test: it must wait for the Workspace lock
			_, err := sends.Schedule(ctx, s, fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
			return err
		}},
		{"send a Broadcast", func() error {
			// test writes: the Broadcast send is the write under test: it must wait for the Workspace lock
			_, err := sends.Send(ctx, s, fixtures.BroadcastScheduledID, testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastScheduledID))
			return err
		}},
		{"archive a Broadcast", func() error { _, err := sends.Archive(ctx, s, fixtures.BroadcastFailedID); return err }},
		// test writes: the Rule create under test: it waits for the Workspace's lock
		{"create a Rule", func() error { _, err := ruleset.Create(ctx, s, rules.CreateInput{Name: "New"}); return err }},
		{"update a Rule", func() error {
			// test writes: the Rule update is the write under test: it must wait for the Workspace lock
			_, err := ruleset.Update(ctx, s, fixtures.RuleInactiveID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, s, fixtures.RuleInactiveID)), Name: renamed})
			return err
		}},
		{"publish a Rule", func() error {
			// test writes: the rule publish is the write under test: it must wait for the Workspace lock
			_, err := ruleset.Publish(ctx, s, fixtures.RuleInactiveID, testhelper.RuleRevisionIn(ctx, t, s, fixtures.RuleInactiveID))
			return err
		}},
		// test writes: the Automation create under test: it waits for the Workspace's lock
		{"create an Automation", func() error { _, err := autos.Create(ctx, s, automations.CreateInput{Name: "New"}); return err }},
		{"update an Automation", func() error {
			// test writes: the Automation update is the write under test: it must wait for the Workspace lock
			_, err := autos.Update(ctx, s, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationWinBackID)), Name: renamed})
			return err
		}},
		{"publish an Automation", func() error {
			// test writes: the Automation publish is the write under test: it must wait for the Workspace lock
			_, err := autos.Publish(ctx, s, fixtures.AutomationWinBackID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationWinBackID))
			return err
		}},
		// test writes: the Automation archive is the write under test: it must wait for the Workspace lock
		{"archive an Automation", func() error { _, err := autos.Archive(ctx, s, fixtures.AutomationJobsEditableID); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env.QueueBehindWorkspaceLock(t, s, testhelper.Writer{Name: tc.name, Run: tc.run})
		})
	}
}
