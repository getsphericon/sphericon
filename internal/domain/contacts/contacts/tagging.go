package contacts

import (
	"context"

	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Contact's Tags are its own (GLOSSARY: a Tag is an attribute of a Contact): applying and
// removing one writes the Contact's row and its join rows, so the change lives here, in the module
// that owns them (ADR 0102); the catalogue of Tags is internal/domain/contacts/tags. The bus opens
// the transaction a change of a Contact's Tags commits in with the System event that records it
// (contact.tagged, contact.untagged). A caller that already holds a transaction of the module's bus
// uses ApplyTagIn and RemoveTagIn instead. A Contact not in the Workspace is ErrNotFound, but a write of
// several Contacts passes it over (withSelected); the Tag name is the catalogue's to check
// (tags.Module.EnsureIn).

// ApplyTag gives the Contact the named Tag in a transaction of its own (ApplyTagIn).
func (m *Module) ApplyTag(ctx context.Context, s *scoped.Scoped, contactID int64, name string) (*ent.Tag, error) {
	var t *ent.Tag
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		t, err = m.ApplyTagIn(ctx, ts, contactID, name)
		return err
	})
	return t, err
}

// RemoveTag takes the named Tag off the Contact in a transaction of its own (RemoveTagIn).
func (m *Module) RemoveTag(ctx context.Context, s *scoped.Scoped, contactID int64, name string) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.RemoveTagIn(ctx, ts, contactID, name)
	})
}

// RemoveTagByID takes the Tag with the id off the Contact in a transaction of its own, as
// RemoveTagIn does by name. A Tag the Workspace does not hold is the catalogue's not-found; one the
// Contact does not have changes and records nothing.
func (m *Module) RemoveTagByID(ctx context.Context, s *scoped.Scoped, contactID, tagID int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		c, err := m.lockTagged(ctx, ts, contactID)
		if err != nil {
			return err
		}
		t, err := m.tags.Get(ctx, ts, tagID)
		if err != nil {
			return err
		}
		return m.untag(ctx, ts, c, t)
	})
}

// ApplyTagToAll gives the named Tag to every Contact of contactIDs (withSelected), creating the Tag on
// first use, and publishes contact.tagged for each that lacked it.
func (m *Module) ApplyTagToAll(ctx context.Context, s *scoped.Scoped, contactIDs []int64, name string) error {
	return m.withSelected(ctx, s, contactIDs, func(ts *scoped.Scoped, cs []*ent.Contact) error {
		t, err := m.tags.EnsureIn(ctx, ts, name)
		if err != nil {
			return err
		}
		return m.tagLocked(ctx, ts, cs, t)
	})
}

// RemoveTagFromAll takes the named Tag off every Contact of contactIDs (withSelected) and publishes
// contact.untagged for each that had it. A Tag that does not exist changes and records nothing.
func (m *Module) RemoveTagFromAll(ctx context.Context, s *scoped.Scoped, contactIDs []int64, name string) error {
	return m.withSelected(ctx, s, contactIDs, func(ts *scoped.Scoped, cs []*ent.Contact) error {
		t, err := ts.Tag().Query().Where(tags.Named(name)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return m.untagLocked(ctx, ts, cs, t)
	})
}

// RestampTaggedIn writes every Contact that has the Tag tagID, inside the transaction s is bound to,
// before the Tag's deletion takes it off them: the delete cascades to the join rows and writes no
// Contact, so a reader that follows the write stamp (ADR 0417) would keep the Tag on them. It locks
// the Tag's row first: a Contact being given the Tag has then either committed, and is written here,
// or waits and is refused by the key. It records no Event and no Audit entry, as the deletion is the
// Tag's.
func (m *Module) RestampTaggedIn(ctx context.Context, s *scoped.Scoped, tagID int64) error {
	// A Tag that is gone locks nothing and no Contact has it: the delete that follows refuses it.
	if _, err := s.Tag().Query().Where(tag.ID(tagID)).ForUpdate().All(ctx); err != nil {
		return err
	}
	return events.Unaudited(s).Contact().Update().Where(contact.HasTagsWith(tag.ID(tagID))).Exec(ctx)
}

// tagLocked gives the Tag to those of the locked Contacts that lack it and publishes contact.tagged for each.
func (m *Module) tagLocked(ctx context.Context, s *scoped.Scoped, cs []*ent.Contact, t *ent.Tag) error {
	_, lacking, err := splitByTag(ctx, s, cs, t.ID)
	if err != nil || len(lacking) == 0 {
		return err
	}
	rows := lo.Map(lacking, func(c *ent.Contact, _ int) *scoped.ContactTagScopedCreate {
		return s.ContactTag().Create().SetContactID(c.ID).SetTagID(t.ID)
	})
	if err := s.ContactTag().CreateBulk(rows...).Exec(ctx); err != nil {
		return err
	}
	return m.recordTagChanges(ctx, s, systemevent.ContactTagged, lacking, t)
}

// untagLocked takes the Tag off those of the locked Contacts that have it and publishes contact.untagged for each.
func (m *Module) untagLocked(ctx context.Context, s *scoped.Scoped, cs []*ent.Contact, t *ent.Tag) error {
	having, _, err := splitByTag(ctx, s, cs, t.ID)
	if err != nil || len(having) == 0 {
		return err
	}
	if _, err := s.ContactTag().Delete().Where(contacttag.ContactIDIn(contactIDsOf(having)...), contacttag.TagID(t.ID)).Exec(ctx); err != nil {
		return err
	}
	return m.recordTagChanges(ctx, s, systemevent.ContactUntagged, having, t)
}

// withSelected runs write over the Contacts of contactIDs in one transaction, their rows locked. A
// Contact no longer in the Workspace is passed over: it may have been erased since the caller listed
// it. When none is left, write is not run, so no Tag is created for nobody.
func (m *Module) withSelected(ctx context.Context, s *scoped.Scoped, contactIDs []int64, write func(ts *scoped.Scoped, cs []*ent.Contact) error) error {
	if err := checkChosen(contactIDs); err != nil {
		return err
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		locked, err := m.locks.LockAll(ctx, ts, contactIDs)
		if err != nil || len(locked) == 0 {
			return err
		}
		return write(ts, lo.Map(locked, func(l contactlock.Locked, _ int) *ent.Contact { return l.Contact() }))
	})
}

