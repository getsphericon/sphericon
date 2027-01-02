package site_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// brandKitInput is a Brand kit's form for the tests of other files that need any valid one.
func brandKitInput() *siteapi.SiteSaveBrandKitInput { return fakeBrandKitForm(gofakeit.New(1)) }

// starterNames are the starter Templates a Brand kit makes, in the order it makes them.
var starterNames = []string{"Welcome", "Receipt", "Digest", "One button"}

// startersOf are the Templates of the Workspace with a starter's name, in the order they were made.
func startersOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []*ent.EmailTemplate {
	t.Helper()
	starters, err := scoped.New(env.DB, workspaceID).EmailTemplate().Query().
		Where(emailtemplate.NameIn(starterNames...)).Order(ent.Asc(emailtemplate.FieldID)).All(t.Context())
	require.NoError(t, err)
	return starters
}

// templateIDsOf are the ids of the Workspace's Templates.
func templateIDsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	ids, err := scoped.New(env.DB, workspaceID).EmailTemplate().Query().IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// lintCodes are the codes of the findings, in their order.
func lintCodes(findings []siteapi.LintFinding) []siteapi.LintCode {
	return lo.Map(findings, func(f siteapi.LintFinding, _ int) siteapi.LintCode { return f.Code })
}

// assertBrandKitStored asserts that the Workspace's stored Brand kit holds what the form says.
func assertBrandKitStored(t *testing.T, env *testhelper.TestEnv, workspaceID int64, want *siteapi.SiteSaveBrandKitInput) {
	t.Helper()
	stored, err := scoped.New(env.DB, workspaceID).BrandKit().Query().Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, string(want.AccentColor), stored.AccentColor)
	assert.Equal(t, string(want.TextColor), stored.TextColor)
	assert.Equal(t, string(want.BackgroundColor), stored.BackgroundColor)
	assert.Equal(t, string(want.ButtonTextColor), stored.ButtonTextColor)
	assert.Equal(t, string(want.HeadingFont), stored.HeadingFont)
	assert.Equal(t, string(want.BodyFont), stored.BodyFont)
	assert.Equal(t, want.LogoURL, stored.LogoURL)
	assert.Equal(t, want.WebsiteURL, stored.WebsiteURL)
	assert.Equal(t, int(want.ButtonRadius), stored.ButtonRadius)
	sent := decodedDocument(t, want.Footer)
	footer := decodedDocument(t, testhelper.Blocks[[]siteapi.EmailBlock](t, string(stored.Footer)))
	assert.Equal(t, sent, footer)
}

// Until its first save a Workspace reads the defaults, their footer included, which carries both
// footer tags (ADR 0255), so no warning.
func TestSiteBrandKitGetReadsTheDefaultsUntilTheFirstSave(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitGetParams{WorkspaceID: eid(fixtures.VandelayID)}

	kit, err := art.SiteBrandKitGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, kit.Saved)
	assert.Equal(t, brandkits.Defaults().AccentColor, kit.AccentColor)
	assert.True(t, kit.UpdatedAt.Null)
	assert.Equal(t, siteapi.Revision(1), kit.Revision)
	defaultFooter := testhelper.Blocks[[]siteapi.EmailBlock](t, `[
		{"type": "paragraph", "content": [
			{"type": "text", "text": "If you no longer wish to receive these emails, ", "styles": {}},
			{"type": "link", "href": "{{ unsubscribe_url }}", "content": [
				{"type": "text", "text": "unsubscribe or change your preferences", "styles": {}}
			]},
			{"type": "text", "text": ".", "styles": {}}
		]},
		{"type": "paragraph", "content": [{"type": "variable", "props": {"name": "postal_address"}}]}
	]`)
	want := decodedDocument(t, defaultFooter)
	told, footer := decodedDocument(t, kit.DefaultFooter), decodedDocument(t, kit.Footer)
	assert.Equal(t, want, told)
	assert.Equal(t, want, footer)
	assert.Empty(t, kit.FooterWarnings)
}

