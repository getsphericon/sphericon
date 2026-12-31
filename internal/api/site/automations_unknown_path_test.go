package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	openedOnceCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":1}]}`
	vipTagCondition     = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`
	ownMessageCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"group","combinator":"and","not":true,"entries":[{"kind":"stepMessage","step":"5a0f6d2e-8b1c-4e3a-9f7d-000000000002","engagement":"opened"}]}]}`
	orderCondition      = `{"kind":"group","combinator":"and","entries":[{"kind":"property","of":{"kind":"trigger"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}]}`
)

// A Branch needs an unknown path when one of its Conditions counts an open or a click (ADR 0123,
// ADR 0124) or tests the Enrollment's own message (ADR 0122), which can be unknown too: the server
// answers it for the Conditions being edited, as Publish decides it.
func TestSiteAutomationsUnknownPathCheck(t *testing.T) {
	for name, tc := range map[string]struct {
		condition string
		needed    bool
	}{
		"a counted open":                  {openedOnceCondition, true},
		"a test of the message it sent":   {ownMessageCondition, true},
		"a test of the Trigger's own key": {orderCondition, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateUnknownPathCheckParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := &siteapi.BranchUnknownPathInput{Conditions: []siteapi.BranchConditionInput{
				testhelper.ConditionInput[siteapi.BranchConditionInput](t, vipTagCondition),
				testhelper.ConditionInput[siteapi.BranchConditionInput](t, tc.condition),
			}}

			check, err := john.SiteAutomationsCreateUnknownPathCheck(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.needed, check.Needed)
		})
	}
}
