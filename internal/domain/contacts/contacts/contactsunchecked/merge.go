package contactsunchecked

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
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
	if len(b.CustomFields) > 0 {
		q.SetCustomFields(lo.Assign(b.CustomFields, a.CustomFields))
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