// Every member reads the Brand kit: Rita is one of Initech. Its footer lacks both tags, which every read warns of (ADR 0255).
func TestSiteBrandKitGetReadsTheSavedKit(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail)
	params := siteapi.SiteBrandKitGetParams{WorkspaceID: eid(fixtures.InitechID)}

	kit, err := rita.SiteBrandKitGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, kit.Saved)
	assert.Equal(t, "#0a7d5a", kit.AccentColor)
	assert.Equal(t, "https://www.initech.test", kit.WebsiteURL)
	want := decodedDocument(t, testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Initech, 4120 Freidrich Lane"))
	footer := decodedDocument(t, kit.Footer)
	assert.Equal(t, want, footer)
	defaultFooter := testhelper.Blocks[[]siteapi.EmailBlock](t, string(brandkits.DefaultFooter()))
	assert.Equal(t, defaultFooter, kit.DefaultFooter, "the default is still told")
	assert.Equal(t, []siteapi.LintCode{siteapi.LintCodeMissingUnsubscribeURL, siteapi.LintCodeMissingPostalAddress}, lintCodes(kit.FooterWarnings))
}

func TestSiteBrandKitGetHidesAnotherWorkspacesKit(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteBrandKitGetParams{WorkspaceID: eid(fixtures.InitechID)}

	_, err := oscar.SiteBrandKitGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The colors are stored in lower case.
func TestSiteBrandKitSaveStoresTheKit(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.AccentColor = "#FF5500"

	kit, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, kit.Saved)
	assert.Equal(t, "#ff5500", kit.AccentColor)
	assert.Equal(t, string(form.TextColor), kit.TextColor)
	assert.Equal(t, string(form.BackgroundColor), kit.BackgroundColor)
	assert.Equal(t, string(form.ButtonTextColor), kit.ButtonTextColor)
	assert.Equal(t, string(form.HeadingFont), kit.HeadingFont)
	assert.Equal(t, string(form.BodyFont), kit.BodyFont)
	assert.Equal(t, form.LogoURL, kit.LogoURL)
	assert.Equal(t, form.WebsiteURL, kit.WebsiteURL)
	assert.Equal(t, form.ButtonRadius, kit.ButtonRadius)
	sent, footer := decodedDocument(t, form.Footer), decodedDocument(t, kit.Footer)
	assert.Equal(t, sent, footer)
	globex := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitGlobexID)
	assert.Equal(t, "#cc0000", globex.AccentColor, "another Workspace's kit is left alone")

	form.AccentColor = "#ff5500"
	assertBrandKitStored(t, env, fixtures.VandelayID, form)
}

// The first save makes the starter Templates in the brand. The brand is a starter's style, its logo and
// footer blocks of its document, its website the address of a button; what the render makes of them is
// internal/domain/content/brandkits's.
func TestSiteBrandKitFirstSaveMakesTheStarterTemplates(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.Footer = testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Vandelay Industries, 1 Main St")

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	starters := startersOf(t, env, fixtures.VandelayID)
	names := lo.Map(starters, func(starter *ent.EmailTemplate, _ int) string { return starter.Name })
	assert.Equal(t, starterNames, names)
	for _, starter := range starters {
		assert.Equal(t, string(form.BackgroundColor), starter.Style.BackgroundColor, starter.Name)
		assert.Equal(t, "Verdana, sans-serif", starter.Style.BodyFont, starter.Name)
		assert.Contains(t, starter.Body, string(form.BackgroundColor), "%s is rendered in its style", starter.Name)
		assert.Contains(t, string(starter.Doc), form.LogoURL, "%s carries the logo", starter.Name)
		assert.Contains(t, string(starter.Doc), "Vandelay Industries, 1 Main St", "%s carries the footer", starter.Name)
		assert.NotContains(t, string(starter.Doc), `"https://example.com"`, "%s links no button to a placeholder", starter.Name)
	}
	links := testhelper.JSONValuesOf(t, string(starters[0].Doc), "url")
	assert.Contains(t, links, form.WebsiteURL, "the welcome's button links to the website")
}

