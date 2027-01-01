package mcpserver_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// A birthday written through an Agent connection without mcp:send is send-locked (ADR 0132,
// ADR 0126): its occurrence enrolls no one and is skipped as `send_locked`; written through one with
// mcp:send, it enrolls the Contact.
func TestABirthdayWrittenThroughAnAgentConnectionStartsASendOnlyWithMCPSend(t *testing.T) {
	for name, c := range map[string]struct {
		scopes   []apitokens.Scope
		contacts []int
		skipped  []automationstep.SkipReason
	}{
		"without mcp:send": {scopes: writerScopes, skipped: []automationstep.SkipReason{automationstep.SkipSendLocked}},
		"with mcp:send":    {scopes: withSend, contacts: []int{fixtures.ContactAliceID}},
	} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Date(2027, time.March, 13, 12, 0, 0, 0, time.UTC))
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			ctx := t.Context()
			acme := scoped.New(env.DB, fixtures.AcmeID)
			birthday := int64(fixtures.AutomationBirthdayGreetingID)
			s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, c.scopes...))

			written := call(t, s, "contacts_update", map[string]any{
				"contactId": testhelper.ID(fixtures.ContactAliceID), "ifMatch": testhelper.ETag(1), "birthday": "1990-03-14",
			})
			require.False(t, written.IsError, written.Text)
			clock.Set(time.Date(2027, time.March, 14, 10, 5, 0, 0, time.UTC))
			// test writes: the occurrence decision is the clock-driven step whose enrollments the test checks
			require.NoError(t, testhelper.Module[*automations.StepExecution](env).DecideOccurrences(ctx, acme, birthday))
			enrollments, err := env.Unscoped.AutomationRun.Query().
				Where(automationrun.AutomationID(birthday), automationrun.ContactID(fixtures.ContactAliceID), automationrun.Occurrence(2027)).Select(automationrun.FieldContactID).Ints(ctx)
			require.NoError(t, err)
			skipped, err := env.Unscoped.AutomationSkippedEntry.Query().
				Where(automationskippedentry.AutomationID(birthday), automationskippedentry.ContactID(fixtures.ContactAliceID)).
				Select(automationskippedentry.FieldReason).Strings(ctx)
			require.NoError(t, err)

			assert.ElementsMatch(t, c.contacts, enrollments)
			assert.ElementsMatch(t, lo.Map(c.skipped, func(r automationstep.SkipReason, _ int) string { return string(r) }), skipped)
		})
	}
}
