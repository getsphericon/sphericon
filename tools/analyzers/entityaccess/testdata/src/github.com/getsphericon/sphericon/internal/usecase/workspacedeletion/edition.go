package workspacedeletion

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
)

func remove[W interface{ Delete() D }, D any](table func(*ent.Scoped) W, pred func(...int64) bool) {}
func eraseEdition(s *ent.Scoped) {
	remove((*ent.Scoped).AuditEntry, auditentry.IDIn)
	_ = s.AuditEntry().Delete()
	_ = s.AuditEntry().Query() // want "reads AuditEntry"
}
