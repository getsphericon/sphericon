package emailtemplates_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
)

func TestListIsAscendingByIDAndPaged(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	all, err := m.List(ctx, s, pagination.Params{Page: 1, PageSize: 100}, emailtemplates.ListFilter{})
	require.NoError(t, err)
	templateID := func(tpl *ent.EmailTemplate, _ int) int64 { return tpl.ID }
	allIDs := lo.Map(all.Items, templateID)
	assert.IsIncreasing(t, allIDs)

	p, err := m.List(ctx, s, pagination.Params{Page: 1, PageSize: 2}, emailtemplates.ListFilter{})
	require.NoError(t, err)
	ids := lo.Map(p.Items, templateID)
	require.Equal(t, lo.Slice(allIDs, 0, 2), ids, "the first page is the first two by id")
	assert.EqualValues(t, fixtures.TemplateWelcomeID, p.Items[0].ID)
	assert.Less(t, p.Items[0].ID, p.Items[1].ID)
	// weak assert: Acme is shared, so its total is not pinned (rule 11); a total past the page of two shows it counts the list, not the page
	assert.GreaterOrEqual(t, p.TotalItems, 3)
	for _, it := range p.Items {
		assert.EqualValues(t, fixtures.AcmeID, it.WorkspaceID, "another Workspace's Templates are never listed")
	}
}

func TestGetIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()

	got, err := m.Get(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.TemplateWelcomeName, got.Name)

	_, err = m.Get(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateGlobexID)
	assert.ErrorIs(t, err, emailtemplates.ErrNotFound)
}

// A purpose that is neither marketing nor transactional is refused on the purpose field, whoever asks
// (the API checks the contract's list first): there is no default to fall back on (ADR 0255).
func TestCreateRefusesAPurposeThatIsNoneOfTheTwo(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)

	// test writes: Create is the operation under test: it refuses the purpose and stores nothing
	_, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), emailtemplates.CreateInput{Name: "A newsletter", Purpose: templatepurpose.Purpose("newsletter")})

	assert.ErrorIs(t, err, emailtemplates.ErrPurposeUnknown)
}

func TestCreateStoresTheTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()

	// test writes: Create is the operation under test: it stores the Template with the fields given
	tpl, err := m.Create(ctx, env.DB.Scoped(fixtures.AcmeID), emailtemplates.CreateInput{Name: "New", Purpose: templatepurpose.Marketing, Subject: new("Hi")})
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, tpl.WorkspaceID)
	assert.Equal(t, "Hi", tpl.Subject)
}

// Isolated per statement: a failed insert aborts the test transaction, so each
// blank name gets its own environment.
func TestCreateRefusesABlankName(t *testing.T) {
	for _, name := range []string{"", "   "} {
		t.Run(fmt.Sprintf("%q", name), func(t *testing.T) {
			env := testhelper.Setup(t)
			m := testhelper.Module[*emailtemplates.Module](env)
			ctx := t.Context()

			// test writes: the refused Create is the operation under test
			_, err := m.Create(ctx, env.DB.Scoped(fixtures.AcmeID), emailtemplates.CreateInput{Name: name, Purpose: templatepurpose.Marketing})
			require.ErrorIs(t, err, validation.ErrNameBlank)
			blank, err := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.Name(name)).IDs(ctx)
			require.NoError(t, err)
			assert.Empty(t, blank, "nothing persisted")
		})
	}
}

func TestUpdateRefusesABlankNameAndLeavesTheRow(t *testing.T) {
	for _, name := range []string{"", "  "} {
		t.Run(fmt.Sprintf("%q", name), func(t *testing.T) {
			env := testhelper.Setup(t)
			m := testhelper.Module[*emailtemplates.Module](env)
			ctx := t.Context()

			_, err := m.Update(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID, emailtemplates.UpdateInput{Name: patch.Set(name)})
			require.ErrorIs(t, err, validation.ErrNameBlank)
			assert.Equal(t, fixtures.TemplateWelcomeName, env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Name)
		})
	}
}

func TestUpdateChangesGivenFieldsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()

	got, err := m.Update(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID, emailtemplates.UpdateInput{Revision: new(int64(1)), Subject: patch.Set("Changed")})
	require.NoError(t, err)
	assert.Equal(t, "Changed", got.Subject)
	assert.Equal(t, fixtures.TemplateWelcomeName, got.Name)

	_, err = m.Update(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateGlobexID, emailtemplates.UpdateInput{Revision: new(int64(1)), Subject: patch.Set("x")})
	assert.ErrorIs(t, err, emailtemplates.ErrNotFound)
}

// Two edits made on one revision: the first is written and moves the revision by one, the second
// is refused with ErrRevisionChanged and the row stays as the first left it (ADR 0119).
func TestAnUpdateOnARevisionAlreadyMovedPastIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	read := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	first, err := m.Update(ctx, s, read.ID, emailtemplates.UpdateInput{Revision: new(read.Revision), Subject: patch.Set("First")})
	require.NoError(t, err)
	_, err = m.Update(ctx, s, read.ID, emailtemplates.UpdateInput{Revision: new(read.Revision), Subject: patch.Set("Second")})

	require.ErrorIs(t, err, emailtemplates.ErrRevisionChanged)
	assert.Equal(t, read.Revision+1, first.Revision)
	stored := env.Unscoped.EmailTemplate.GetX(ctx, read.ID)
	assert.Equal(t, "First", stored.Subject)
	assert.Equal(t, first.Revision, stored.Revision)
}

