package contacts

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
)

// publishFieldChanges records contact.field_changed for each Custom field whose value differs
// between before (the stored set, nil for a new Contact) and the Contact's set now (#897). A field
// given the value it held records nothing; a field that has a value where it had none, or none
// where it had one, counts, and a cleared one is recorded without a value. Keys are recorded in
// order, so a write of several fields publishes them alike every time.
func (m *Module) publishFieldChanges(ctx context.Context, s *ent.Scoped, c *ent.Contact, before map[string]any) error {
	for _, key := range changedFields(before, c.CustomFields) {
		if err := m.bus.PublishIn(ctx, s, &contactevents.ContactFieldChanged{
			WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Key: key, Value: storedValue(c.CustomFields[key]),
		}); err != nil {
			return err
		}
	}
	return nil
}

// changedFields are the keys of the Custom fields whose value differs between before and after, as
// stored (sameStored), in order. It is the one change set of a write: enriches asks whether it is
// empty to skip the write, and publishFieldChanges records each key of it.
func changedFields(before, after map[string]any) []string {
	keys := lo.Union(lo.Keys(before), lo.Keys(after))
	slices.Sort(keys)
	return lo.Filter(keys, func(key string, _ int) bool {
		return !sameStored(before[key], after[key])
	})
}

// Only explicit profile changes are recorded. Browser guesses can fill the time zone and locale
// during Identify, but are derived data and do not produce a profile fact.
func (m *Module) publishCoreChanges(ctx context.Context, s *ent.Scoped, before, after *ent.Contact, core Core) error {
	fields := []struct {
		name     string
		explicit bool
		was, now *string
	}{
		{fieldname.FirstName, core.FirstName.Changes(), before.FirstName, after.FirstName},
		{fieldname.LastName, core.LastName.Changes(), before.LastName, after.LastName},
		{fieldname.TimeZone, core.TimeZone.Changes(), before.TimeZone, after.TimeZone},
		{fieldname.Country, core.Country.Changes(), before.Country, after.Country},
		{fieldname.Locale, core.Locale.Changes(), before.Locale, after.Locale},
		{fieldname.Birthday, core.Birthday.Changes(), birthdayValue(before.Birthday), birthdayValue(after.Birthday)},
		{fieldname.City, core.City.Changes(), before.City, after.City},
		{fieldname.Avatar, core.Avatar.Changes(), before.Avatar, after.Avatar},
	}
	for _, f := range fields {
		if !f.explicit || reflect.DeepEqual(f.was, f.now) {
			continue
		}
		change := &contactevents.ContactFieldChanged{
			WorkspaceID: s.WorkspaceID(), ContactID: after.ID,
			Email: lo.FromPtr(after.Email).String(), CoreField: f.name,
		}
		if f.now != nil {
			change.Value = *f.now
		}
		if err := m.bus.PublishIn(ctx, s, change); err != nil {
			return err
		}
	}
	return nil
}

func birthdayValue(birthday *time.Time) *string {
	if birthday == nil {
		return nil
	}
	return new(birthday.Format(time.DateOnly))
}

// sameStored reports whether the two Custom field values are one value as stored (storedValue).
func sameStored(a, b any) bool { return reflect.DeepEqual(storedValue(a), storedValue(b)) }

// storedValue is a Custom field value as it reads back from the stored JSON, so a value given as
// 4, 4.0 or json.Number("4") is one value: nil for a value that is absent or null.
func storedValue(v any) any {
	switch v.(type) {
	case nil, string, bool, float64:
		// Already the form the stored JSON reads back as.
		return v
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return v
	}
	return out
}
