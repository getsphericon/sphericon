package contactsunchecked

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
)

// Merge joins two locked profiles. The use case has moved their history and chosen the keys.
type Merge struct {
	Survivor, Other                     *ent.Contact
	TakeEmail, TakePhone, TakeSubjectID bool
}

// MergeIn keeps the survivor's values and moves only missing values and tags. The other
// Contact must go before updating the survivor because the alias indexes are unique.
func (m *Module) MergeIn(ctx context.Context, s *ent.Scoped, pair Merge) error {
	a, b := pair.Survivor, pair.Other
	var held []int64
	err := s.ContactTag().Query().Where(contacttag.ContactID(a.ID)).Select(contacttag.FieldTagID).Scan(ctx, &held)
	if err != nil {
		return err
	}
	links := s.ContactTag().Update().Where(contacttag.ContactID(b.ID))
	if len(held) > 0 {
		links.Where(contacttag.TagIDNotIn(held...))
	}
	if err := links.SetContactID(a.ID).Exec(ctx); err != nil {
		return err
	}
	// Move the original dates, including their write times and send locks (ADR 0126).
	for _, k := range contacts.DatesOf(b).Keys() {
		if k.Field.Key == "" && a.Birthday != nil {
			continue
		}
		if _, set := a.CustomFields[k.Field.Key]; set {
			continue
		}
		if err := s.ContactDate().Update().Where(contactdate.ContactID(b.ID), contactdate.KindEQ(k.Field.Kind), contactdate.Key(k.Field.Key)).SetContactID(a.ID).Exec(ctx); err != nil {
			return err
		}
	}
	fields, err := mergedFields(ctx, s, a, b)
	if err != nil {
		return err
	}
	if err := m.DeleteIn(ctx, s, b.ID); err != nil {
		return err
	}
	q := events.Unaudited(s).Contact().UpdateOneID(a.ID).
		SetNillableFirstName(first(a.FirstName, b.FirstName)).
		SetNillableLastName(first(a.LastName, b.LastName)).
		SetNillableTimeZone(first(a.TimeZone, b.TimeZone)).
		SetNillableCountry(first(a.Country, b.Country)).
		SetNillableLocale(first(a.Locale, b.Locale)).
		SetNillableBirthday(first(a.Birthday, b.Birthday)).
		SetNillableCity(first(a.City, b.City)).
		SetNillableAvatar(first(a.Avatar, b.Avatar))
	if fields != nil {
		q.SetCustomFields(fields)
	}
	if b.Email != nil && (a.Email == nil || pair.TakeEmail) {
		q.SetEmail(*b.Email)
		if b.EmailVerifiedAt == nil {
			q.ClearEmailVerifiedAt().ClearEmailVerifiedVia()
		} else {
			q.SetEmailVerifiedAt(*b.EmailVerifiedAt).SetNillableEmailVerifiedVia(b.EmailVerifiedVia)
		}
	}
	if b.Phone != nil && (a.Phone == nil || pair.TakePhone) {
		q.SetPhone(*b.Phone)
	}
	if b.SubjectID != nil && (a.SubjectID == nil || pair.TakeSubjectID) {
		q.SetSubjectID(*b.SubjectID)
	}
	return q.Exec(ctx)
}

func first[T any](a, b *T) *T {
	if a != nil {
		return a
	}
	return b
}

// Read both locked objects as exact JSON. A Contact's ordinary map decodes numbers
// as float64, and joining those maps would round values in unrelated fields.
func mergedFields(ctx context.Context, s *ent.Scoped, a, b *ent.Contact) (exactjson.Object, error) {
	if len(b.CustomFields) == 0 {
		return nil, nil
	}
	var rows []struct {
		ID     int64            `json:"id"`
		Fields exactjson.Object `json:"custom_fields"`
	}
	if err := s.Contact().Query().Where(contact.IDIn(a.ID, b.ID)).Select(contact.FieldID, contact.FieldCustomFields).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	fields := map[int64]exactjson.Object{}
	for _, row := range rows {
		fields[row.ID] = row.Fields
	}
	return lo.Assign(fields[b.ID], fields[a.ID]), nil
}
