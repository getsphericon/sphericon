package contacts

import (
	"context"
	"slices"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// TagChange is what a change of one Tag of many Contacts does with it.
type TagChange string

const (
	TagAdd    TagChange = "add"
	TagRemove TagChange = "remove"
)

// MatchingTagChange is a change of the Tag of the name for every Contact Filter keeps.
type MatchingTagChange struct {
	Filter Filter
	Change TagChange
	Name   string
}

// ChangeTagOfMatching fixes the Contacts in.Filter keeps now, for TagRemove those of them that have the Tag,
// and queues the change for them in jobs of a bounded batch each (ADR 0144). It returns how many
// they are. With none nothing is queued, and no Tag is created for nobody.
func (m *Module) ChangeTagOfMatching(ctx context.Context, s *ent.Scoped, in MatchingTagChange) (int, error) {
	where := in.Filter.Where()
	if in.Change == TagRemove {
		where = append(where, contact.HasTagsWith(tags.Named(in.Name)))
	}
	reached := 0
	err := m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, queue events.Enqueuer) error {
		ids, err := ts.Contact().Query().Where(where...).Order(ent.Asc(contact.FieldID)).IDs(ctx)
		if err != nil || len(ids) == 0 {
			return err
		}
		t, err := m.tags.EnsureIn(ctx, ts, in.Name)
		if err != nil {
			return err
		}
		reached = len(ids)
		var batches []river.JobArgs
		for batch := range slices.Chunk(ids, contactbounds.SelectionMaxItems) {
			batches = append(batches, ChangeContactsTagArgs{WorkspaceID: ts.WorkspaceID(), TagID: t.ID, Change: in.Change, ContactIDs: batch})
		}
		return queue.EnqueueMany(ctx, batches)
	})
	return reached, err
}

// ChangeContactsTagArgs is the job of one batch of ChangeTagOfMatching.
type ChangeContactsTagArgs struct {
	jobkind.Workspace

	TagID      int64     `json:"tag_id"`
	Change     TagChange `json:"change"`
	ContactIDs []int64   `json:"contact_ids"`
}

func (ChangeContactsTagArgs) Kind() string { return "contacts_tag_change" }

// ChangeContactsTag writes one batch in a transaction, so a repeated one changes and records nothing. A
// Contact erased since is passed over (withSelected), and a Tag deleted since ends the batch: it is
// not created again.
func (m *Module) ChangeContactsTag(ctx context.Context, s *ent.Scoped, args ChangeContactsTagArgs) error {
	return m.withSelected(ctx, s, args.ContactIDs, func(ts *ent.Scoped, cs []*ent.Contact) error {
		t, err := ts.Tag().Get(ctx, args.TagID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if args.Change == TagRemove {
			return m.untagLocked(ctx, ts, cs, t)
		}
		return m.tagLocked(ctx, ts, cs, t)
	})
}

// TagCount is a Tag and how many of the Contacts asked about have it.
type TagCount struct {
	Name  string
	Count int
}

// TagCounts returns a page of the Tags the Contacts f keeps have, the most carried first.
func (m *Module) TagCounts(ctx context.Context, s *ent.Scoped, p pagination.Params, f Filter) (pagination.Page[TagCount], error) {
	where := f.Where()
	total, err := s.Tag().Query().Where(tag.HasContactsWith(where...)).Count(ctx)
	if err != nil {
		return pagination.Page[TagCount]{}, err
	}
	var rows []struct {
		TagID int64 `sql:"tag_id"`
		Count int   `sql:"count"`
	}
	err = s.ContactTag().Query().Where(contacttag.HasContactWith(where...)).Modify(func(sel *entsql.Selector) {
		sel.Select(sel.C(contacttag.FieldTagID), entsql.As(entsql.Count("*"), "count")).
			GroupBy(sel.C(contacttag.FieldTagID)).
			OrderBy(entsql.Desc("count"), sel.C(contacttag.FieldTagID)).
			Limit(p.PageSize).Offset(p.Offset())
	}).Scan(ctx, &rows)
	if err != nil {
		return pagination.Page[TagCount]{}, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.TagID)
	}
	named, err := s.Tag().Query().Where(tag.IDIn(ids...)).All(ctx)
	if err != nil {
		return pagination.Page[TagCount]{}, err
	}
	names := lo.SliceToMap(named, func(t *ent.Tag) (int64, string) { return t.ID, t.Name })
	counts := make([]TagCount, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, TagCount{Name: names[row.TagID], Count: row.Count})
	}
	return pagination.NewPage(counts, p, total), nil
}
