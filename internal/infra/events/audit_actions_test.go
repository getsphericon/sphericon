package events_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The core's auditaction.Actions is exactly what the server records in a Workspace's Audit log:
// every explicit action, and the actions of every audited entity (its create, update and delete,
// and the other verbs of its kind), which the scoped client records on its own. A new action, on
// either side, fails here until the other side has it too; each surface's contract is then held to
// the set by its converter, at generation.
func TestAuditActionsAreWhatTheServerRecords(t *testing.T) {
	recorded := slices.Concat(events.ExplicitAuditActions, lo.FlatMap(scoped.ScopedEntities(), func(e *scoped.ScopedEntity, _ int) []auditaction.Action {
		return e.AuditActions
	}))

	assert.ElementsMatch(t, recorded, auditaction.Actions)
}
