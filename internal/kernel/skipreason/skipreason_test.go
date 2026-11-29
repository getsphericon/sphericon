package skipreason_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/automationfigure"
	"github.com/getsphericon/sphericon/ent/broadcastfigure"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// The frozen figures of a Broadcast and the pruned ones of an Automation's step keep a count per
// reason (ADR 0143, ADR 0178): every reason of the closed list has its column in both, so a reason
// added without one fails here, and the switches that map onto them fail the lint (closedenum).
func TestEveryReasonHasItsColumnInTheFigures(t *testing.T) {
	columns := lo.Map(skipreason.All(), func(r skipreason.Reason, _ int) string { return "skipped_" + string(r) })

	assert.Subset(t, broadcastfigure.Columns, columns)
	assert.Subset(t, automationfigure.Columns, columns)
}
