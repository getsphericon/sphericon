package arrival_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/arrival"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

var (
	now       = time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC)
	arrivedID = automationstep.ID{1}
	timedOut  = automationstep.ID{2}
	unknownID = automationstep.ID{3}
)

// noFacts fails a test that reads any fact: a Step that needs none reads none.
func noFacts(t *testing.T) arrival.Facts {
	t.Helper()
	return arrival.Facts{
		Contact: func() (automationstep.Contact, error) {
			t.Fatal("the Contact's calendar was read")
			return automationstep.Contact{}, nil
		},
		Message: func(automationstep.AwaitedMessage) (arrival.Heard, error) {
			t.Fatal("the message was read")
			return arrival.Heard{}, nil
		},
	}
}

func onMessage(unknown bool) automationstep.WaitForEvent {
	w := automationstep.WaitForEvent{
		TimeoutSeconds: 3600,
		Awaits:         automationstep.AwaitedMessage{Engagement: conditiontree.MessageOpened},
		Arrived:        automationstep.Path{ID: arrivedID},
		TimedOut:       automationstep.Path{ID: timedOut},
	}
	if unknown {
		w.Unknown = &automationstep.Path{ID: unknownID}
	}
	return w
}

func messageFact(h arrival.Heard, err error) func(automationstep.AwaitedMessage) (arrival.Heard, error) {
	return func(automationstep.AwaitedMessage) (arrival.Heard, error) { return h, err }
}

func TestArriveAWaitIsDueItsDelayAfterNowAndReadsNoFact(t *testing.T) {
	st := &automationstep.Step{Payload: automationstep.Wait{Seconds: 90}}

	got, err := arrival.Arrive(st, now, noFacts(t))

	require.NoError(t, err)
	assert.Equal(t, automationstep.WaitsUntil{At: now.Add(90 * time.Second)}, got)
}

func TestArriveAStepThatHoldsNothingDecidesNothingAndReadsNoFact(t *testing.T) {
	st := &automationstep.Step{Payload: automationstep.ApplyTag{}}

	got, err := arrival.Arrive(st, now, noFacts(t))

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestArriveAWaitForAnEventWaitsForItsDeadlineAndReadsNoFact(t *testing.T) {
	st := &automationstep.Step{Payload: automationstep.WaitForEvent{TimeoutSeconds: 60, Awaits: automationstep.AwaitedEvent{}}}

	got, err := arrival.Arrive(st, now, noFacts(t))

	require.NoError(t, err)
	assert.Equal(t, automationstep.WaitsUntil{At: now.Add(time.Minute)}, got)
}

func TestArriveAWaitOnAnOpenGoesDownArrivedWhenTheMessageWasEngaged(t *testing.T) {
	f := noFacts(t)
	f.Message = messageFact(arrival.Heard{Tracked: true, Engaged: true}, nil)
	st := &automationstep.Step{Payload: onMessage(true)}

	got, err := arrival.Arrive(st, now, f)

	require.NoError(t, err)
	assert.Equal(t, automationstep.GoesDown{Path: arrivedID, Deadline: now.Add(time.Hour)}, got)
}

func TestArriveAWaitOnAnOpenGoesDownUnknownWhenTheMessageIsNotTracked(t *testing.T) {
	f := noFacts(t)
	f.Message = messageFact(arrival.Heard{}, nil)
	st := &automationstep.Step{Payload: onMessage(true)}

	got, err := arrival.Arrive(st, now, f)

	require.NoError(t, err)
	assert.Equal(t, automationstep.GoesDown{Path: unknownID, Deadline: now.Add(time.Hour)}, got)
}

func TestArriveAWaitOnAnOpenWaitsForItsDeadlineWhenTheMessageIsTrackedAndUnengaged(t *testing.T) {
	f := noFacts(t)
	f.Message = messageFact(arrival.Heard{Tracked: true}, nil)
	st := &automationstep.Step{Payload: onMessage(true)}

	got, err := arrival.Arrive(st, now, f)

	require.NoError(t, err)
	assert.Equal(t, automationstep.WaitsUntil{At: now.Add(time.Hour)}, got)
}

func TestArriveReturnsTheErrorOfAFactAsItIs(t *testing.T) {
	boom := errors.New("boom")
	f := noFacts(t)
	f.Message = messageFact(arrival.Heard{}, boom)
	f.Contact = func() (automationstep.Contact, error) { return automationstep.Contact{}, boom }

	_, err := arrival.Arrive(&automationstep.Step{Payload: onMessage(true)}, now, f)
	assert.Same(t, boom, err)

	_, err = arrival.Arrive(&automationstep.Step{Payload: automationstep.WaitUntil{}}, now, f)
	assert.Same(t, boom, err)
}

func TestArriveAWaitUntilReadsTheContactAndNotTheMessage(t *testing.T) {
	calls := 0
	f := noFacts(t)
	f.Contact = func() (automationstep.Contact, error) {
		calls++
		return automationstep.Contact{Zone: time.UTC, Workspace: time.UTC}, nil
	}
	st := &automationstep.Step{Payload: automationstep.WaitUntil{Until: automationstep.TimeOfDay{LocalTime: "12:00"}}}

	got, err := arrival.Arrive(st, now, f)

	require.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, automationstep.WaitsUntil{At: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}, got)
}

