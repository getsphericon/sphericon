package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// pageView is a page view a person made, recorded on a Contact: an Event that fires the Rules.
func pageView() events.Published {
	return events.Published{
		Projected:  true,
		Projection: events.Projection{Action: "page_view", ContactID: 7},
	}
}

func TestALivePersonsEventFiresTheRules(t *testing.T) {
	assert.True(t, rules.Fires(pageView()))
}

func TestAnEventThatFiresNoRule(t *testing.T) {
	cases := map[string]func(p *events.Published){
		"one no reaction takes (history)":                  func(p *events.Published) { p.Envelope.Cause.History = true },
		"one a Rule's Action published: Rules never chain": func(p *events.Published) { p.Envelope.CausedBy = "rule:1" },
		"one a send-locked Agent connection published":     func(p *events.Published) { p.Envelope.SendLocked = true },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			p := pageView()
			change(&p)
			assert.False(t, rules.Fires(p))
		})
	}
}
