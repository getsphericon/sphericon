package emailblocksrender_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// Whoever writes a document starts from the example.
func TestTheExamplePassesTheCheck(t *testing.T) {
	example := emailblocksrender.Describe().Example

	err := emailblocksrender.Check(example, style)

	require.NoError(t, err)
}