// ApplyTagIn gives the Contact the named Tag, creating the Tag on first use (tags.Module.EnsureIn), and
// publishes contact.tagged, inside the transaction s is bound to, which the module's bus opened. It is idempotent:
// applying a Tag the Contact already has changes and records nothing. The Contact is checked before
// anything is written, so a failed apply creates no Tag; the name is the catalogue's to check.
func (m *Module) ApplyTagIn(ctx context.Context, s *scoped.Scoped, contactID int64, name string) (*ent.Tag, error) {
	c, err := m.lockTagged(ctx, s, contactID)
	if err != nil {
		return nil, err
	}
	t, err := m.tags.EnsureIn(ctx, s, name)
	if err != nil {
		return nil, err
	}
	has, err := hasTag(ctx, s, contactID, t.ID)
	if err != nil || has {
		return t, err
	}
	if err := s.ContactTag().Create().SetContactID(contactID).SetTagID(t.ID).Exec(ctx); err != nil {
		return nil, err
	}
	if err := touch(ctx, s, contactID); err != nil {
		return nil, err
	}
	return t, m.publishTagChange(ctx, s, systemevent.ContactTagged, c, t)
}

// RemoveTagIn takes the named Tag off the Contact and publishes contact.untagged, inside the
// transaction s is bound to, which the module's bus opened. It is idempotent: a Tag the Contact does not have (or that
// does not exist) changes and records nothing. The Tag stays in the catalogue.
func (m *Module) RemoveTagIn(ctx context.Context, s *scoped.Scoped, contactID int64, name string) error {
	c, err := m.lockTagged(ctx, s, contactID)
	if err != nil {
		return err
	}
	t, err := s.Tag().Query().Where(tags.Named(name)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return m.untag(ctx, s, c, t)
}

// untag takes the Tag off the locked Contact and publishes contact.untagged, unless the Contact
// does not have it.
func (m *Module) untag(ctx context.Context, s *scoped.Scoped, c *ent.Contact, t *ent.Tag) error {
	has, err := hasTag(ctx, s, c.ID, t.ID)
	if err != nil || !has {
		return err
	}
	if _, err := s.ContactTag().Delete().Where(contacttag.ContactID(c.ID), contacttag.TagID(t.ID)).Exec(ctx); err != nil {
		return err
	}
	if err := touch(ctx, s, c.ID); err != nil {
		return err
	}
	return m.publishTagChange(ctx, s, systemevent.ContactUntagged, c, t)
}

// setTagsIn makes the named Tags the complete set of the Contact c, which the transaction s is bound
// to has locked or created: it applies the missing ones (creating them on first use) and removes the
// rest, each change recorded as ApplyTagIn and RemoveTagIn do. Names are compared as Tags are matched
// (tagname): a name the Contact holds in another case is kept, not removed and applied again, and
// blank and repeated names are dropped, so a form's empty chip changes nothing. The Contact's set is
// read once, so each change is the write of its join row and its event, and the Contact's row is
// written once for the whole set.
func (m *Module) setTagsIn(ctx context.Context, s *scoped.Scoped, c *ent.Contact, names []string) error {
	nonBlank := lo.Filter(names, func(n string, _ int) bool { return tagname.Key(n) != "" })
	return m.changeTags(ctx, s, c, nonBlank, true)
}

// addTagsIn gives the Contact c, which the transaction s is bound to has locked or created, the named
// Tags it lacks, as setTagsIn applies them, and removes none. A blank name is refused, as ApplyTagIn
// refuses it.
func (m *Module) addTagsIn(ctx context.Context, s *scoped.Scoped, c *ent.Contact, names []string) error {
	if len(names) == 0 {
		return nil
	}
	return m.changeTags(ctx, s, c, names, false)
}

// changeTags applies the named Tags the Contact c lacks and, when exclusive, removes the ones it has
// that are not named, as setTagsIn describes. The caller's transaction has locked or created c, so
// the set read here is the one the last change of its Tags committed.
func (m *Module) changeTags(ctx context.Context, s *scoped.Scoped, c *ent.Contact, names []string, exclusive bool) error {
	want := lo.UniqBy(names, tagname.Key)
	have, err := s.Tag().Query().Where(tag.HasContactsWith(contact.ID(c.ID))).All(ctx)
	if err != nil {
		return err
	}
	wanted := lo.SliceToMap(want, func(n string) (string, bool) { return tagname.Key(n), true })
	held := lo.SliceToMap(have, func(t *ent.Tag) (string, bool) { return t.NameKey, true })
	changed := false
	for _, name := range want {
		if held[tagname.Key(name)] {
			continue
		}
		t, err := m.tags.EnsureIn(ctx, s, name)
		if err != nil {
			return err
		}
		if err := s.ContactTag().Create().SetContactID(c.ID).SetTagID(t.ID).Exec(ctx); err != nil {
			return err
		}
		if err := m.publishTagChange(ctx, s, systemevent.ContactTagged, c, t); err != nil {
			return err
		}
		changed = true
	}
	for _, t := range have {
		if !exclusive || wanted[t.NameKey] {
			continue
		}
		if _, err := s.ContactTag().Delete().Where(contacttag.ContactID(c.ID), contacttag.TagID(t.ID)).Exec(ctx); err != nil {
			return err
		}
		if err := m.publishTagChange(ctx, s, systemevent.ContactUntagged, c, t); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return touch(ctx, s, c.ID)
}

// lockTagged locks the Contact's row to the end of the transaction s is bound to (contactlock), so
// two changes of its Tags are ordered and each reads the set the other committed: an apply racing
// another apply of the same Tag records it once. ErrNotFound when the Contact is not
// in the Workspace.
func (m *Module) lockTagged(ctx context.Context, s *scoped.Scoped, contactID int64) (*ent.Contact, error) {
	locked, err := m.locks.Lock(ctx, s, contactID)
	return locked.Contact(), db.NotFoundAs(err, ErrNotFound)
}

// hasTag reports whether the Contact has the Tag.
func hasTag(ctx context.Context, s *scoped.Scoped, contactID, tagID int64) (bool, error) {
	return s.ContactTag().Query().Where(contacttag.ContactID(contactID), contacttag.TagID(tagID)).Exist(ctx)
}

// splitByTag splits the locked Contacts into those that have the Tag and those that lack it.
func splitByTag(ctx context.Context, s *scoped.Scoped, cs []*ent.Contact, tagID int64) (having, lacking []*ent.Contact, err error) {
	rows, err := s.ContactTag().Query().Where(contacttag.ContactIDIn(contactIDsOf(cs)...), contacttag.TagID(tagID)).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	tagged := lo.SliceToMap(rows, func(row *ent.ContactTag) (int64, bool) { return row.ContactID, true })
	having, lacking = lo.FilterReject(cs, func(c *ent.Contact, _ int) bool { return tagged[c.ID] })
	return having, lacking, nil
}

func contactIDsOf(cs []*ent.Contact) []int64 {
	return lo.Map(cs, func(c *ent.Contact, _ int) int64 { return c.ID })
}

// recordTagChanges is touch and publishTagChange of every Contact whose join row with the Tag was
// written, in a few statements.
func (m *Module) recordTagChanges(ctx context.Context, s *scoped.Scoped, action string, cs []*ent.Contact, t *ent.Tag) error {
	if err := events.Unaudited(s).Contact().Update().Where(contact.IDIn(contactIDsOf(cs)...)).Exec(ctx); err != nil {
		return err
	}
	return m.bus.PublishManyIn(ctx, s, lo.Map(cs, func(c *ent.Contact, _ int) events.Publication {
		return events.Publication{Event: tagChange(s, action, c, t)}
	}))
}

// touch moves the Contact's updated_at (TimeMixin's UpdateDefault) in the transaction of the
// change of its join rows.
func touch(ctx context.Context, s *scoped.Scoped, contactID int64) error {
	return events.Unaudited(s).Contact().UpdateOneID(contactID).Exec(ctx)
}

// publishTagChange records the change of the Contact's Tags as the System event action.
func (m *Module) publishTagChange(ctx context.Context, s *scoped.Scoped, action string, c *ent.Contact, t *ent.Tag) error {
	return m.bus.PublishIn(ctx, s, tagChange(s, action, c, t))
}

// tagChange is the System event action of the Contact and the Tag.
func tagChange(s *scoped.Scoped, action string, c *ent.Contact, t *ent.Tag) *contactevents.ContactTagChange {
	return &contactevents.ContactTagChange{
		Action: action, WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Tag: t.Name,
	}
}
