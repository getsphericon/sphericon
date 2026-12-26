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
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// QueueTags isolates the batches of a bulk application or removal of a Tag: one of a large Workspace
// queues thousands at once, which must not hold up the default queue.
const QueueTags = "contact_tags"

// tagBatchAttempts is how many times a batch is tried: within minutes, since the Tag takes no other
// bulk change until its batches have ended.
const tagBatchAttempts = 5

// ErrTagChangeActive means a bulk application or removal of the same Tag is under way. A second one would
// be mixed with the batches of the first that are still to run.
var ErrTagChangeActive = validation.Conflict("contacts: a bulk change of the tag is under way", i18n.ErrorsContactTagChangeActive)

// TagMatching gives the named Tag, created on first use, to the Contacts f keeps now, in the background,
// and returns how many they are. With none nothing is queued and no Tag is created.
func (m *Module) TagMatching(ctx context.Context, s *ent.Scoped, f Filter, name string) (int, error) {
	return m.queueTagBatches(ctx, s, f.Where(), func(ts *ent.Scoped) (TagBatchArgs, error) {
		t, err := m.tags.EnsureIn(ctx, ts, name)
		if err != nil {
			return TagBatchArgs{}, err
		}
		return TagBatchArgs{TagID: t.ID}, nil
	})
}

// UntagMatching takes the named Tag off those of the Contacts f keeps now that have it, in the background,
// and returns how many they are.
func (m *Module) UntagMatching(ctx context.Context, s *ent.Scoped, f Filter, name string) (int, error) {
	t, err := s.Tag().Query().Where(tags.Named(name)).Only(ctx)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	having := append(f.Where(), contact.HasTagsWith(tag.ID(t.ID)))
	return m.queueTagBatches(ctx, s, having, func(*ent.Scoped) (TagBatchArgs, error) {
		return TagBatchArgs{TagID: t.ID, Remove: true}, nil
	})
}

// queueTagBatches fixes the Contacts where keeps and queues the change of begin for them, a bounded
// batch a job (ADR 0144). The Workspace lock orders two starts for one Tag, so the second sees the
// batches of the first.
func (m *Module) queueTagBatches(ctx context.Context, s *ent.Scoped, where []predicate.Contact, begin func(ts *ent.Scoped) (TagBatchArgs, error)) (int, error) {
	reached := 0
	err := m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(locked *ent.WorkspaceLocked, _ events.Publisher, queue events.Enqueuer) error {
		ts := locked.Scope()
		ids, err := ts.Contact().Query().Where(where...).Order(ent.Asc(contact.FieldID)).IDs(ctx)
		if err != nil || len(ids) == 0 {
			return err
		}
		change, err := begin(ts)
		if err != nil {
			return err
		}
		active, err := queue.Unfinished(ctx, change.Kind(), map[string]any{jobkind.WorkspaceArg: ts.WorkspaceID(), tagBatchTagArg: change.TagID})
		if err != nil {
			return err
		}
		if active {
			return ErrTagChangeActive
		}
		reached = len(ids)
		change.WorkspaceID = ts.WorkspaceID()
		var batches []river.JobArgs
		for batch := range slices.Chunk(ids, contactbounds.SelectionMaxItems) {
			change.ContactIDs = batch
			batches = append(batches, change)
		}
		return queue.EnqueueMany(ctx, batches)
	})
	return reached, err
}

// tagBatchTagArg is the args field that names a batch's Tag.
const tagBatchTagArg = "tag_id"

// TagBatchArgs is the job of one batch of TagMatching or, with Remove, of UntagMatching.
type TagBatchArgs struct {
	jobkind.Workspace

	TagID      int64   `json:"tag_id"`
	Remove     bool    `json:"remove"`
	ContactIDs []int64 `json:"contact_ids"`
}

func (TagBatchArgs) Kind() string { return "contacts_tag_batch" }

func (TagBatchArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueTags, MaxAttempts: tagBatchAttempts}
}

// RunTagBatch writes one batch in a transaction, so a repeated one changes and records nothing. A
// Contact erased since is passed over (withSelected), and a Tag deleted since ends the batch: it is
// not created again.
func (m *Module) RunTagBatch(ctx context.Context, s *ent.Scoped, args TagBatchArgs) error {
	return m.withSelected(ctx, s, args.ContactIDs, func(ts *ent.Scoped, cs []*ent.Contact) error {
		t, err := ts.Tag().Get(ctx, args.TagID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if args.Remove {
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
