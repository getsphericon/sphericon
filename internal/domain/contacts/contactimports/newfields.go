package contactimports

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// A column mapped to a new Custom field (ADR 0138): a Member's review of the field, with the key,
// the label and the type they choose, rather than ingest's declaration by use. Mapping one needs
// custom_fields:manage, asked when the mapping is saved and again when the import runs, which
// creates the fields through the Contacts module before its job starts. Until then the preview
// reads the column in the chosen type as the run will.

// mayCreateFields is nil when the mapping creates no Custom field or role holds
// custom_fields:manage, and that Permission's refusal otherwise.
func mayCreateFields(role memberrole.Role, mapping csvimport.Mapping) error {
	if len(newCustomFields(mapping)) == 0 {
		return nil
	}
	return memberships.Require(role, memberships.PermCustomFieldsManage)
}

// newCustomFields are the Custom fields the mapping's columns create, in the file's order.
func newCustomFields(mapping csvimport.Mapping) []contacts.NewCustomField {
	return lo.FilterMap(mapping.Columns, func(c csvimport.Column, _ int) (contacts.NewCustomField, bool) {
		// A type outside the enum stays empty, which creating the field refuses; checkedNewCustomField
		// has refused such a column before the mapping is kept.
		t, _ := closedset.ParseValid(c.FieldType, customfield.TypeValidator)
		return contacts.NewCustomField{Key: c.Key, Name: c.Label, Type: t}, c.Kind == csvimport.KindNewCustomField
	})
}

// checkedNewCustomField is a column mapped to a new Custom field as a mapping keeps it, or its
// refusal: a key (kept without its spaces) a new field may take
// (contacts.CheckNewCustomFieldKey) and the Workspace has no field of
// (contacts.ErrCustomFieldKeyTaken; fields are the types of the fields the mapping names that the
// Workspace has), a label by the name rule, a type of a Custom field, and a datetime field's date
// format. It writes the Custom field of its key (targetOf), so a second column of the key is refused
// as any repeated target is.
func checkedNewCustomField(col csvimport.Column, fields map[string]customfieldtype.Type) (csvimport.Column, error) {
	key := contacts.NewCustomFieldKey(col.Key)
	_, taken := fields[key]
	if err := contacts.CheckNewCustomFieldKey(key, taken); err != nil {
		return col, err
	}
	label, err := validation.Name(col.Label)
	if err != nil {
		return col, refusedAs(err, fieldname.Label)
	}
	t, ok := closedset.ParseValid(col.FieldType, customfield.TypeValidator)
	if !ok {
		return col, ErrUnknownTarget.On(fieldname.Type)
	}
	out := csvimport.Column{Kind: col.Kind, Key: key, Label: label, FieldType: col.FieldType}
	if t == customfieldtype.Datetime {
		return dated(out, col.DateFormat)
	}
	return out, nil
}

// withNewFields adds to fields the type of each Custom field the mapping creates, the one its
// cells are read in, whether the run has created it yet or not.
func withNewFields(fields map[string]customfieldtype.Type, mapping csvimport.Mapping) map[string]customfieldtype.Type {
	for _, f := range newCustomFields(mapping) {
		fields[f.Key] = f.Type
	}
	return fields
}

// createNewCustomFields creates the Custom fields the mapping names, as role, in the transaction
// of ts: refused whole when role lacks custom_fields:manage, or when the Workspace has taken a key
// since the mapping was saved (contacts.ErrCustomFieldKeyTaken).
func (m *Module) createNewCustomFields(ctx context.Context, ts *scoped.Scoped, role memberrole.Role, mapping csvimport.Mapping) error {
	if err := mayCreateFields(role, mapping); err != nil {
		return err
	}
	for _, f := range newCustomFields(mapping) {
		if _, err := m.contacts.CreateCustomFieldIn(ctx, ts, f); err != nil {
			return err
		}
	}
	return nil
}
