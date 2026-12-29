package broadcasts

import (
	"context"
	"fmt"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A Broadcast's content is its Variants (ADR 0152), one until the Split test lifts the contract's
// bound.

// A Broadcast's one Variant holds its first position: no write can break the key.
var _ = db.Declare(
	db.Fault("broadcast_variants_workspace_id_broadcast_id_position", "a Broadcast's one Variant is made once, with it (Create)"),
)

// variantOf is the Variant that "the" content of Broadcast b is read from, the one place a reader of
// it takes it. b is loaded with its Variants (withVariants).
func variantOf(b *ent.Broadcast) (*ent.BroadcastVariant, error) {
	variants, err := b.Edges.VariantsOrErr()
	if err != nil {
		return nil, fmt.Errorf("variants of broadcast %d: %w", b.ID, err)
	}
	if len(variants) != 1 {
		return nil, fmt.Errorf("broadcast %d has %d variants, not one", b.ID, len(variants))
	}
	return variants[0], nil
}

// withVariants loads a Broadcast's Variants with it, in their order. The eager load names the
// Workspace of s: ent filters it by the Broadcast alone, and the table's index starts with the
// Workspace.
func withVariants(s *ent.Scoped, q *ent.BroadcastQuery) *ent.BroadcastQuery {
	return q.WithVariants(func(v *ent.BroadcastVariantQuery) {
		v.Where(broadcastvariant.WorkspaceID(s.WorkspaceID())).Order(ent.Asc(broadcastvariant.FieldPosition))
	})
}

// getWithVariants reads the Broadcast id of the Workspace, archived or not, with its Variants.
func getWithVariants(ctx context.Context, s *ent.Scoped, id int64) (*ent.Broadcast, error) {
	return withVariants(s, s.Broadcast().QueryWithArchived().Where(broadcast.ID(id))).Only(ctx)
}

// variantAt is the request field of the one Variant, the first of `variants`.
const variantAt = fieldname.Variants + "[0]"

// variantField is the request field name of the part name of the one Variant.
func variantField(name string) string {
	return validation.Nested(variantAt, name)
}

// editedVariant is what an edit did to a draft's Variant: the row before and after it.
type editedVariant struct {
	before, after *ent.BroadcastVariant
}

// changed reports whether the edit changed the Variant's content: a save that changes nothing moves
// no revision of the Broadcast (ADR 0119).
func (v editedVariant) changed() bool {
	return len(ent.AuditDiff(auditedContent(v.before), auditedContent(v.after), nil)) > 0
}

// auditedContent is a Variant's content as the Audit entry of a write of it records it.
func auditedContent(v *ent.BroadcastVariant) map[string]any {
	return map[string]any{
		broadcastvariant.FieldSubject:           lo.FromPtr(v.Subject),
		broadcastvariant.FieldPreviewText:       lo.FromPtr(v.PreviewText),
		broadcastvariant.FieldStyle:             v.Style,
		broadcastvariant.FieldFromName:          lo.FromPtr(v.FromName),
		broadcastvariant.FieldBody:              lo.FromPtr(v.Body),
		broadcastvariant.FieldDoc:               v.Doc,
		broadcastvariant.FieldText:              lo.FromPtr(v.Text),
		broadcastvariant.FieldImageURL:          lo.FromPtr(v.ImageURL),
		broadcastvariant.FieldButtons:           v.Buttons,
		broadcastvariant.FieldLinkPreview:       v.LinkPreview,
		broadcastvariant.FieldUnsubscribeButton: lo.FromPtr(v.UnsubscribeButton),
		broadcastvariant.FieldLinkTracking:      v.LinkTracking,
		broadcastvariant.FieldWhatsappContent:   v.WhatsappContent,
	}
}

// contentChange is what a write did to the content of Broadcast b, in the shape of an Audit entry:
// the content lives in rows that are not audited, so it joins the entry of the Broadcast's own write
// (events.Bus.WithinOneEntryTx). A nil before is a create. The action is that of an edit which
// changes no audited field of the Broadcast, and so has no entry to join.
func contentChange(b *ent.Broadcast, before, after *ent.BroadcastVariant) *ent.AuditChange {
	var from map[string]any
	if before != nil {
		from = auditedContent(before)
	}
	return &ent.AuditChange{
		Action:     auditaction.BroadcastUpdate,
		TargetType: broadcast.Label,
		TargetID:   strconv.FormatInt(b.ID, 10),
		TargetName: b.Name,
		Diff:       ent.AuditDiff(from, auditedContent(after), nil),
	}
}
