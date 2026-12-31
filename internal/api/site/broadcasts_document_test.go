package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast is its subject, preview text, style and document (ADR 0218); the server renders
// its body from them in the save.
func TestSiteBroadcastsCreateRendersTheBodyFromTheDocument(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.Variants[0].PreviewText = siteapi.NewOptPreviewText("Our spring sale starts today")
	form.Variants[0].Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))
	form.Variants[0].Doc = testhelper.Blocks[[]siteapi.EmailBlock](t,
		`[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},`+
			`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`)

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	variant := created.Variants[0]
	assert.Equal(t, "Our spring sale starts today", variant.PreviewText)
	assert.Equal(t, springStyle, variant.Style)
	written, answered := decodedDocument(t, form.Variants[0].Doc), decodedDocument(t, variant.Doc)
	assert.Equal(t, written, answered)
	assert.Contains(t, variant.Body, "Hello {{ first_name }}</h2>")
	assert.Contains(t, variant.Body, "font-family:Georgia, serif")
	assert.Contains(t, variant.Body, `href="https://shop.example/?ref={{ email }}"`)
	assert.Contains(t, variant.Body, "Our spring sale starts today")
}

// Another document renders the body again, in the style and with the preview text saved with it.
func TestSiteBroadcastsUpdateRendersTheBodyAgain(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastAuthoredID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Variants[0].PreviewText = "Our spring sale starts today"
	form.Variants[0].Style = siteapi.MessageStyleInput(springStyle)
	form.Variants[0].Doc = testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Second"))

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	body := updated.Variants[0].Body
	assert.Contains(t, body, "Second")
	assert.Contains(t, body, "Our spring sale starts today")
	assert.Contains(t, body, "font-family:Verdana, sans-serif")
	assert.NotContains(t, body, "Browse courses")
}

// An omitted or a null document keeps the stored one and the body rendered from it; the body the
// content takes with the read is not read (ADR 0206).
func TestSiteBroadcastsUpdateWithoutADocumentKeepsTheStoredOne(t *testing.T) {
	for name, doc := range map[string]siteapi.OptNilEmailBlockArray{"omitted": {}, "null": {Set: true, Null: true}} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastAuthoredID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			form.Variants[0].Doc = doc
			form.Variants[0].Body = jx.Raw(`"<p>Stale</p>"`)

			updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			variant := updated.Variants[0]
			types := lo.Map(variant.Doc, func(b siteapi.EmailBlock, _ int) string { return string(b["type"]) })
			assert.Equal(t, []string{`"heading"`, `"paragraph"`, `"button"`}, types)
			assert.Contains(t, variant.Body, "Browse courses")
			assert.NotContains(t, variant.Body, "Stale")
		})
	}
}

// The draft sent back as it is stored changes nothing (ADR 0119): the revision and the body stay, and
// nothing is recorded.
func TestSiteBroadcastsUpdateWithNoChangeKeepsTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := storedDraftForm(gofakeit.New(1))
	stored := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(1), updated.Revision)
	assert.Equal(t, *stored.Body, updated.Variants[0].Body)
	entries := env.AuditEntries(t, fixtures.AcmeID, "broadcast.update")
	assert.Empty(t, entries)
}

// An invalid document is refused with every reason, each under its path in the write, and nothing is
// stored (ADR 0040): nothing is repaired.
func TestSiteBroadcastsCreateRefusesAnInvalidDocumentWithEveryReason(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.Name = "Bad"
	form.Variants[0].Doc = testhelper.Blocks[[]siteapi.EmailBlock](t,
		`[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`)

	_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "variants[0].doc[0].props.level")
	assert.Contains(t, refusal.Fields, "variants[0].doc[1].props.url")
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Bad")).IDsX(t.Context())
	assert.Empty(t, stored)
}

// A style is held to the contract's rules, as the Brand kit's.
func TestSiteBroadcastsUpdateRefusesAnInvalidDocumentOrStyle(t *testing.T) {
	for field, change := range map[string]func(variant *siteapi.SiteEmailBroadcastVariantInput){
		"variants[0].doc[0].type": func(variant *siteapi.SiteEmailBroadcastVariantInput) {
			variant.Doc = testhelper.SiteBlocks(t, `[{"type":"table"}]`)
		},
		"variants[0].style.accentColor": func(variant *siteapi.SiteEmailBroadcastVariantInput) {
			variant.Style.AccentColor = "teal"
		},
	} {
		t.Run(field, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			change(&form.Variants[0])
			written := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, field)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
			assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
			variant := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)
			assert.Equal(t, draftSubject, *variant.Subject)
			assert.Equal(t, written.Body, variant.Body)
		})
	}
}

// A Broadcast written in the editor is tried out from the body the server built: the test send
// delivers it with sample merge data, its preview text the hidden preheader of the HTML and left
// out of the text part.
func TestSiteBroadcastsTestSendDeliversTheMessageBuiltFromADocument(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastAuthoredID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"}

	_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	mails := env.CustomerMail.Messages()
	require.Equal(t, []string{"preview@example.com"}, testhelper.MailRecipients(mails))
	assert.Contains(t, mails[0].HTML, "What is new")
	assert.Contains(t, mails[0].HTML, "Browse courses")
	assert.Contains(t, mails[0].HTML, "Three new courses, hands-on projects inside")
	assert.NotContains(t, mails[0].HTML, "<script")
	assert.Contains(t, mails[0].Text, "What is new")
	assert.NotContains(t, mails[0].Text, "Three new courses, hands-on projects inside")
}