func TestArriveAWaitUntilWithoutAMomentIsRefusedNamingItsStep(t *testing.T) {
	f := noFacts(t)
	f.Contact = func() (automationstep.Contact, error) { return automationstep.Contact{}, nil }
	st := &automationstep.Step{ID: arrivedID, Payload: automationstep.WaitUntil{}}

	_, err := arrival.Arrive(st, now, f)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "wait until step "+arrivedID.String())
}

func TestReachedPath(t *testing.T) {
	tests := []struct {
		name    string
		w       automationstep.WaitForEvent
		h       arrival.Heard
		want    automationstep.ID
		decided bool
	}{
		{"untracked goes unknown", onMessage(true), arrival.Heard{}, unknownID, true},
		{"untracked without an unknown path times out", onMessage(false), arrival.Heard{}, timedOut, true},
		{"engaged arrives", onMessage(true), arrival.Heard{Tracked: true, Engaged: true}, arrivedID, true},
		{"tracked and unengaged waits on", onMessage(true), arrival.Heard{Tracked: true}, automationstep.ID{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, decided := arrival.ReachedPath(tt.w, tt.h)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.decided, decided)
		})
	}
}

func TestDeadlinePath(t *testing.T) {
	tests := []struct {
		name string
		h    arrival.Heard
		want automationstep.ID
	}{
		{"engaged arrives", arrival.Heard{Tracked: true, Engaged: true}, arrivedID},
		{"engaged wins over withdrawn tracking", arrival.Heard{Engaged: true}, arrivedID},
		{"withdrawn tracking goes unknown", arrival.Heard{}, unknownID},
		{"tracked and unengaged times out", arrival.Heard{Tracked: true}, timedOut},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, arrival.DeadlinePath(onMessage(true), tt.h))
		})
	}
}

func TestTheDueMomentsOfAnArrival(t *testing.T) {
	at := now.Add(time.Hour)
	deadline := now.Add(2 * time.Hour)
	waits := automationstep.WaitsUntil{At: at}
	down := automationstep.GoesDown{Path: arrivedID, Deadline: deadline}
	on := automationstep.GoesOn{Reason: automationstep.WentOnPast}

	assert.Equal(t, &at, arrival.DueAt(waits))
	assert.Nil(t, arrival.DueAt(down))
	assert.Nil(t, arrival.DueAt(on))
	assert.Nil(t, arrival.DueAt(nil))

	assert.Equal(t, &at, arrival.RecordedDue(waits))
	assert.Equal(t, &deadline, arrival.RecordedDue(down))
	assert.Nil(t, arrival.RecordedDue(on))
	assert.Nil(t, arrival.RecordedDue(nil))

	reason := automationstep.WentOnPast
	assert.Equal(t, &reason, arrival.WentOn(on))
	assert.Nil(t, arrival.WentOn(waits))

	assert.Equal(t, &arrivedID, arrival.DecidedPath(down))
	assert.Nil(t, arrival.DecidedPath(on))
}
