package emailblocksrender_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// An agent starts from the example: it passes the check the save runs.
func TestTheAgentsExamplePassesTheCheck(t *testing.T) {
	example := emailblocksrender.AgentSchema().Example

	err := emailblocksrender.Check(example, style)

	require.NoError(t, err)
}
