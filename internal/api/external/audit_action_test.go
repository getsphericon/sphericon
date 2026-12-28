package external_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The contract's AuditAction is exactly what the server records in a Workspace's Audit log: every
// explicit action, and the actions of every audited entity (its create, update and delete, and its
// discard and restore when it is archived). A new action, on either side, fails here until the
// other side has it too, so no entry reaches a reader whose client does not know its action.
func TestExternalContractDeclaresEveryActionTheAuditLogRecords(t *testing.T) {
	recorded := slices.Concat(events.ExplicitAuditActions, lo.FlatMap(ent.ScopedEntities(), func(e *ent.ScopedEntity, _ int) []string {
		return e.AuditActions
	}))

	declared := lo.Map(externalapi.AuditAction("").AllValues(), func(a externalapi.AuditAction, _ int) string { return string(a) })

	assert.ElementsMatch(t, recorded, declared)
}
