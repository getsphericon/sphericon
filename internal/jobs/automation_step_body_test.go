package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// An email step's message, sent by the job, carries the body its save rendered from its content
// (ADR 0218): the document in the step's style, the Liquid in it bound for the Contact, and the
// preview text as the hidden preheader of the HTML, which the text part leaves out.
func TestAnAutomationEmailStepSendsItsRenderedBodyWithItsPreheader(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	doc := `[{"type":"heading","props":{"level":1},"content":[{"type":"text","text":"Welcome, ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},
		{"type":"paragraph","content":[{"type":"text","text":"Your first lesson is ready.","styles":{}}]}]`
	// test writes: the Automation's save renders the step's body from its content, which is the operation under test.
	created, err := m.Create(ctx, s, automations.CreateInput{
		PublicName: new("Welcome messages"),
		Name:       "Preheaded", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "preheaded.signup"}},
		Steps: new(automationstep.Root(automationstep.New(automationstep.Email{
			Subject: "Hi", PreviewText: "Inside: a gift for {{ first_name }}", Doc: json.RawMessage(doc),
		}))),
	})
	require.NoError(t, err)
	// test writes: the publish arms the Automation the test's own Create made, so the signup Event enrolls it; the test asserts the body that Create rendered, not the Publish
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))
	require.NoError(t, err)
	in := automations.OnEventInput{ContactID: fixtures.ContactAliceID, Event: automations.Event{Action: "preheaded.signup", OccurredAt: time.Now()}}
	// test writes: record the Event whose matching Enrollment the test exercises.
	in = testhelper.PublishedAutomationOccurrence(t.Context(), t, env, s.WorkspaceID(), in)
	// test writes: the signup Event enrolling Alice is the entry the test follows: the sent message must carry the body the save rendered
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, s, in))

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	require.Equal(t, []string{fixtures.ContactAliceEmail}, fs.recipients())
	sent := fs.sent()[0]
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Contains(t, sent.HTML, "Welcome, "+*alice.FirstName+"</h1>")
	assert.Contains(t, sent.HTML, "Inside: a gift for "+*alice.FirstName, "the preview text is the preheader")
	assert.Contains(t, sent.HTML, "color:#202124", "the step's style is the Brand kit's it was saved with")
	assert.Contains(t, sent.Text, "Your first lesson is ready.")
	assert.NotContains(t, sent.Text, "Inside: a gift", "the text part leaves the preheader out")
}
