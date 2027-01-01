package broadcasts

import (
	"context"
	"fmt"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A Broadcast's content is its Variants (ADR 0152): one, or up to eight for a Split test.

// A Variant holds its own position, the one after the last: no write can break the key.
var _ = db.Declare(
	db.Fault("broadcast_variants_workspace_id_broadcast_id_position", "a Variant takes the position after the last, under the Broadcast's row lock"),
)

// variantsOf are the Variants of Broadcast b in their order, the one place a reader of its content
// takes them. b is loaded with them (withVariants).
func variantsOf(b *ent.Broadcast) ([]*ent.BroadcastVariant, error) {
	variants, err := b.Edges.VariantsOrErr()
	if err != nil {
		return nil, fmt.Errorf("variants of broadcast %d: %w", b.ID, err)
	}
	if len(variants) == 0 {
		return nil, fmt.Errorf("broadcast %d has no variant", b.ID)
	}
	return variants, nil
}

// firstVariant is the Variant that stands for Broadcast b where one content is asked for: what its
// Send route is checked with and what its Test send sends.
func firstVariant(b *ent.Broadcast) (*ent.BroadcastVariant, error) {
	variants, err := variantsOf(b)
	if err != nil {
		return nil, err
	}
	return variants[0], nil
}

// withVariants loads a Broadcast's Variants with it, in their order. The eager load names the
// Workspace of s: ent filters it by the Broadcast alone, and the table's index starts with the
// Workspace.
func withVariants(s *scoped.Scoped, q *ent.BroadcastQuery) *ent.BroadcastQuery {
	return q.WithVariants(func(v *ent.BroadcastVariantQuery) {
		v.Where(broadcastvariant.WorkspaceID(s.WorkspaceID())).Order(ent.Asc(broadcastvariant.FieldPosition))
	})
}

// getWithVariants reads the Broadcast id of the Workspace, archived or not, with its Variants.
func getWithVariants(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	return withVariants(s, s.Broadcast().QueryWithArchived().Where(broadcast.ID(id))).Only(ctx)
}

// variantAt is the request field of the first of `variants`.
const variantAt = fieldname.Variants + "[0]"

// variantAtIndex is the request field of the Variant at index i of `variants`.
func variantAtIndex(i int) string {
	return fieldname.Variants + "[" + strconv.Itoa(i) + "]"
}

// variantField is the request field name of the part name of the first Variant.
func variantField(name string) string {
	return validation.Nested(variantAt, name)
}

// editedVariants is what an edit did to a draft's Variants: their rows before and after it.
type editedVariants struct {
	before, after []*ent.BroadcastVariant
}

// diff is what the edit changed, in the shape of an Audit entry: a Broadcast of one Variant records
// its fields, a Split test each Variant's content.
func (v editedVariants) diff() map[string]any {
	switch {
	case v.before == nil && len(v.after) == 1:
		return scoped.AuditDiff(nil, auditedContent(v.after[0]), nil)
	case len(v.before) == 1 && len(v.after) == 1:
		return scoped.AuditDiff(auditedContent(v.before[0]), auditedContent(v.after[0]), nil)
	}
	all := func(rows []*ent.BroadcastVariant) map[string]any {
		if rows == nil {
			return nil
		}
		return map[string]any{auditVariants: lo.Map(rows, func(r *ent.BroadcastVariant, _ int) map[string]any { return auditedContent(r) })}
	}
	return scoped.AuditDiff(all(v.before), all(v.after), nil)
}

// changed reports whether the edit changed the content: a save that changes nothing moves no
// revision of the Broadcast (ADR 0119).
func (v editedVariants) changed() bool { return len(v.diff()) > 0 }

// auditVariants is the key of the Variants in the Audit entry of a write of a Split test.
const auditVariants = "variants"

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
func contentChange(b *ent.Broadcast, edited editedVariants) *scoped.AuditChange {
	return &scoped.AuditChange{
		Action:     auditaction.BroadcastUpdate,
		TargetType: broadcast.Label,
		TargetID:   strconv.FormatInt(b.ID, 10),
		TargetName: b.Name,
		Diff:       edited.diff(),
	}
}