// Editing the Brand kit makes no Template and never changes what is already written (ADR 0003, ADR
// 0040): Acme holds Templates, Broadcasts and Automations.
func TestSiteBrandKitLaterSaveChangesNoMessageAlreadyWritten(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	acme := scoped.New(env.DB, fixtures.AcmeID)
	templates := asText(t, acme.EmailTemplate().Query().Order(ent.Asc(emailtemplate.FieldID)).AllX(t.Context()))
	variants := asText(t, acme.BroadcastVariant().Query().Order(ent.Asc(broadcastvariant.FieldID)).AllX(t.Context()))
	versions := asText(t, acme.AutomationVersion().Query().Order(ent.Asc(automationversion.FieldID)).AllX(t.Context()))

	kit, err := john.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.AccentColor), kit.AccentColor)
	templatesAfter := asText(t, acme.EmailTemplate().Query().Order(ent.Asc(emailtemplate.FieldID)).AllX(t.Context()))
	variantsAfter := asText(t, acme.BroadcastVariant().Query().Order(ent.Asc(broadcastvariant.FieldID)).AllX(t.Context()))
	versionsAfter := asText(t, acme.AutomationVersion().Query().Order(ent.Asc(automationversion.FieldID)).AllX(t.Context()))
	assert.Equal(t, templates, templatesAfter)
	assert.Equal(t, variants, variantsAfter)
	assert.Equal(t, versions, versionsAfter)
	assertBrandKitStored(t, env, fixtures.AcmeID, form)
}

// asText is each stored row as JSON, every field of it but a secret.
func asText[R any](t *testing.T, rows []R) []string {
	t.Helper()
	return lo.Map(rows, func(row R, _ int) string {
		text, err := json.Marshal(row)
		require.NoError(t, err)
		return string(text)
	})
}

func TestSiteBrandKitFirstSaveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.VandelayID, "brand_kit.create", "brand_kit.update")
	actions := lo.Map(entries, func(entry *events.AuditEntry, _ int) auditaction.Action { return entry.Action })
	assert.Equal(t, []auditaction.Action{"brand_kit.create"}, actions)
}

// A later save is audited with what it changed: here the text color alone.
func TestSiteBrandKitLaterSaveIsAuditedWithItsDiff(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := initechKitForm()
	form.TextColor = "#000000"

	_, err := olga.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.InitechID, "brand_kit.create", "brand_kit.update")
	diffs := lo.Map(entries, func(entry *events.AuditEntry, _ int) map[string]any { return entry.Diff })
	assert.Equal(t, []map[string]any{{"text_color": map[string]any{"from": "#1d1d1f", "to": "#000000"}}}, diffs)
}

// initechKitForm is the form of Initech's Brand kit as the fixtures store it: what its editor sends back
// when nothing was changed.
func initechKitForm() *siteapi.SiteSaveBrandKitInput {
	return &siteapi.SiteSaveBrandKitInput{
		AccentColor: "#0a7d5a", TextColor: "#1d1d1f", BackgroundColor: "#fafafa", ButtonTextColor: "#ffffff", ButtonRadius: 8,
		HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif",
		LogoURL: "https://cdn.initech.test/logo.png", WebsiteURL: "https://www.initech.test",
		Footer: testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Initech, 4120 Freidrich Lane"),
	}
}

// An admin saves the Brand kit too.
func TestSiteBrandKitSaveByAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := fakeBrandKitForm(gofakeit.New(1))

	kit, err := ada.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.AccentColor), kit.AccentColor)
	assertBrandKitStored(t, env, fixtures.InitechID, form)
}

// A member may not save it, and someone outside the Workspace finds none: the stored kit stays as it was.
func TestSiteBrandKitSaveIsRefusedToAnyoneButAnOwnerOrAnAdmin(t *testing.T) {
	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"a member":    {fixtures.InitechMemberMaxEmail, http.StatusForbidden},
		"an outsider": {fixtures.OutsiderOscarEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
			form := fakeBrandKitForm(gofakeit.New(1))
			before := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitInitechID)

			_, err := actor.SiteBrandKitSave(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitInitechID)
			assert.Equal(t, before.String(), stored.String())
		})
	}
}

