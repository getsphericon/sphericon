package contactimports_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// mappedTo is the mapping of a file `email,n` whose second column is a new number field of key.
func mappedTo(key string) contactimports.MappingInput {
	return contactimports.MappingInput{Role: memberrole.Owner, Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns: []csvimport.Column{
			{Kind: csvimport.KindKey, Key: fieldname.Email},
			{Kind: csvimport.KindNewCustomField, Key: key, Label: key, FieldType: string(customfieldtype.Number)},
		},
		DecimalSeparator: csvimport.DecimalPoint,
	}}
}

// A mapping saved while the import starts is either the one the run uses whole or refused: Run
// reads the import under its row's lock in the transaction that starts it, so the Custom fields it
// creates and the columns its job writes come from one mapping, never one each.
func TestAMappingSavedWhileTheImportStartsIsUsedWholeOrRefused(t *testing.T) {
	for _, tc := range []struct {
		name string
		// order is the writers' names in the order they queue behind the held row.
		order []string
		// refused is the save's error, used the key of the field of the mapping the run used.
		refused error
		used    string
	}{
		{name: "saved first, used whole", order: []string{"save", "run"}, used: "score"},
		{name: "run first, refused", order: []string{"run", "save"}, refused: contactimports.ErrStarted, used: "visits"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			ctx := t.Context()
			acme := env.DB.Scoped(fixtures.AcmeID)
			imports := testhelper.Module[*contactimports.Module](env)
			uploaded, err := imports.Upload(ctx, acme, contactimports.UploadInput{File: strings.NewReader("email,n\nrace@example.com,3\n"), MembershipID: fixtures.AcmeOwnerMembershipID})
			require.NoError(t, err)
			_, err = imports.SaveMapping(ctx, acme, uploaded.Import.ID, mappedTo("visits"))
			require.NoError(t, err)

			// The test holds the import's row, so the save and the run queue behind it in their order.
			tx, err := env.DB.Tx(ctx)
			require.NoError(t, err)
			_, err = testhelper.UnscopedOf(tx.Client()).ContactImport.Query().Where(contactimport.ID(uploaded.Import.ID)).ForUpdate().Only(ctx)
			require.NoError(t, err)
			owner := runner(t, env, fixtures.AcmeOwnerMembershipID)
			byName := map[string]testhelper.Writer{
				"save": {Name: "save", Run: func() error {
					_, err := imports.SaveMapping(ctx, acme, uploaded.Import.ID, mappedTo("score"))
					return err
				}},
				"run": {Name: "run", Run: func() error {
					_, err := imports.Run(ctx, acme, uploaded.Import.ID, owner)
					return err
				}},
			}
			writers := lo.Map(tc.order, func(name string, _ int) testhelper.Writer { return byName[name] })

			errs := env.QueueBehind(t, func() { _ = tx.Rollback() }, writers...)
			env.PerformEnqueuedJobs(t)

			require.NoError(t, errs["run"])
			require.ErrorIs(t, errs["save"], tc.refused)
			fields, err := acme.CustomField().Query().Where(customfield.KeyIn("visits", "score")).All(ctx)
			require.NoError(t, err)
			assert.Equal(t, []string{tc.used}, lo.Map(fields, func(f *ent.CustomField, _ int) string { return f.Key }), "the run creates the fields of one mapping")
			written, err := acme.Contact().Query().Where(contact.Email("race@example.com")).Only(ctx)
			require.NoError(t, err)
			assert.Equal(t, map[string]any{tc.used: json.Number("3")}, map[string]any(written.CustomFields), "the job writes the columns of the mapping the run started with")
		})
	}
}
