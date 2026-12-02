package skipreason_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/automationfigureskip"
	"github.com/getsphericon/sphericon/ent/broadcastfigureskip"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// The frozen figures of a Broadcast and the pruned ones of an Automation's step keep their skipped
// by reason in rows of their own (ADR 0143, ADR 0178): every reason of the closed list is a value
// both rows take, so a reason the schema does not admit fails here.
func TestEveryReasonIsAReasonOfTheFigureSkips(t *testing.T) {
	for _, r := range skipreason.All() {
		assert.NoError(t, broadcastfigureskip.ReasonValidator(r), r)
		assert.NoError(t, automationfigureskip.ReasonValidator(r), r)
	}
}