// A URL that cannot be written into a message is refused on its field, and nothing is stored. A color or
// a font is held by the contract's own pattern.
func TestSiteBrandKitSaveRefusesAURLThatCannotBeWrittenIntoAMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		field, url string
	}{
		"a logo that is a script":     {"logoUrl", "javascript:alert(1)"},
		"a logo with a quote":         {"logoUrl", `https://x.test/a" onerror="b`},
		"a logo with Liquid":          {"logoUrl", "https://x.test/{{ a }}"},
		"a website on http":           {"websiteUrl", "http://vandelay.industries"},
		"a relative website":          {"websiteUrl", "/shop"},
		"a website without a host":    {"websiteUrl", "https:shop"},
		"a website with a quote":      {"websiteUrl", `https://x.test/a" onclick="b`},
		"a website with a Liquid tag": {"websiteUrl", "https://{{ host }}"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
			params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
			form := fakeBrandKitForm(gofakeit.New(1))
			*map[string]*string{"logoUrl": &form.LogoURL, "websiteUrl": &form.WebsiteURL}[tc.field] = tc.url

			_, err := art.SiteBrandKitSave(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, slices.Collect(maps.Keys(refusal.Fields)))
			kits := scoped.New(env.DB, fixtures.VandelayID).BrandKit().Query().IDsX(t.Context())
			assert.Empty(t, kits, "a refused save stores nothing")
		})
	}
}

// A footer that is not the editor's document is refused under the footer's own field, not a message's doc.
func TestSiteBrandKitSaveRefusesAnInvalidFooterOnItsOwnField(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.Footer = append(form.Footer, siteapi.EmailBlock{"type": jx.Raw(`"carousel"`)})

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"footer[1].type"}, slices.Collect(maps.Keys(refusal.Fields)))
	kits := scoped.New(env.DB, fixtures.VandelayID).BrandKit().Query().IDsX(t.Context())
	assert.Empty(t, kits)
}

// Liquid typed into the footer's text is refused on its path (ADR 0391).
func TestSiteBrandKitSaveRefusesLiquidTypedIntoTheFooter(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.Footer = testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hi {{ first_name }}")

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields["footer[0].content[0].text"], "insert a variable instead")
	kits := scoped.New(env.DB, fixtures.VandelayID).BrandKit().Query().IDsX(t.Context())
	assert.Empty(t, kits)
}

// A footer whose link holds Liquid that cannot be rendered is refused where it is written, under the
// footer's field with the reason. A refused first save (Vandelay has no kit) stores nothing and makes no
// starter Template.
func TestSiteBrandKitFirstSaveRefusesAFooterWhoseLiquidCannotBeRendered(t *testing.T) {
	for name, tc := range map[string]struct {
		href, reason string
	}{
		"an unclosed tag":   {"https://example.com/{% if x %}", `unterminated "if" block`},
		"an unknown filter": {"{{ unsubscribe_url | nofilter }}", `undefined filter "nofilter"`},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
			params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
			form := fakeBrandKitForm(gofakeit.New(1))
			form.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.LinkBlocks(tc.href))

			_, err := art.SiteBrandKitSave(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{"footer"}, slices.Collect(maps.Keys(refusal.Fields)))
			assert.Contains(t, refusal.Fields["footer"], tc.reason)
			kits := scoped.New(env.DB, fixtures.VandelayID).BrandKit().Query().IDsX(t.Context())
			assert.Empty(t, kits)
			templates := templateIDsOf(t, env, fixtures.VandelayID)
			assert.Equal(t, []int64{fixtures.TemplateVandelayID}, templates)
		})
	}
}

// A later save is held to the same rule, and leaves the stored kit as it was.
func TestSiteBrandKitLaterSaveRefusesAFooterWhoseLiquidCannotBeRendered(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.LinkBlocks("https://example.com/{% if x %}"))
	before := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitInitechID)

	_, err := olga.SiteBrandKitSave(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields["footer"], `unterminated "if" block`)
	stored := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitInitechID)
	assert.Equal(t, before.String(), stored.String())
}

