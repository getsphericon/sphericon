package contacts

import (
	"context"

	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Contact's Tags are its own (GLOSSARY: a Tag is an attribute of a Contact): applying and
// removing one writes the Contact's row and its join rows, so the change lives here, in the module
// that owns them (ADR 0102); the catalogue of Tags is internal/domain/contacts/tags. The bus opens
// the transaction a change of a Contact's Tags commits in with the System event that records it
// (contact.tagged, contact.untagged). A caller that already holds a transaction of the module's bus
// uses ApplyTagIn, RemoveTagIn and SetTagsIn instead. A Contact not in the Workspace is ErrNotFound; the Tag name is
// the catalogue's to check (tags.Module.EnsureIn).

// ApplyTag gives the Contact the named Tag in a transaction of its own (ApplyTagIn).
func (m *Module) ApplyTag(ctx context.Context, s *ent.Scoped, contactID int64, name string) (*ent.Tag, error) {
	var t *ent.Tag
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		t, err = m.ApplyTagIn(ctx, ts, contactID, name)
		return err
	})
	return t, err
}

// RemoveTag takes the named Tag off the Contact in a transaction of its own (RemoveTagIn).
func (m *Module) RemoveTag(ctx context.Context, s *ent.Scoped, contactID int64, name string) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.RemoveTagIn(ctx, ts, contactID, name)
	})
}

// RemoveTagByID takes the Tag with the id off the Contact in a transaction of its own, as
// RemoveTagIn does by name. A Tag the Workspace does not hold is the catalogue's not-found; one the
// Contact does not have changes and records nothing.
func (m *Module) RemoveTagByID(ctx context.Context, s *ent.Scoped, contactID, tagID int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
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

// ApplyTagIn gives the Contact the named Tag, creating the Tag on first use (tags.Module.EnsureIn), and
// publishes contact.tagged, inside the transaction s is bound to, which the module's bus opened. It is idempotent:
// applying a Tag the Contact already has changes and records nothing. The Contact is checked before
// anything is written, so a failed apply creates no Tag; the name is the catalogue's to check.
func (m *Module) ApplyTagIn(ctx context.Context, s *ent.Scoped, contactID int64, name string) (*ent.Tag, error) {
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
func (m *Module) RemoveTagIn(ctx context.Context, s *ent.Scoped, contactID int64, name string) error {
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
func (m *Module) untag(ctx context.Context, s *ent.Scoped, c *ent.Contact, t *ent.Tag) error {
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

// UntagEveryContactIn takes the Tag with the id off every Contact that has it, inside the
// transaction s is bound to, and touches each of those Contacts, so the Contacts Export stream
// re-delivers it with its new Tags (ADR 0246). It records no System event: it is the removal of the
// Tag itself (tagsunchecked.Module.ApplyDeletion), which no Contact's own change is.
func (m *Module) UntagEveryContactIn(ctx context.Context, s *ent.Scoped, tagID int64) error {
	links, err := s.ContactTag().Query().Where(contacttag.TagID(tagID)).All(ctx)
	if err != nil {
		return err
	}
	if _, err := s.ContactTag().Delete().Where(contacttag.TagID(tagID)).Exec(ctx); err != nil {
		return err
	}
	if len(links) == 0 {
		return nil
	}
	ids := lo.Map(links, func(l *ent.ContactTag, _ int) int64 { return l.ContactID })
	return events.Unaudited(s).Contact().Update().Where(contact.IDIn(ids...)).Exec(ctx)
}

// SetTagsIn makes the named Tags the Contact's complete set inside the transaction s is bound to,
// which the module's bus opened: it applies the missing ones (creating them on first use) and removes the rest, each
// change recorded as ApplyTagIn and RemoveTagIn do. Names are compared as Tags are matched
// (tagname): a name the Contact holds in another case is kept, not removed and applied again, and
// blank and repeated names are dropped, so a form's empty chip changes nothing. The Contact is
// locked and its set read once, so each change is the write of its join row and its event, and the
// Contact's row is written once for the whole set.
func (m *Module) SetTagsIn(ctx context.Context, s *ent.Scoped, contactID int64, names []string) error {
	nonBlank := lo.Filter(names, func(n string, _ int) bool { return tagname.Key(n) != "" })
	return m.changeTags(ctx, s, contactID, nonBlank, true)
}

// addTagsIn gives the Contact the named Tags it lacks inside the transaction s is bound to, as
// SetTagsIn applies them, and removes none: the Contact is locked, its set read and its row written
// once for all of them. A blank name is refused, as ApplyTagIn refuses it.
func (m *Module) addTagsIn(ctx context.Context, s *ent.Scoped, contactID int64, names []string) error {
	if len(names) == 0 {
		return nil
	}
	return m.changeTags(ctx, s, contactID, names, false)
}

// changeTags applies the named Tags the Contact lacks and, when exclusive, removes the ones it has
// that are not named, as SetTagsIn describes.
func (m *Module) changeTags(ctx context.Context, s *ent.Scoped, contactID int64, names []string, exclusive bool) error {
	want := lo.UniqBy(names, tagname.Key)
	c, err := m.lockTagged(ctx, s, contactID)
	if err != nil {
		return err
	}
	have, err := s.Tag().Query().Where(tag.HasContactsWith(contact.ID(contactID))).All(ctx)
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
		if err := s.ContactTag().Create().SetContactID(contactID).SetTagID(t.ID).Exec(ctx); err != nil {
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
		if _, err := s.ContactTag().Delete().Where(contacttag.ContactID(contactID), contacttag.TagID(t.ID)).Exec(ctx); err != nil {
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
	return touch(ctx, s, contactID)
}

// lockTagged locks the Contact's row to the end of the transaction s is bound to (contactlock), so
// two changes of its Tags are ordered and each reads the set the other committed: an apply racing
// another apply of the same Tag records it once. ErrNotFound when the Contact is not
// in the Workspace.
func (m *Module) lockTagged(ctx context.Context, s *ent.Scoped, contactID int64) (*ent.Contact, error) {
	locked, err := m.locks.Lock(ctx, s, contactID)
	return locked.Contact(), db.NotFoundAs(err, ErrNotFound)
}

// hasTag reports whether the Contact has the Tag.
func hasTag(ctx context.Context, s *ent.Scoped, contactID, tagID int64) (bool, error) {
	return s.ContactTag().Query().Where(contacttag.ContactID(contactID), contacttag.TagID(tagID)).Exist(ctx)
}

// touch moves the Contact's updated_at (TimeMixin's UpdateDefault) in the transaction of the
// change of its join rows, so the Contacts Export stream re-delivers it.
func touch(ctx context.Context, s *ent.Scoped, contactID int64) error {
	return events.Unaudited(s).Contact().UpdateOneID(contactID).Exec(ctx)
}

// publishTagChange records the change of the Contact's Tags as the System event action.
func (m *Module) publishTagChange(ctx context.Context, s *ent.Scoped, action string, c *ent.Contact, t *ent.Tag) error {
	return m.bus.PublishIn(ctx, s, &events.ContactTagChange{
		Action: action, WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Tag: t.Name,
	})
}
