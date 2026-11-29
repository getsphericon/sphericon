package tagdeletion

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/tag"
)

var _ auditentry.OrderOption
var _ auditentry.ActorKind // want "internal/usecase/tagdeletion reads AuditEntry, a table ee/domain/insights/auditentries owns"
const _ = auditentry.Table // want "reads AuditEntry"
func read(s *ent.Scoped)   { _ = s.AuditEntry().Query() } // want "reads AuditEntry"
const _ = tag.Table