// The footer is a document of Email blocks (ADR 0255). One lacking a footer tag is saved with the warning
// a message gets, and a tag's name as text is no tag.
func TestSiteBrandKitSaveStoresTheFooterWithItsWarnings(t *testing.T) {
	bothMissing := []siteapi.LintCode{siteapi.LintCodeMissingUnsubscribeURL, siteapi.LintCodeMissingPostalAddress}
	for name, tc := range map[string]struct {
		footer string
		want   []siteapi.LintCode
	}{
		"the default footer":        {string(brandkits.DefaultFooter()), []siteapi.LintCode{}},
		"both tags":                 {testhelper.VariableBlocks("", "unsubscribe_url", "postal_address_line"), []siteapi.LintCode{}},
		"no tag":                    {testhelper.ParagraphBlocks("Initech, 1 Main St"), bothMissing},
		"the names of tags as text": {testhelper.ParagraphBlocks("Write unsubscribe_url and postal_address here"), bothMissing},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
			form := fakeBrandKitForm(gofakeit.New(1))
			form.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, tc.footer)

			kit, err := olga.SiteBrandKitSave(t.Context(), form, params)

			require.NoError(t, err)
			sent, footer := decodedDocument(t, form.Footer), decodedDocument(t, kit.Footer)
			assert.Equal(t, sent, footer)
			assert.Equal(t, tc.want, lintCodes(kit.FooterWarnings))
			assertBrandKitStored(t, env, fixtures.InitechID, form)
		})
	}
}

// A save of no footer is the default footer again.
func TestSiteBrandKitSaveWithoutAFooterAnswersTheDefaultOne(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.Footer = []siteapi.EmailBlock{}

	kit, err := olga.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	want := testhelper.Blocks[[]siteapi.EmailBlock](t, string(brandkits.DefaultFooter()))
	assert.Equal(t, want, kit.Footer)
	assert.Empty(t, kit.FooterWarnings)
	stored := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitInitechID)
	assert.Empty(t, stored.Footer, "none is stored, which is the default footer")
	assert.Equal(t, string(form.AccentColor), stored.AccentColor)
}

// The frontend sends the fonts, the logo and the website as typed (ADR 0206): the server stores them
// trimmed, and the starter Templates of the first save link the trimmed website.
func TestSiteBrandKitSaveTakesItsTextsAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.HeadingFont = "  Georgia, serif "
	form.BodyFont = "Verdana, sans-serif  "
	form.LogoURL = " https://cdn.example.com/logo.png\t"
	form.WebsiteURL = "  https://vandelay.industries/shop "

	kit, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Georgia, serif", kit.HeadingFont)
	assert.Equal(t, "Verdana, sans-serif", kit.BodyFont)
	assert.Equal(t, "https://cdn.example.com/logo.png", kit.LogoURL)
	assert.Equal(t, "https://vandelay.industries/shop", kit.WebsiteURL)
	form.HeadingFont, form.BodyFont = "Georgia, serif", "Verdana, sans-serif"
	form.LogoURL, form.WebsiteURL = "https://cdn.example.com/logo.png", "https://vandelay.industries/shop"
	assertBrandKitStored(t, env, fixtures.VandelayID, form)
	starters := startersOf(t, env, fixtures.VandelayID)
	names := lo.Map(starters, func(starter *ent.EmailTemplate, _ int) string { return starter.Name })
	require.Equal(t, starterNames, names)
	assert.Contains(t, string(starters[0].Doc), `"url": "https://vandelay.industries/shop"`)
}

// A picture of the image library is the Brand kit's logo by its address, as any picture is.
func TestSiteBrandKitSaveTakesAnUploadedLogo(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeBrandKitForm(gofakeit.New(1))
	form.LogoURL = fixtures.ImageAcmeLogoURL

	kit, err := john.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.ImageAcmeLogoURL, kit.LogoURL)
	assertBrandKitStored(t, env, fixtures.AcmeID, form)
}

