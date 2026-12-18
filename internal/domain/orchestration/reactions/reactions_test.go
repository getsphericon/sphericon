package reactions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// live is a page view a person made, recorded on a Contact: the Event every reaction may react to.
func live() events.Published {
	return events.Published{
		Projected:  true,
		Projection: events.Projection{Action: "page_view", ContactID: 7},
	}
}

func TestALivePersonsEventOfAContactIsReactive(t *testing.T) {
	assert.True(t, reactions.Reactive(live()))
}

func TestAnEventNothingReactsTo(t *testing.T) {
	cases := map[string]func(p *events.Published){
		"history enrolls nobody (a Backfill, an import's)": func(p *events.Published) { p.Envelope.Cause.History = true },
		"an Audit entry has no projection":                 func(p *events.Published) { p.Projected = false },
		"an Event without a Contact":                       func(p *events.Published) { p.Projection.ContactID = 0 },
		"a scanner's open or click (ADR 0053)":             func(p *events.Published) { p.Projection.Machine = true },
		"an Event whose reaction is suppressed":            func(p *events.Published) { p.Projection.ReactionSuppressed = true },
		"a failed Enrollment (ADR 0301)":                   func(p *events.Published) { p.Projection.Action = systemevent.AutomationFailed },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			p := live()
			change(&p)
			assert.False(t, reactions.Reactive(p))
		})
	}
}
