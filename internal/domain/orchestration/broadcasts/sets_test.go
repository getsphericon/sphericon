package broadcasts_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// plantedSets answers every test with the one set it holds, which Postgres would not: a read that
// returns it read the port. It keeps the event actions each question tests.
type plantedSets struct {
	ids   []int64
	asked [][]string
}

func (p *plantedSets) Sets(_ context.Context, _ int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	p.asked = append(p.asked, lo.Map(tests, func(test condition.SetTest, _ int) string { return test.Event.Action }))
	sets := make([][]int64, len(tests))
	for i := range sets {
		sets[i] = p.ids
	}
	return condition.SetAnswer{Sets: sets}, nil
}

// toAnEventSegment points Acme's draft Broadcast at the Segment of the Contacts a message was sent
// to, whose Condition has an Event test, where its own Segment holds none.
func toAnEventSegment(t *testing.T, d *delivery) {
	t.Helper()
	// test writes: a Condition with an Event test is the audience under test: the draft's own holds none
	require.NoError(t, d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSegmentID(fixtures.SegmentMessageSentAudienceID).Exec(d.t.Context()))
}

// A Broadcast's audience size and the recipients its plan creates are read from the sets the port
// answers, in one read each (ADR 0347).
func TestAnAudienceIsReadFromTheSetsOfThePort(t *testing.T) {
	d := newDelivery(t, time.Now)
	toAnEventSegment(t, d)
	ctx := t.Context()
	src := &plantedSets{ids: []int64{fixtures.ContactAliceID}}
	conditions := condition.NewReadingSets(time.Now, src)
	module := d.broadcastsOver(conditions)
	del := broadcasts.NewDelivery(d.env.Bus, d.out, conditions, segments.New(d.env.Bus, conditions, time.Now), time.Now)
	draft := d.env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	version := int64(1)
	draft.SegmentVersion = &version

	size, err := module.AudienceSize(ctx, d.s, draft)
	require.NoError(t, err)
	assert.Equal(t, 1, size, "the planted set holds one Contact, with an address")
	assert.Equal(t, [][]string{{"message.sent"}}, src.asked)

	_, err = del.Plan(ctx, d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	planted, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID)).
		Select(broadcastrecipient.FieldContactID).Ints(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int{fixtures.ContactAliceID}, planted)
	assert.Equal(t, [][]string{{"message.sent"}, {"message.sent"}}, src.asked, "the plan asks once")
}
