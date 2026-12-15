package broadcasts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The Broadcast's hold reason column takes exactly the reasons Outbound send holds a send for: the
// Workspace-level ones of the holds package and the source-level ones of Outbound send.
func TestTheBroadcastHoldReasonIsEveryReasonASendIsHeldFor(t *testing.T) {
	for _, reason := range holdreason.Reason("").Values() {
		assert.NoError(t, broadcast.HoldReasonValidator(holdreason.Reason(reason)), reason)
	}
}

func TestABroadcastHoldReasonOutsideTheDeclaredOnesIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the write is under test: the schema refuses a hold reason outside the declared ones.
	err := env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSendingID).SetHoldReason("kept").Exec(t.Context())

	require.Error(t, err)
	assert.True(t, ent.IsValidationError(err), "got %v", err)
}
