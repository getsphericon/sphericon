package contactsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Merge joins two locked profiles. The use case has moved their history and chosen the keys.
type Merge struct {
	Survivor, Other                     *ent.Contact
	TakeEmail, TakePhone, TakeSubjectID bool
}

// MergeIn keeps the survivor's values and moves only missing values, tags and the reference to a User
// with the time of the answer applied from them (ADR 0231), of which the pair holds at most one. The
// other Contact must go before updating the survivor because the alias indexes and that of the reference
// are unique.
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, pair Merge) error {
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
	q := events.Unaudited(s).Contact().UpdateOneID(a.ID)
	optional.Set(first(a.FirstName, b.FirstName), q.SetFirstName)
	optional.Set(first(a.LastName, b.LastName), q.SetLastName)
	optional.Set(first(a.TimeZone, b.TimeZone), q.SetTimeZone)
	optional.Set(first(a.Country, b.Country), q.SetCountry)
	optional.Set(first(a.Locale, b.Locale), q.SetLocale)
	optional.Set(first(a.Birthday, b.Birthday), q.SetBirthday)
	optional.Set(first(a.City, b.City), q.SetCity)
	optional.Set(first(a.Avatar, b.Avatar), q.SetAvatar)
	optional.Set(first(a.UserID, b.UserID), q.SetUserID)
	optional.Set(first(a.UserConsentAppliedAt, b.UserConsentAppliedAt), q.SetUserConsentAppliedAt)
	if len(b.CustomFields) > 0 {
		q.SetCustomFields(lo.Assign(b.CustomFields, a.CustomFields))
	}
	if b.Email != nil && (a.Email == nil || pair.TakeEmail) {
		q.SetEmail(*b.Email)
		contacts.WriteVerification(q, a, contacts.VerificationOf(b))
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
