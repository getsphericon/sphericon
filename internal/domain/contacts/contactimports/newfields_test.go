package contactimports_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// newFieldImport is an import of Acme whose second column is mapped to a new number field
// `visits`, saved as role: the import and the refusal of the save.
func newFieldImport(t *testing.T, env *testhelper.TestEnv, role membership.Role) (*ent.ContactImport, error) {
	t.Helper()
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	// test writes: Upload makes the import whose mapping refusal and run the callers assert: Acme's fixture imports hold no import with these columns
	uploaded, err := imports.Upload(ctx, acme, contactimports.UploadInput{File: strings.NewReader("email,visits\nann@example.com,3\n"), MembershipID: fixtures.AcmeOwnerMembershipID})
	require.NoError(t, err)
	// test writes: SaveMapping is the operation under test of the first caller (its refusal by Role) and the mapping the other two callers run
	_, saved := imports.SaveMapping(ctx, acme, uploaded.Import.ID, contactimports.MappingInput{Role: role, Mapping: csvimport.Mapping{
		Columns: []csvimport.Column{
			{Kind: csvimport.KindKey, Key: fieldname.Email},
			{Kind: csvimport.KindNewCustomField, Key: "visits", Label: "Visits", FieldType: string(customfield.TypeNumber)},
		},
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	return uploaded.Import, saved
}

// visitsFields are the Custom fields of the key `visits` Acme has.
func visitsFields(t *testing.T, env *testhelper.TestEnv) []*ent.CustomField {
	t.Helper()
	fields, err := env.DB.Scoped(fixtures.AcmeID).CustomField().Query().Where(customfield.Key("visits")).All(t.Context())
	require.NoError(t, err)
	return fields
}

// A Role without custom_fields:manage cannot map a column to a new Custom field: the save is
// refused with that Permission's refusal.
func TestMappingANewCustomFieldNeedsCustomFieldsManage(t *testing.T) {
	env := testhelper.Setup(t)

	imp, err := newFieldImport(t, env, membership.RoleMember)

	require.ErrorIs(t, err, memberships.Refusal(memberships.PermCustomFieldsManage))
	assert.Equal(t, contactimport.ProgressStateUploaded, imp.ProgressState)
}

// The run asks custom_fields:manage again, of the Member who runs it: one without it is refused,
// no field is created and the import stays ready; one with it creates the field before the job.
func TestRunningAnImportThatCreatesACustomFieldNeedsCustomFieldsManage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	imp, err := newFieldImport(t, env, membership.RoleAdmin)
	require.NoError(t, err)

	_, refused := imports.Run(ctx, acme, imp.ID, membership.RoleMember)
	afterRefusal := visitsFields(t, env)
	ready, err := imports.Get(ctx, acme, imp.ID)
	require.NoError(t, err)
	ran, err := imports.Run(ctx, acme, imp.ID, membership.RoleAdmin)
	require.NoError(t, err)

	require.ErrorIs(t, refused, memberships.Refusal(memberships.PermCustomFieldsManage))
	assert.Empty(t, afterRefusal)
	assert.Equal(t, contactimport.ProgressStateReady, ready.Import.ProgressState)
	assert.Equal(t, contactimport.ProgressStateRunning, ran.Import.ProgressState)
	created := visitsFields(t, env)
	createdTypes := lo.Map(created, func(f *ent.CustomField, _ int) customfield.Type { return f.Type })
	assert.Equal(t, []customfield.Type{customfield.TypeNumber}, createdTypes, "the field is created when the import runs")
}

// A key the Workspace takes after the mapping was saved (here declared by an ingest's use) refuses
// the run: the field it has is not retyped, and the import stays ready to be mapped again.
func TestRunningAnImportRefusesANewCustomFieldWhoseKeyWasTakenSinceSaving(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	imp, err := newFieldImport(t, env, membership.RoleOwner)
	require.NoError(t, err)
	// test writes: the key taken after the mapping was saved is the race under test: the run must refuse it
	_, err = testhelper.Module[*contacts.Module](env).EnsureCustomFields(ctx, acme, map[string]any{"visits": "many"})
	require.NoError(t, err)

	_, refused := imports.Run(ctx, acme, imp.ID, membership.RoleOwner)
	field, err := acme.CustomField().Query().Where(customfield.Key("visits")).Only(ctx)
	require.NoError(t, err)
	ready, err := imports.Get(ctx, acme, imp.ID)
	require.NoError(t, err)

	require.ErrorIs(t, refused, contacts.ErrCustomFieldKeyTaken)
	assert.Equal(t, customfield.TypeString, field.Type)
	assert.Equal(t, contactimport.ProgressStateReady, ready.Import.ProgressState)
}

// The proposal for an export asks no more than its Member's Role holds: without
// custom_fields:manage an unknown Custom field's column is ignored instead of creating a field, and
// without suppressions:manage a Suppression column is ignored, while the opt-outs, which any Member
// may record, are still proposed. The Role holding both gets both proposed.
func TestAnExportsProposalAsksNoMoreThanTheMembersRole(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	imports := testhelper.Module[*contactimports.Module](env)
	file := "email,customFields.visits,email.optedOutScopes,email.suppressionReason\nann@example.com,3,everything,bounce\n"
	kinds := func(membershipID int64) []csvimport.Kind {
		uploaded, err := imports.Upload(ctx, acme, contactimports.UploadInput{File: strings.NewReader(file), MembershipID: membershipID})
		require.NoError(t, err)
		out := make([]csvimport.Kind, 0, len(uploaded.Mapping.Columns))
		for _, c := range uploaded.Mapping.Columns {
			out = append(out, c.Kind)
		}
		return out
	}

	member := kinds(fixtures.AcmeMemberMembershipID)
	owner := kinds(fixtures.AcmeOwnerMembershipID)

	assert.Equal(t, []csvimport.Kind{csvimport.KindKey, csvimport.KindIgnore, csvimport.KindRefusal, csvimport.KindIgnore}, member)
	assert.Equal(t, []csvimport.Kind{csvimport.KindKey, csvimport.KindNewCustomField, csvimport.KindRefusal, csvimport.KindRefusal}, owner)
}