// bodiesOfResources are the rendered bodies of the Templates of an answer, by id.
func bodiesOfResources(templates []siteapi.SiteEmailTemplateResource) map[int64]string {
	return lo.SliceToMap(templates, func(template siteapi.SiteEmailTemplateResource) (int64, string) {
		return testhelper.Key(template.ID), template.Body
	})
}

// bodiesOfStored are the rendered bodies of stored Templates, by id.
func bodiesOfStored(templates []*ent.EmailTemplate) map[int64]string {
	return lo.SliceToMap(templates, func(template *ent.EmailTemplate) (int64, string) { return template.ID, template.Body })
}

// Recreating makes new starters in the saved brand beside the Templates there are, and rewrites none.
func TestSiteBrandKitRecreateMakesNewStartersInTheSavedBrand(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: eid(fixtures.InitechID)}

	starters, err := olga.SiteBrandKitRecreateStarterTemplates(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(starters, func(starter siteapi.SiteEmailTemplateResource, _ int) string { return starter.Name })
	require.Equal(t, starterNames, names)
	for _, starter := range starters {
		assert.Equal(t, siteapi.HexColor("#fafafa"), starter.Style.BackgroundColor, starter.Name)
		assert.Contains(t, starter.Body, "Initech, 4120 Freidrich Lane", starter.Name)
	}
	assert.Contains(t, starters[3].Body, `href="https://www.initech.test"`, "the button links to the kit's website")
	stored := startersOf(t, env, fixtures.InitechID)
	assert.Equal(t, bodiesOfResources(starters), bodiesOfStored(stored))
}

// A Workspace that has Templates with the starters' names gets another set, and keeps its own: Acme's
// Welcome and Receipt.
func TestSiteBrandKitRecreateLeavesTheTemplatesThereAre(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: eid(fixtures.AcmeID)}
	acme := scoped.New(env.DB, fixtures.AcmeID)
	before := asText(t, acme.EmailTemplate().Query().Order(ent.Asc(emailtemplate.FieldID)).AllX(t.Context()))

	starters, err := john.SiteBrandKitRecreateStarterTemplates(t.Context(), params)

	require.NoError(t, err)
	made := lo.Map(starters, func(starter siteapi.SiteEmailTemplateResource, _ int) int64 { return testhelper.Key(starter.ID) })
	kept := asText(t, acme.EmailTemplate().Query().Where(emailtemplate.IDNotIn(made...)).Order(ent.Asc(emailtemplate.FieldID)).AllX(t.Context()))
	assert.Equal(t, before, kept)
	added := acme.EmailTemplate().Query().Where(emailtemplate.IDIn(made...)).Order(ent.Asc(emailtemplate.FieldID)).AllX(t.Context())
	names := lo.Map(added, func(starter *ent.EmailTemplate, _ int) string { return starter.Name })
	assert.Equal(t, starterNames, names)
}

// The button of a starter made from a Brand kit without a website (Acme's) keeps a placeholder, whose host
// is reserved, so the message is warned about (ADR 0188; lint_hosts_test.go of internal/kernel/emailrender).
func TestSiteBrandKitRecreateLinksAPlaceholderWithoutAWebsite(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: eid(fixtures.AcmeID)}

	starters, err := john.SiteBrandKitRecreateStarterTemplates(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(starters, func(starter siteapi.SiteEmailTemplateResource, _ int) string { return starter.Name })
	require.Equal(t, starterNames, names)
	assert.Contains(t, starters[3].Body, `href="https://example.com"`)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(starters[3].ID))
	assert.Equal(t, starters[3].Body, stored.Body)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
}

// There is nothing to make the starters of before the first save (Vandelay), and a member may not make them.
func TestSiteBrandKitRecreateIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		status      int
	}{
		"without a saved kit": {fixtures.VandelayOwnerArtEmail, fixtures.VandelayID, http.StatusBadRequest},
		"to a member":         {fixtures.InitechMemberMaxEmail, fixtures.InitechID, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: eid(tc.workspaceID)}

			_, err := actor.SiteBrandKitRecreateStarterTemplates(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			starters := startersOf(t, env, tc.workspaceID)
			assert.Empty(t, starters)
		})
	}
}
