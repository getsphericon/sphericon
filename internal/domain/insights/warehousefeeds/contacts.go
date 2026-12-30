package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// contactRows are the Contacts written within the span, each with the Tags it has now: a change of those
// writes the Contact too.
func contactRows(ctx context.Context, s *ent.Scoped, span analyticsstore.Span) ([]record, error) {
	contacts, err := s.Contact().Query().
		Where(analyticsstore.Within[predicate.Contact](span)).
		Order(ent.Asc(contact.FieldWrittenXid, contact.FieldID)).
		Limit(span.Limit).
		WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldID)) }).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var documents []db.Document
	err = s.Contact().Query().Where(contact.IDIn(lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.ID })...)).
		Modify(db.SelectDocument(contact.FieldCustomFields)).Scan(ctx, &documents)
	if err != nil {
		return nil, err
	}
	// The numbers of the Custom fields go as they are stored, every digit of them.
	fields, err := db.ExactDocuments[map[string]any](documents)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(contacts))
	for i, c := range contacts {
		c.CustomFields = fields[c.ID]
		row, err := rowsOf.Contact(c)
		if err != nil {
			return nil, err
		}
		out[i] = record{
			at:  analyticsstore.Mark{XID: c.WrittenXid, Last: c.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Contact{Contact: row}},
		}
	}
	return out, nil
}

// tagNames are the Tags of the catalogue, a table sent whole (definition.whole).
func tagNames(ctx context.Context, s *ent.Scoped, after int64, limit int, version int64) ([]record, error) {
	tags, err := s.Tag().Query().Where(tag.IDGT(after)).Order(ent.Asc(tag.FieldID)).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(tags))
	for i, t := range tags {
		row := rowsOf.Tag(t)
		row.Version = version
		out[i] = record{
			at:  analyticsstore.Mark{Last: t.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Tag{Tag: row}},
		}
	}
	return out, nil
}
