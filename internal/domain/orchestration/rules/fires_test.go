package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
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

// Rules start only from what orchestration reacts to: whatever an Event carries, one that fires the
// Rules is one the Automations may react to too.
func TestAnEventThatFiresTheRulesIsReactive(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		p := pageView()
		p.Envelope.Cause.History = rapid.Bool().Draw(rt, "history")
		p.Envelope.CausedBy = rapid.SampledFrom([]string{"", "rule:1"}).Draw(rt, "caused by")
		p.Envelope.SendLocked = rapid.Bool().Draw(rt, "send locked")
		p.Projected = rapid.Bool().Draw(rt, "projected")
		p.Projection.ContactID = rapid.Int64Range(0, 2).Draw(rt, "contact")
		p.Projection.Machine = rapid.Bool().Draw(rt, "machine")
		p.Projection.ReactionSuppressed = rapid.Bool().Draw(rt, "suppressed")
		assert.False(t, rules.Fires(p) && !reactions.Reactive(p))
	})
}

// A customer's Event named like an Instance activity fires no Rule: only an Event the Instance
// recorded does.
func TestACustomersEventNamedLikeAnInstanceActivityFiresNoRule(t *testing.T) {
	action := string(systemevent.InstanceActivityWorkspaceCreated)
	published := func(source string) events.Published {
		return events.Published{
			Envelope:   events.Envelope{WorkspaceID: 1},
			Event:      &events.CollectedEvent{WorkspaceID: 1, Action: action, DedupID: events.DedupKey(source, 1, "k1")},
			Projected:  true,
			Projection: events.Projection{Action: action, ContactID: 7},
		}
	}
	assert.True(t, rules.Fires(published(events.SourceInstance)))
	assert.False(t, rules.Fires(published(events.SourceAPI)))
	assert.False(t, rules.Fires(published(events.SourceCollect)))
}
