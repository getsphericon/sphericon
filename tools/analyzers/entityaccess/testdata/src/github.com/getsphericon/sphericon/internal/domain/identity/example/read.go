package example

import (
	"context"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/workspace"
)

// Received entity values may appear in signatures. These reads reach into a higher context.
func reads(ctx context.Context, s *ent.Scoped, c *ent.Client, ws *ent.WorkspaceQuery, _ *ent.Tag) {
	_ = c.Tag               // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = s.Tag               // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = s.Tag().Query()     // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = s.Tag().Get(ctx, 1) // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = ws.QueryTags()      // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = ws.WithTags()       // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_ = tag.Table           // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	tag.ByName()            // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	var _ *ent.TagSelect    // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	var _ *ent.TagGroupBy   // want "internal/domain/identity/example reads Tag, a table internal/domain/contacts/tags owns"
	_, _ = s.Workspace(ctx)
}

func workspaceEdges() {
	workspace.HasAuditEntries()          // want "reads AuditEntry"
	workspace.HasAuditEntriesWith()      // want "reads AuditEntry"
	workspace.ByAuditEntriesCount()      // want "reads AuditEntry"
	workspace.ByAuditEntries()           // want "reads AuditEntry"
	workspace.HasDefaultAuditEntry()     // Presence of a source-owned FK reads only Workspace.
	workspace.ByDefaultAuditEntryField() // want "reads AuditEntry"
}
