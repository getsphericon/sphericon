package contactimports_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// visitsFields are the Custom fields of the key `visits` ImportFields has.
func visitsFields(t *testing.T, env *testhelper.TestEnv) []*ent.CustomField {
	t.Helper()
	fields, err := scoped.New(env.DB, fixtures.ImportFieldsID).CustomField().Query().Where(customfield.Key("visits")).All(t.Context())
	require.NoError(t, err)
	return fields
}

// A Role without custom_fields:manage cannot map a column to a new Custom field: the save is
// refused with that Permission's refusal.
func TestMappingANewCustomFieldNeedsCustomFieldsManage(t *testing.T) {
	env := testhelper.Setup(t)

	imports := testhelper.Module[*contactimports.Module](env)
	scope := scoped.New(env.DB, fixtures.ImportFieldsID)

	// test writes: SaveMapping is the operation under test: it refuses a Role without custom_fields:manage that maps a column to a new Custom field
	_, err := imports.SaveMapping(t.Context(), scope, fixtures.ContactImportFieldsUploadedID, contactimports.MappingInput{Role: memberrole.Member, Mapping: csvimport.Mapping{EmailVerified: &csvimport.VerifiedAnswer{},
		Columns: []csvimport.Column{
			{Kind: csvimport.KindKey, Key: fieldname.Email},
			{Kind: csvimport.KindNewCustomField, Key: "visits", Label: "Visits", FieldType: string(customfieldtype.Number)},
		},
		DecimalSeparator: csvimport.DecimalPoint,
	}})
	imp, getErr := imports.Get(t.Context(), scope, fixtures.ContactImportFieldsUploadedID)

	require.ErrorIs(t, err, memberships.Refusal(memberships.PermCustomFieldsManage))
	require.NoError(t, getErr)
	assert.Equal(t, csvimport.ProgressStateUploaded, imp.Import.ProgressState)
}

// The run asks custom_fields:manage again, of the Member who runs it: one without it is refused,
// no field is created and the import stays ready; one with it creates the field before the job.
func TestRunningAnImportThatCreatesACustomFieldNeedsCustomFieldsManage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.ImportFieldsID)
	imports := testhelper.Module[*contactimports.Module](env)
	importID := int64(fixtures.ContactImportFieldsReadyID)

	_, refused := imports.Run(ctx, acme, importID, importFieldsRunner(t, env, memberrole.Member))
	afterRefusal := visitsFields(t, env)
	ready, err := imports.Get(ctx, acme, importID)
	require.NoError(t, err)
	ran, err := imports.Run(ctx, acme, importID, importFieldsRunner(t, env, memberrole.Admin))
	require.NoError(t, err)

	require.ErrorIs(t, refused, memberships.Refusal(memberships.PermCustomFieldsManage))
	assert.Empty(t, afterRefusal)
	assert.Equal(t, csvimport.ProgressStateReady, ready.Import.ProgressState)
	assert.Equal(t, csvimport.ProgressStateRunning, ran.Import.ProgressState)
	created := visitsFields(t, env)
	createdTypes := lo.Map(created, func(f *ent.CustomField, _ int) customfieldtype.Type { return f.Type })
	assert.Equal(t, []customfieldtype.Type{customfieldtype.Number}, createdTypes, "the field is created when the import runs")
}

// A key the Workspace takes after the mapping was saved (here declared by an ingest's use) refuses
// the run: the field it has is not retyped, and the import stays ready to be mapped again.
func TestRunningAnImportRefusesANewCustomFieldWhoseKeyWasTakenSinceSaving(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.ImportFieldsID)
	imports := testhelper.Module[*contactimports.Module](env)
	importID := int64(fixtures.ContactImportFieldsReadyID)
	// test writes: the key taken after the mapping was saved is the race under test: the run must refuse it
	_, err := testhelper.Module[*contacts.Module](env).EnsureCustomFields(ctx, acme, map[string]any{"visits": "many"})
	require.NoError(t, err)

	_, refused := imports.Run(ctx, acme, importID, importFieldsRunner(t, env, memberrole.Owner))
	field, err := acme.CustomField().Query().Where(customfield.Key("visits")).Only(ctx)
	require.NoError(t, err)
	ready, err := imports.Get(ctx, acme, importID)
	require.NoError(t, err)

	require.ErrorIs(t, refused, contacts.ErrCustomFieldKeyTaken)
	assert.Equal(t, customfieldtype.String, field.Type)
	assert.Equal(t, csvimport.ProgressStateReady, ready.Import.ProgressState)
}

// The proposal for an export asks no more than its Member's Role holds: without
// custom_fields:manage an unknown Custom field's column stays undecided, and without
// suppressions:manage a Suppression column stays undecided. The opt-outs, which any Member
// may record, are still proposed. The Role holding both gets both proposed.
func TestAnExportsProposalAsksNoMoreThanTheMembersRole(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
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

	assert.Equal(t, []csvimport.Kind{csvimport.KindKey, csvimport.KindUndecided, csvimport.KindRefusal, csvimport.KindUndecided}, member)
	assert.Equal(t, []csvimport.Kind{csvimport.KindKey, csvimport.KindNewCustomField, csvimport.KindRefusal, csvimport.KindRefusal}, owner)
}

func TestAnExportProposesDistinctCustomFieldKeysAndLeavesRepeatedHeadersUndecided(t *testing.T) {
	env := testhelper.Setup(t)
	imports := testhelper.Module[*contactimports.Module](env)
	file := "email,customFields.account_id,customFields.account-id,customFields.visits,customFields.visits\nann@example.com,123,456,3,4\n"
	uploaded, err := imports.Upload(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contactimports.UploadInput{
		File: strings.NewReader(file), MembershipID: fixtures.AcmeOwnerMembershipID,
	})
	require.NoError(t, err)
	assert.Equal(t, []csvimport.Column{
		{Kind: csvimport.KindKey, Key: fieldname.Email},
		{Kind: csvimport.KindNewCustomField, Key: "account_id", Label: "account_id", FieldType: string(customfieldtype.Number)},
		{Kind: csvimport.KindNewCustomField, Key: "account-id", Label: "account-id", FieldType: string(customfieldtype.Number)},
		{Kind: csvimport.KindUndecided},
		{Kind: csvimport.KindUndecided},
	}, uploaded.Mapping.Columns)
}

// importFieldsRunner is the Membership of ImportFields' Owner, acting in role.
func importFieldsRunner(t *testing.T, env *testhelper.TestEnv, role memberrole.Role) *ent.Membership {
	t.Helper()
	ola := runner(t, env, fixtures.ImportFieldsOwnerMembershipID)
	return &ent.Membership{ID: ola.ID, UserID: ola.UserID, Role: role, Edges: ola.Edges}
}

// A saved mapping with addresses and no answer for them, and no column that says it, does not run
// (ADR 0428).
func TestAReadyImportWithNoAnswerDoesNotRun(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.ImportFieldsID)
	imports := testhelper.Module[*contactimports.Module](env)
	importID := int64(fixtures.ContactImportFieldsUnansweredID)

	_, refused := imports.Run(t.Context(), acme, importID, importFieldsRunner(t, env, memberrole.Admin))
	imp, err := imports.Get(t.Context(), acme, importID)
	require.NoError(t, err)

	require.ErrorIs(t, refused, contactimports.ErrEmailVerifiedUnanswered)
	assert.Equal(t, csvimport.ProgressStateReady, imp.Import.ProgressState)
}