// Every write of the row moves its revision, one made outside Module.Update too: the hook adds the
// increment to every update of the type.
func TestEveryWriteMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	// test writes: a write outside the module, which the hook moves the revision of, is the subject
	env.Unscoped.EmailTemplate.UpdateOneID(before.ID).SetSubject("Elsewhere").ExecX(ctx)
	// test writes: a bulk update moves it as well
	_, err := env.DB.Scoped(fixtures.AcmeID).EmailTemplate().Update().Where(emailtemplate.ID(before.ID)).SetSubject("Again").Save(ctx)
	require.NoError(t, err)

	assert.Equal(t, before.Revision+2, env.Unscoped.EmailTemplate.GetX(ctx, before.ID).Revision)
}

// A sent message outlives its deleted Template: it stays and keeps the id of the Template it was
// rendered from (ADR 0246).
func TestDeleteLeavesTheSentMessageItsTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	require.NoError(t, testhelper.Module[*emailtemplates.Module](env).Delete(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID))

	msg := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageWelcomeID)
	require.NotNil(t, msg.TemplateID)
	assert.Equal(t, int64(fixtures.TemplateWelcomeID), *msg.TemplateID)
	assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
}

func TestDelete(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)
	ctx := t.Context()

	require.NoError(t, m.Delete(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID))
	require.ErrorIs(t, m.Delete(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateWelcomeID), emailtemplates.ErrNotFound)
	assert.ErrorIs(t, m.Delete(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.TemplateGlobexID), emailtemplates.ErrNotFound)
}

// hiddenBlocks is a document of Email blocks whose text holds a zero-width space.
var hiddenBlocks = json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Fr\u200bee gift","styles":{}}]}]`)

func codes(fs []emailrender.Finding) []emailrender.Code {
	return lo.Map(fs, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
}

// A save stores the render of the content and returns its lint (ADR 0040, ADR 0218); the warnings
// never block it.
func TestCreateReturnsTheWarningsOfTheRender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: Create is the save whose render the warnings come from
	saved, err := testhelper.Module[*emailtemplates.Views](env).Create(ctx, env.DB.Scoped(fixtures.AcmeID),
		emailtemplates.CreateInput{Name: "Warned", Purpose: templatepurpose.Marketing, Subject: new("Hi"), Doc: hiddenBlocks})
	require.NoError(t, err)
	assert.Contains(t, codes(saved.Warnings), emailrender.CodeHiddenCharacters)
	assert.Contains(t, saved.Template.Body, "Fr\u200bee gift")
	assert.JSONEq(t, string(hiddenBlocks), string(saved.Template.Doc))
}

// A write of the subject alone lints the content as it is stored.
func TestUpdateOfTheSubjectAloneLintsTheStoredContent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	views := testhelper.Module[*emailtemplates.Views](env)
	s := env.DB.Scoped(fixtures.DomWarnedID)

	saved, err := views.Update(ctx, s, fixtures.TemplateWarnedID, emailtemplates.UpdateInput{Subject: patch.Set("Hello")})
	require.NoError(t, err)
	assert.Equal(t, "Hello", saved.Template.Subject)
	assert.Equal(t, []emailrender.Code{emailrender.CodeHiddenCharacters}, codes(saved.Warnings))
}

// The lint without a save reads a document rendered as a save renders it; a message that cannot
// render is the report's Error, not a failure of the call.
func TestLintWithoutASave(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := testhelper.Module[*emailtemplates.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)

	report, err := m.Lint(ctx, s, emailtemplates.LintInput{Subject: "Hi", Doc: hiddenBlocks})
	require.NoError(t, err)
	require.NoError(t, report.Error)
	assert.Contains(t, codes(report.Warnings), emailrender.CodeHiddenCharacters)

	report, err = m.Lint(ctx, s, emailtemplates.LintInput{Subject: "Hi", Doc: json.RawMessage(`{"not":"a document"}`)})
	require.NoError(t, err)
	require.ErrorIs(t, report.Error, emailrender.ErrInvalidContent, "a document that cannot render")
	assert.Empty(t, report.Warnings)
}

// A lint without a style renders the document in the Workspace's Brand kit's, as a save without one
// does (ADR 0218): pale text there is pale in the message.
func TestLintWithoutAStyleTakesTheBrandKits(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := testhelper.Module[*emailtemplates.Module](env)
	s := env.DB.Scoped(fixtures.DomPaleKitID)
	doc := json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Pale","styles":{}}]}]`)
	dark := emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#1a73e8", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
	}

	kits, err := m.Lint(ctx, s, emailtemplates.LintInput{Subject: "Hi", Doc: doc})
	require.NoError(t, err)
	own, err := m.Lint(ctx, s, emailtemplates.LintInput{Subject: "Hi", Doc: doc, Style: &dark})
	require.NoError(t, err)

	assert.Contains(t, codes(kits.Warnings), emailrender.CodeLowContrast, "the Brand kit's pale text")
	assert.NotContains(t, codes(own.Warnings), emailrender.CodeLowContrast, "the message's own style")
}

// A From that is no address is refused on its field, not skipped: the checks that read the sender
// would otherwise pass over a message that cannot be sent.
func TestLintRefusesAFromThatIsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*emailtemplates.Module](env)

	_, err := m.Lint(t.Context(), env.DB.Scoped(fixtures.AcmeID), emailtemplates.LintInput{Subject: "Hi", Doc: hiddenBlocks, FromEmail: "not an address"})

	require.ErrorIs(t, err, validation.ErrEmailInvalid)
	assert.Equal(t, validation.ErrEmailInvalid.On(fieldname.FromEmail), err)
}
