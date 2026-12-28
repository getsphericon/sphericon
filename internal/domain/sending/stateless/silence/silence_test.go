package silence_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/silence"
)

var now = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func ago(d time.Duration) time.Time { return now.Add(-d) }

// running is a silence that began long ago and was last heard of and waited for as said.
func running(began, heard, waits time.Duration) silence.Silence {
	return silence.Silence{StartedAt: ago(began), HeardAt: ago(heard), WaitingUntil: ago(waits)}
}

func TestHearSaysWhatASendDoesToASilence(t *testing.T) {
	paused := silence.Hearing{Paused: true, WaitingUntil: now.Add(5 * time.Minute)}
	failed := silence.Hearing{WaitingUntil: now.Add(5 * time.Minute)}
	unreached := silence.Hearing{Unreached: true, WaitingUntil: now.Add(5 * time.Minute)}
	started := silence.Move{Start: true, HeardAt: now, WaitingUntil: now.Add(5 * time.Minute)}
	reported := running(70*time.Minute, 2*time.Minute, 0)
	reported.Reported = true
	for name, tc := range map[string]struct {
		stored  silence.Silence
		hearing silence.Hearing
		want    silence.Move
	}{
		"a pause starts one":                     {silence.Silence{}, paused, started},
		"a pause of a sender that does not wait": {silence.Silence{}, silence.Hearing{Paused: true}, silence.Move{Start: true, HeardAt: now}},
		"a failed call starts none":              {silence.Silence{}, failed, silence.Move{}},
		"an executor out of reach starts none":   {silence.Silence{}, unreached, silence.Move{}},
		"a failed call continues one": {
			running(30*time.Minute, 2*time.Minute, 0), failed,
			silence.Move{HeardAt: now, WaitingUntil: now.Add(5 * time.Minute)},
		},
		"one just written is left as it is": {
			running(30*time.Minute, 30*time.Second, -5*time.Minute), paused, silence.Move{},
		},
		"the time out of reach is left out": {
			running(30*time.Minute, 4*time.Minute, -5*time.Minute), unreached,
			silence.Move{StartedAt: ago(26 * time.Minute), HeardAt: now},
		},
		"a reported one keeps its start": {
			reported, unreached, silence.Move{HeardAt: now, WaitingUntil: now.Add(5 * time.Minute)},
		},
		"a pause after a lapse starts anew": {
			running(24*time.Hour, 23*time.Hour, 23*time.Hour), paused,
			silence.Move{Lapse: true, Start: true, HeardAt: now, WaitingUntil: now.Add(5 * time.Minute)},
		},
		"a failed call after a lapse ends it": {
			running(24*time.Hour, 23*time.Hour, 23*time.Hour), failed, silence.Move{Lapse: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, silence.Hear(tc.stored, tc.hearing, now))
		})
	}
}

func TestASilenceLapsesOnceNothingHasWaitedForIt(t *testing.T) {
	for name, tc := range map[string]struct {
		stored silence.Silence
		want   bool
	}{
		"none":                            {silence.Silence{}, false},
		"a send waits":                    {running(time.Hour, 0, -time.Minute), false},
		"the only send is being tried":    {running(time.Hour, silence.Lapse, silence.Lapse), false},
		"nothing tried again":             {running(time.Hour, 0, silence.Lapse+time.Second), true},
		"nothing ever waited, just begun": {silence.Silence{StartedAt: ago(time.Minute), HeardAt: now}, false},
		"nothing ever waited, long ago":   {silence.Silence{StartedAt: ago(time.Hour), HeardAt: now}, true},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.stored.Lapsed(now))
		})
	}
}

func TestASilenceIsDueAfterAnHourHeardWhileSomethingWaits(t *testing.T) {
	reported := running(time.Hour, 0, 0)
	reported.Reported = true
	for name, tc := range map[string]struct {
		stored silence.Silence
		want   bool
	}{
		"an hour heard":                        {running(time.Hour, 0, 0), true},
		"fifty minutes":                        {running(50*time.Minute, 0, 0), false},
		"an hour ago, heard for fifty minutes": {running(time.Hour, 10*time.Minute, 0), false},
		"waited for just now":                  {running(time.Hour, 0, silence.WaitSlack), true},
		"nothing waits":                        {running(time.Hour, 0, silence.WaitSlack+time.Second), false},
		"already reported":                     {reported, false},
		"none":                                 {silence.Silence{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.stored.Due(now))
		})
	}
}
