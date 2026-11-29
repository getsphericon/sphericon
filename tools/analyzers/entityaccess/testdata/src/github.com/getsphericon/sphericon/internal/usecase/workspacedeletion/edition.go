package workspacedeletion

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
)

func stepOf[W interface{ Delete() D }, D any](table func(*ent.Scoped) W, pred func(...int64) bool) {}
func eraseEdition(s *ent.Scoped) {
	stepOf((*ent.Scoped).AuditEntry, auditentry.IDIn)
	_ = s.AuditEntry().Delete().Where(auditentry.IDIn(1))
	_ = s.AuditEntry().Query() // want "reads AuditEntry"
}

func unrelated[W interface{ Delete() D }, D any](table func(*ent.Scoped) W, query any) {}

func keep[D any](d D, other any) D { return d }

func choose(query any) func(...int64) bool { return nil }

func otherReads(s *ent.Scoped) {
	_ = keep(s.AuditEntry().Delete(), s.AuditEntry().Query())        // want "reads AuditEntry"
	unrelated((*ent.Scoped).AuditEntry, s.AuditEntry().Query())      // want "reads AuditEntry"
	stepOf((*ent.Scoped).AuditEntry, choose(s.AuditEntry().Query())) // want "reads AuditEntry"
	stepOf((*ent.Scoped).AuditEntry, choose(nil))                    // want "reads AuditEntry"
}
