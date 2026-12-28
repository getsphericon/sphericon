package contacts

import (
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Selection is the Contacts selected in the Contacts list for an action on many: the chosen ones that
// Filter keeps, or every Contact it keeps when none were chosen.
type Selection struct {
	// ContactIDs are the chosen Contacts, nil for no choice. An empty choice is nobody, never everybody:
	// Check refuses it and Where keeps no Contact.
	ContactIDs []int64 `json:"contactIds,omitzero"`
	Filter     Filter  `json:"filter,omitzero"`
}

// Check refuses a choice of no Contact, or of more than a page of the list.
func (s Selection) Check() error {
	if s.ContactIDs == nil {
		return nil
	}
	return checkChosen(s.ContactIDs)
}

// Where is the selection as the predicates a Contact query takes.
func (s Selection) Where() []predicate.Contact {
	where := s.Filter.Where()
	if s.ContactIDs != nil {
		where = append(where, contact.IDIn(s.ContactIDs...))
	}
	return where
}

// checkChosen refuses a list of chosen Contacts that is empty or longer than a page of the list.
func checkChosen(contactIDs []int64) error {
	return validation.Items(fieldname.ContactIDs, len(contactIDs), contactbounds.SelectionMinItems, contactbounds.SelectionMaxItems)
}
