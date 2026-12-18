package emailblocksrender_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// An agent starts from the example: it passes the check the save runs.
func TestTheAgentsExamplePassesTheCheck(t *testing.T) {
	example := emailblocksrender.AgentSchema().Example

	err := emailblocksrender.Check(example, style)

	require.NoError(t, err)
}

// The rules in words name what the JSON Schema cannot: the addresses' schemes and the limits.
func TestTheAgentsRulesNameTheSchemesAndTheLimits(t *testing.T) {
	rules := emailblocksrender.AgentSchema().Rules

	joined := strings.Join(rules, "\n")
	for _, want := range []string{"https:", "mailto:", "tel:", "{{ cta_url }}", "3000", "24 levels", "Brand kit"} {
		assert.Contains(t, joined, want)
	}
}
