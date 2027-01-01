package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds/warehouserows"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// contactRows are the Contacts written within the span.
func contactRows(ctx context.Context, s *scoped.Scoped, span analyticsstore.Span) ([]record, error) {
	return contactsOf(ctx, s, s.Contact().Query().
		Where(analyticsstore.Within[predicate.Contact](span)).
		Order(ent.Asc(contact.FieldWrittenXid, contact.FieldID)).
		Limit(span.Limit))
}

// contactsOf are the Contacts of the query, each with the Tags and the Sources it has now: a change of those
// stamps the Contact too.
func contactsOf(ctx context.Context, s *scoped.Scoped, query *ent.ContactQuery) ([]record, error) {
	contacts, err := query.WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldID)) }).WithSources().All(ctx)
	if err != nil {
		return nil, err
	}
	ids := lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.ID })
	// The numbers of the Custom fields go as they are stored, every digit of them.
	fields, err := db.ExactDocuments[map[string]any](ctx, s.Contact().Query().Where(contact.IDIn(ids...)).Modify, contact.FieldCustomFields)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(contacts))
	for i, c := range contacts {
		c.CustomFields = fields[c.ID]
		row, err := rowsOf.Contact(&warehouserows.ContactWithSources{
			Contact: *c, First: contactsources.First(c), Last: contactsources.Last(c),
		})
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
func tagNames(ctx context.Context, s *scoped.Scoped, after int64, limit int, version int64) ([]record, error) {
	tags, err := s.Tag().Query().Where(tag.IDGT(after)).Order(ent.Asc(tag.FieldID)).Limit(limit).All(ctx)
	return wholeOf(tags, err, func(t *ent.Tag) (int64, *v1.WarehouseRow) {
		return t.ID, &v1.WarehouseRow{Row: &v1.WarehouseRow_Tag{Tag: rowsOf.Tag(t, version)}}
	})
}
