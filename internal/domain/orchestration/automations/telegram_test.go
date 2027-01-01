package automations_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/telegramrenderbounds"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// The Telegram step's checks (ADR 0081): what Publish refuses and which `telegram.` Events may
// start, end or complete an Automation.

func telegramVia(id *int64, text string) automationstep.Telegram {
	return automationstep.Telegram{IntegrationID: id, Text: text}
}

// Nobot has a Telegram bot and no default one; AutomationNobotWinBack is its draft.
func TestPublishIsRefusedForATelegramStepThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.NobotID)
	m := testhelper.Module[*automations.Module](env)
	email := int64(fixtures.IntegrationNobotDefaultID)
	cases := map[string]*int64{
		"no default Telegram Integration":   nil,
		"an Integration of another Channel": &email,
	}
	for name, integration := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := m.Update(t.Context(), s, fixtures.AutomationNobotWinBackID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationNobotWinBackID)),
				Steps: steps(telegramVia(integration, "Hi")),
			})
			require.NoError(t, err, "a draft may name it")

			_, err = m.Publish(t.Context(), s, fixtures.AutomationNobotWinBackID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationNobotWinBackID))

			require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
		})
	}
}

func TestPublishIsRefusedForATextOverTheLimitAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(telegramVia(nil, strings.Repeat("a", 4097))),
	})
	require.NoError(t, err, "saving warns, it does not refuse")

	_, err = m.Publish(t.Context(), s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID))

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	assert.Contains(t, err.Error(), "4097")
}

func TestATelegramStepNeedsATextThatRenders(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(telegramVia(nil, "{% if %}")),
	})

	require.ErrorIs(t, err, automations.ErrInvalidStep)
}

// A blank Telegram step is a draft in progress: it saves, and Publish refuses it.
func TestABlankTelegramStepIsRefusedAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(telegramVia(nil, "  ")),
	})
	require.NoError(t, err, "saving a blank text does not refuse")

	_, err = m.Publish(t.Context(), s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID))

	require.ErrorIs(t, err, automations.ErrInvalidStep)
}

func TestTelegramEventsStartExitAndCompleteButMessageSentDoesNot(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	goal := systemevent.TelegramReceived

	// test writes: the Create under test: it accepts telegram.bound as a Trigger, telegram.unsubscribed as an exit and telegram.received as a goal
	created, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Bound", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.TelegramBound}}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.TelegramUnsubscribed}}, GoalEvent: &eventmatcher.Matcher{Action: goal},
	})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)

	// test writes: the Create under test: it refuses message.sent as a Trigger
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Sent", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.MessageSent}}, ExitEvents: []eventmatcher.Matcher{}})
	require.ErrorIs(t, err, automations.ErrInvalidTrigger)
	// test writes: the Create under test: it refuses message.sent as an exit
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Exit", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.TelegramBound}}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.MessageSent}}})
	require.ErrorIs(t, err, automations.ErrInvalidExitEvent)
	sent := systemevent.MessageSent
	// test writes: the Create under test: it refuses message.sent as a goal
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Goal", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.TelegramBound}}, ExitEvents: []eventmatcher.Matcher{}, GoalEvent: &eventmatcher.Matcher{Action: sent}})
	require.ErrorIs(t, err, automations.ErrInvalidGoalEvent)
}

// telegram.unbound is a record (ADR 0301): a chat Telegram no longer reaches, found by a send, or
// a chat that proved to be another Contact's, is no decision of the person, so no Automation
// starts, exits, completes or wakes on it.
func TestTelegramUnboundStartsExitsCompletesAndWakesNoAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	unbound := eventmatcher.Matcher{Action: systemevent.TelegramUnbound}
	bound := automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.TelegramBound}}

	// test writes: the Create under test: it refuses telegram.unbound as a Trigger
	_, err := m.Create(t.Context(), s, automations.CreateInput{Name: "Start", Trigger: automations.EventTrigger{Matcher: unbound}, ExitEvents: []eventmatcher.Matcher{}})
	require.ErrorIs(t, err, automations.ErrInvalidTrigger)
	// test writes: the Create under test: it refuses telegram.unbound as an exit
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Exit", Trigger: bound, ExitEvents: []eventmatcher.Matcher{unbound}})
	require.ErrorIs(t, err, automations.ErrInvalidExitEvent)
	// test writes: the Create under test: it refuses telegram.unbound as a goal
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Goal", Trigger: bound, ExitEvents: []eventmatcher.Matcher{}, GoalEvent: &unbound})
	require.ErrorIs(t, err, automations.ErrInvalidGoalEvent)

	err = saveVersion(t, env, automationstep.Root(awaiting(eventmatcher.Matcher{Action: "paid"}, unbound)))

	fields := refusedFields(t, err)
	assert.Contains(t, fields, "steps.steps[0].awaits.matchers[1].selection.action", "a wait for telegram.unbound is refused")
}

func TestPublishIsRefusedForACaptionOverTheLimitAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	step := telegramVia(nil, strings.Repeat("a", 1025))
	step.ImageURL = "https://cdn.example.com/a.png"
	caption := automationstep.Root(automationstep.Step{ID: automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b03"), Payload: step})
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)), Steps: &caption})
	require.NoError(t, err, "saving warns, it does not refuse")

	_, err = m.Publish(t.Context(), s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID))

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	assert.Contains(t, err.Error(), "1025")
	assert.Contains(t, err.Error(), "step 5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b03 (telegram)", "the refusal names the Step by its id and kind")
}

func TestATelegramStepRefusesABadImageAndBadButtons(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	cases := map[string]func(*automationstep.Telegram){
		"an http image": func(st *automationstep.Telegram) { st.ImageURL = "http://cdn.example.com/a.png" },
		"a blank label": func(st *automationstep.Telegram) {
			st.Buttons = []telegram.Button{{Label: "", URL: "https://x.test"}}
		},
		"a relative link": func(st *automationstep.Telegram) { st.Buttons = []telegram.Button{{Label: "a", URL: "/x"}} },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			step := telegramVia(nil, "Hi")
			edit(&step)
			_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)), Steps: steps(step)})
			require.ErrorIs(t, err, automations.ErrInvalidStep)
		})
	}
}

// Buttons over the contract's bound and an unsubscribe label over its own are the kernel's bound
// refusals, reported against the field of the Step that holds them.
func TestATelegramStepRefusesItsBoundsAtTheirFields(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	cases := map[string]struct {
		edit  func(*automationstep.Telegram)
		bound error
		field string
	}{
		"nine buttons": {
			func(st *automationstep.Telegram) {
				st.Buttons = make([]telegram.Button, telegramrenderbounds.TelegramButtonsMaxItems+1)
			},
			validation.ErrTooMany, "steps.steps[0].buttons",
		},
		"a long unsubscribe label": {
			func(st *automationstep.Telegram) {
				st.UnsubscribeButton = strings.Repeat("x", telegramrenderbounds.TelegramUnsubscribeButtonMaxLength+1)
			},
			validation.ErrTooLong, "steps.steps[0].unsubscribeButton",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			step := telegramVia(nil, "Hi")
			c.edit(&step)
			_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)), Steps: steps(step)})
			require.ErrorIs(t, err, c.bound)
			refused, ok := errors.AsType[*validation.RefusalError](err)
			require.True(t, ok)
			assert.Equal(t, c.field, refused.Field())
		})
	}
}
