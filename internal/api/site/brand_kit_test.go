package site_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func brandKitInput() *siteapi.SiteSaveBrandKitInput {
	return &siteapi.SiteSaveBrandKitInput{
		AccentColor:     "#FF5500",
		TextColor:       "#102030",
		BackgroundColor: "#f0f4f8",
		HeadingFont:     "Georgia, serif",
		BodyFont:        "Verdana, sans-serif",
		LogoURL:         "https://cdn.example.com/logo.png",
		WebsiteURL:      "https://vandelay.industries/shop",
		ButtonTextColor: "#fefefe",
		ButtonRadius:    12,
		Footer:          footerOf("Vandelay Industries, 1 Main St"),
	}
}

// footerOf is a footer of one paragraph of text, as the console sends it.
func footerOf(text string) []siteapi.EmailBlock {
	return []siteapi.EmailBlock{{
		"type":    jx.Raw(`"paragraph"`),
		"content": jx.Raw(`[{"type":"text","text":` + strconv.Quote(text) + `,"styles":{}}]`),
	}}
}

// saveBrandKit saves in as the Brand kit of the Workspace.
func saveBrandKit(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, in *siteapi.SiteSaveBrandKitInput) *siteapi.BrandKitResource {
	t.Helper()
	// test writes: the Brand kit save is the operation under test: every caller asserts what it stores, the templates it makes, its refusal or its authors
	res, err := c.SiteBrandKitSave(t.Context(), in, siteapi.SiteBrandKitSaveParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return res
}

func getBrandKit(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.BrandKitResource {
	t.Helper()
	res, err := c.SiteBrandKitGet(t.Context(), siteapi.SiteBrandKitGetParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	kit := res
	return kit
}

func TestSiteBrandKitIsTheDefaultsUntilItsFirstSave(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.False(t, kit.Saved)
	assert.NotEmpty(t, kit.AccentColor)
	assert.NotEqual(t, "#cc0000", kit.AccentColor, "another Workspace's Brand kit is never shown")
	assert.True(t, kit.UpdatedAt.Null)

	saved := saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), brandKitInput())
	assert.True(t, saved.Saved)
	assert.Equal(t, "#ff5500", saved.AccentColor, "colors are stored in lower case")
	assert.Equal(t, int32(12), saved.ButtonRadius)
	assert.Equal(t, "https://vandelay.industries/shop", saved.WebsiteURL)

	again := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.Equal(t, *saved, *again)
}

func TestSiteBrandKitFirstSaveMakesTheStarterTemplatesAndLaterSavesDoNot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.VandelayID)
	before := s.EmailTemplate().Query().IDsX(ctx)
	lastBefore := s.EmailTemplate().Query().Order(ent.Desc(emailtemplate.FieldID)).FirstX(ctx).ID

	saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), brandKitInput())

	starters := s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore)).Order(ent.Asc(emailtemplate.FieldID)).AllX(ctx)
	names := make([]string, 0, len(starters))
	for _, tpl := range starters {
		names = append(names, tpl.Name)
		// The brand is the starter's style, its logo and footer blocks of its document; what the
		// render makes of them is internal/domain/content/brandkits's.
		assert.NotEmpty(t, tpl.Doc, "%s is written as a document", tpl.Name)
		assert.Equal(t, "#f0f4f8", tpl.Style.BackgroundColor, "%s carries the background", tpl.Name)
		assert.Equal(t, "Verdana, sans-serif", tpl.Style.BodyFont, "%s carries the body font", tpl.Name)
		assert.Contains(t, tpl.Body, "#f0f4f8", "%s is rendered in its style", tpl.Name)
		assert.Contains(t, string(tpl.Doc), "https://cdn.example.com/logo.png", "%s carries the logo", tpl.Name)
		assert.Contains(t, string(tpl.Doc), "Vandelay Industries, 1 Main St", "%s carries the footer", tpl.Name)
		assert.NotContains(t, string(tpl.Doc), "example.com\"", "%s links no button to a placeholder", tpl.Name)
	}
	require.ElementsMatch(t, []string{"Welcome", "Receipt", "Digest", "One button"}, names)
	welcome := s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore), emailtemplate.Name("Welcome")).OnlyX(ctx)
	assert.Contains(t, string(welcome.Doc), `"url": "https://vandelay.industries/shop"`, "the button links to the Brand kit's website")

	changed := brandKitInput()
	changed.AccentColor = "#00aa00"
	saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), changed)

	starterIDs := lo.Map(starters, func(tpl *ent.EmailTemplate, _ int) int64 { return tpl.ID })
	after := s.EmailTemplate().Query().IDsX(ctx)
	assert.ElementsMatch(t, append(before, starterIDs...), after, "a later save makes no Template")
	changedKit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.Equal(t, "#00aa00", changedKit.AccentColor)
	for _, tpl := range s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore)).AllX(ctx) {
		assert.Equal(t, "#ff5500", tpl.Style.AccentColor, "the starters keep the brand they were made in")
	}
}

func TestSiteBrandKitSaveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), brandKitInput())
	changed := brandKitInput()
	changed.TextColor = "#000000"
	saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), changed)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Action })
	updates := lo.Filter(entries, func(entry *events.AuditEntry, _ int) bool { return entry.Action == "brand_kit.update" })
	assert.Contains(t, actions, "brand_kit.create")
	require.NotEmpty(t, updates)
	update := updates[len(updates)-1]
	assert.Equal(t, map[string]any{"text_color": map[string]any{"from": "#102030", "to": "#000000"}}, update.Diff)
}

func TestSiteBrandKitRecreateMakesNewStartersInTheSavedBrandAndTouchesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	before := s.EmailTemplate().Query().IDsX(ctx)

	made, err := c.SiteBrandKitRecreateStarterTemplates(ctx, siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	names := lo.Map(made, func(tpl siteapi.SiteEmailTemplateResource, _ int) string { return tpl.Name })
	require.ElementsMatch(t, []string{"Welcome", "Receipt", "Digest", "One button"}, names)
	for _, tpl := range made {
		stored, err := s.EmailTemplate().Get(ctx, testhelper.Key(tpl.ID))
		require.NoError(t, err)
		assert.Equal(t, siteapi.HexColor("#fafafa"), tpl.Style.BackgroundColor, "made in Initech's brand")
		assert.Contains(t, string(stored.Doc), "Initech, 4120 Freidrich Lane")
	}
	buttonTemplate, found := lo.Find(made, func(tpl siteapi.SiteEmailTemplateResource) bool { return tpl.Name == "One button" })
	require.True(t, found)
	button, err := s.EmailTemplate().Get(ctx, testhelper.Key(buttonTemplate.ID))
	require.NoError(t, err)
	assert.Contains(t, string(button.Doc), `"url": "https://www.initech.test"`, "the button links to the saved Brand kit's website")
	idsOf := func(tpl siteapi.SiteEmailTemplateResource, _ int) int64 { return testhelper.Key(tpl.ID) }
	expected := slices.Concat(before, lo.Map(made, idsOf))
	storedIDs := s.EmailTemplate().Query().IDsX(ctx)
	assert.ElementsMatch(t, expected, storedIDs)

	// Recreating again adds another set and still rewrites nothing.
	additional, err := c.SiteBrandKitRecreateStarterTemplates(ctx, siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	moreNames := lo.Map(additional, func(tpl siteapi.SiteEmailTemplateResource, _ int) string { return tpl.Name })
	assert.ElementsMatch(t, names, moreNames)
	storedIDs = s.EmailTemplate().Query().IDsX(ctx)
	assert.ElementsMatch(t, append(expected, lo.Map(additional, idsOf)...), storedIDs)
}

func TestSiteBrandKitRecreateNeedsASavedBrandKit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	_, err := c.SiteBrandKitRecreateStarterTemplates(t.Context(), siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Editing the Brand kit never changes what is already written (ADR 0003, ADR 0040).
func TestSiteBrandKitEditChangesNoMessageAlreadyWritten(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	_, err := c.SiteBrandKitRecreateStarterTemplates(ctx, siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)

	type snapshot struct {
		templates  map[int64]string
		broadcasts map[int64]string
		automation map[int64]string
	}
	take := func() snapshot {
		snap := snapshot{templates: map[int64]string{}, broadcasts: map[int64]string{}, automation: map[int64]string{}}
		for _, tpl := range s.EmailTemplate().Query().AllX(ctx) {
			snap.templates[tpl.ID] = tpl.Body + string(tpl.Doc)
		}
		for _, b := range s.Broadcast().Query().AllX(ctx) {
			snap.broadcasts[b.ID] = *b.Body
		}
		for _, v := range s.AutomationVersion().Query().AllX(ctx) {
			snap.automation[v.ID] = testhelper.Document(t, v.Steps)
		}
		return snap
	}
	before := take()
	require.NotEmpty(t, before.broadcasts)
	require.NotEmpty(t, before.automation)

	changed := brandKitInput()
	changed.LogoURL = ""
	changed.Footer = []siteapi.EmailBlock{}
	saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.InitechID), changed)

	assert.Equal(t, before, take())
}

func TestSiteBrandKitIsReadByEveryMemberAndWrittenByOwnersAndAdmins(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	kit := getBrandKit(t, member, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.True(t, kit.Saved)
	assert.Equal(t, "#0a7d5a", kit.AccentColor)
	_, err := member.SiteBrandKitSave(ctx, brandKitInput(), siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = member.SiteBrandKitRecreateStarterTemplates(ctx, siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	unchanged := getBrandKit(t, member, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.Equal(t, "#0a7d5a", unchanged.AccentColor, "a refused save changes nothing")

	saveBrandKit(t, env.SiteActor(t, fixtures.InitechAdminAdaEmail), testhelper.EID[siteapi.EntityID](fixtures.InitechID), brandKitInput())
	saveBrandKit(t, env.SiteActor(t, fixtures.InitechOwnerOlgaEmail), testhelper.EID[siteapi.EntityID](fixtures.InitechID), brandKitInput())
}

func TestSiteBrandKitIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)

	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err := outsider.SiteBrandKitGet(t.Context(), siteapi.SiteBrandKitGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = outsider.SiteBrandKitSave(t.Context(), brandKitInput(), siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	owner := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	saveBrandKit(t, owner, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), brandKitInput())
	globex := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitGlobexID)
	assert.Equal(t, "#cc0000", globex.AccentColor, "saving Acme's kit leaves Globex's alone")
}

// A color or a font the contract's pattern refuses is a 400 of the decoder; a URL or a footer the
// module refuses is a 400.
func TestSiteBrandKitRefusesAValueThatCannotBeWrittenIntoAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	for name, tc := range map[string]struct {
		status int
		mutate func(*siteapi.SiteSaveBrandKitInput)
	}{
		"color is a name":      {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.AccentColor = "red" }},
		"color breaks out":     {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.TextColor = "#fff;background:url(x)" }},
		"font has a semicolon": {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.HeadingFont = "Arial; color: red" }},
		"font imports":         {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.BodyFont = "Arial, url(//evil)" }},
		"logo is javascript":   {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.LogoURL = "javascript:alert(1)" }},
		"logo has a quote":     {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.LogoURL = `https://x.test/a" onerror="b` }},
		"logo is liquid":       {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.LogoURL = "https://x.test/{{ a }}" }},
		"website is http":      {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.WebsiteURL = "http://vandelay.industries" }},
		"website is relative":  {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.WebsiteURL = "/shop" }},
		"website has no host":  {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.WebsiteURL = "https:shop" }},
		"website has a quote":  {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.WebsiteURL = `https://x.test/a" onclick="b` }},
		"website is liquid":    {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) { in.WebsiteURL = "https://{{ host }}" }},
		"footer is not blocks": {http.StatusBadRequest, func(in *siteapi.SiteSaveBrandKitInput) {
			in.Footer = []siteapi.EmailBlock{{"type": jx.Raw(`"carousel"`)}}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			in := brandKitInput()
			tc.mutate(in)
			_, err := c.SiteBrandKitSave(t.Context(), in, siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
			testhelper.SiteRefusal(t, err, tc.status)
			kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
			assert.False(t, kit.Saved, "a refused save stores nothing")
		})
	}
}

// The footer is a document of Email blocks (ADR 0255): a save stores it and a read answers it, the
// default footer, with both tags, while the Workspace has set none.
func TestSiteBrandKitSavesAndReadsTheFooterAndAnswersTheDefaultWhileNoneIsSet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	vandelay := testhelper.EID[siteapi.EntityID](fixtures.VandelayID)

	unsaved := getBrandKit(t, c, vandelay)
	defaultJSON := blocksJSON(t, unsaved.DefaultFooter)
	unsavedFooter := blocksJSON(t, unsaved.Footer)
	assert.JSONEq(t, defaultJSON, unsavedFooter, "no footer set: the footer is the default")
	assert.Contains(t, defaultJSON, `{{ unsubscribe_url }}`)
	assert.Contains(t, defaultJSON, `"postal_address"`)

	saved := saveBrandKit(t, c, vandelay, brandKitInput())
	savedFooter := blocksJSON(t, saved.Footer)
	savedDefault := blocksJSON(t, saved.DefaultFooter)
	read := getBrandKit(t, c, vandelay)
	readFooter := blocksJSON(t, read.Footer)
	assert.Contains(t, savedFooter, "Vandelay Industries, 1 Main St")
	assert.JSONEq(t, savedFooter, readFooter, "a read answers the saved footer")
	assert.JSONEq(t, defaultJSON, savedDefault, "the default is still told")

	cleared := brandKitInput()
	cleared.Footer = []siteapi.EmailBlock{}
	again := saveBrandKit(t, c, vandelay, cleared)
	againFooter := blocksJSON(t, again.Footer)
	assert.JSONEq(t, defaultJSON, againFooter, "a save of none is the default again")
}

// A footer lacking a tag is saved with the warning a message gets (ADR 0255), on the save and on every
// read, and the default footer and one with both tags draw none.
func TestSiteBrandKitWarnsOfAFooterLackingATag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	vandelay := testhelper.EID[siteapi.EntityID](fixtures.VandelayID)
	codes := func(kit *siteapi.BrandKitResource) []siteapi.LintCode {
		return lo.Map(kit.FooterWarnings, func(f siteapi.LintFinding, _ int) siteapi.LintCode { return f.Code })
	}
	unsaved := getBrandKit(t, c, vandelay)
	assert.Empty(t, codes(unsaved), "the default footer carries both tags")

	saved := saveBrandKit(t, c, vandelay, brandKitInput())
	read := getBrandKit(t, c, vandelay)

	want := []siteapi.LintCode{siteapi.LintCodeMissingUnsubscribeURL, siteapi.LintCodeMissingPostalAddress}
	assert.ElementsMatch(t, want, codes(saved))
	assert.ElementsMatch(t, want, codes(read))

	named := brandKitInput()
	named.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Write unsubscribe_url and postal_address here"))
	mentioned := saveBrandKit(t, c, vandelay, named)
	assert.ElementsMatch(t, want, codes(mentioned), "a tag's name as text is no tag")

	cleared := brandKitInput()
	cleared.Footer = []siteapi.EmailBlock{}
	again := saveBrandKit(t, c, vandelay, cleared)
	assert.Empty(t, codes(again))
}

// A footer that is not the editor's document is refused on the footer's own field, with every reason.
func TestSiteBrandKitRefusesAnInvalidFooterOnItsOwnField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	in := brandKitInput()
	in.Footer = []siteapi.EmailBlock{
		{"type": jx.Raw(`"paragraph"`), "content": jx.Raw(`[{"type":"text","text":"ok","styles":{}}]`)},
		{"type": jx.Raw(`"carousel"`)},
	}

	_, err := c.SiteBrandKitSave(t.Context(), in, siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	require.NotEmpty(t, problem.Fields)
	for field := range problem.Fields {
		assert.Truef(t, strings.HasPrefix(field, "footer"), "refused under %q, not a message's doc", field)
	}
}

// A footer whose Liquid cannot be rendered is refused where it is written, under the footer's field
// with the reason, on the first save of a kit (Vandelay has none) and on a later one (Initech). The
// refused save stores nothing and makes no starter Template.
func TestSiteBrandKitRefusesAFooterWhoseLiquidCannotBeRendered(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner     string
		workspace int64
		footer    string
		reason    string
	}{
		"unclosed tag, first save":   {fixtures.VandelayOwnerArtEmail, fixtures.VandelayID, "Bye {% if x %}", `unterminated "if" block`},
		"unclosed tag, later save":   {fixtures.InitechOwnerOlgaEmail, fixtures.InitechID, "Bye {% if x %}", `unterminated "if" block`},
		"unknown filter, first save": {fixtures.VandelayOwnerArtEmail, fixtures.VandelayID, "{{ unsubscribe_url | nofilter }}", `undefined filter "nofilter"`},
		"unknown filter, later save": {fixtures.InitechOwnerOlgaEmail, fixtures.InitechID, "{{ unsubscribe_url | nofilter }}", `undefined filter "nofilter"`},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			c := env.SiteActor(t, tc.owner)
			workspaceID := testhelper.EID[siteapi.EntityID](tc.workspace)
			s := env.DB.Scoped(tc.workspace)
			before := getBrandKit(t, c, workspaceID)
			templatesBefore := s.EmailTemplate().Query().IDsX(ctx)
			in := brandKitInput()
			in.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks(tc.footer))

			_, err := c.SiteBrandKitSave(ctx, in, siteapi.SiteBrandKitSaveParams{WorkspaceID: workspaceID})

			problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			refused := slices.Collect(maps.Keys(problem.Fields))
			assert.ElementsMatch(t, []string{"footer"}, refused)
			assert.Contains(t, problem.Fields["footer"], tc.reason)
			after := getBrandKit(t, c, workspaceID)
			assert.Equal(t, before, after, "a refused save stores nothing")
			templatesAfter := s.EmailTemplate().Query().IDsX(ctx)
			assert.ElementsMatch(t, templatesBefore, templatesAfter, "a refused save makes no starter Template")
		})
	}
}

// Liquid that renders saves: the default footer, both footer tags, and a condition around a tag.
func TestSiteBrandKitSavesAFooterWhoseLiquidRenders(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	initech := testhelper.EID[siteapi.EntityID](fixtures.InitechID)
	defaults := getBrandKit(t, c, initech)

	for name, footer := range map[string][]siteapi.EmailBlock{
		"default footer": defaults.DefaultFooter,
		"both footer tags": testhelper.Blocks[[]siteapi.EmailBlock](t,
			testhelper.ParagraphBlocks("{{ unsubscribe_url }} {{ postal_address_line }}")),
		"condition around a tag": testhelper.Blocks[[]siteapi.EmailBlock](t,
			testhelper.ParagraphBlocks("{% if first_name %}{{ unsubscribe_url }}{% endif %} {{ postal_address }}")),
	} {
		t.Run(name, func(t *testing.T) {
			in := brandKitInput()
			in.Footer = footer

			saved := saveBrandKit(t, c, initech, in)

			want := blocksJSON(t, footer)
			got := blocksJSON(t, saved.Footer)
			assert.JSONEq(t, want, got)
		})
	}
}

// blocksJSON is a document as one comparable string.
func blocksJSON(t *testing.T, doc []siteapi.EmailBlock) string {
	t.Helper()
	raw, err := json.Marshal(doc)
	require.NoError(t, err)
	return string(raw)
}

// The console sends the fonts, the logo and the website as typed (ADR 0206): the server stores them
// trimmed, and the starter Templates of the first save link the trimmed website.
func TestSiteBrandKitTakesItsTextsAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.VandelayID)
	lastBefore := s.EmailTemplate().Query().Order(ent.Desc(emailtemplate.FieldID)).FirstX(ctx).ID

	in := brandKitInput()
	in.HeadingFont = "  Georgia, serif "
	in.BodyFont = "Verdana, sans-serif  "
	in.LogoURL = " https://cdn.example.com/logo.png\t"
	in.WebsiteURL = "  https://vandelay.industries/shop "
	saved := saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), in)

	assert.Equal(t, "Georgia, serif", saved.HeadingFont)
	assert.Equal(t, "Verdana, sans-serif", saved.BodyFont)
	assert.Equal(t, "https://cdn.example.com/logo.png", saved.LogoURL)
	assert.Equal(t, "https://vandelay.industries/shop", saved.WebsiteURL)
	read := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.Equal(t, *saved, *read)
	welcome := s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore), emailtemplate.Name("Welcome")).OnlyX(ctx)
	assert.Contains(t, string(welcome.Doc), `"url": "https://vandelay.industries/shop"`)
}

// imageSources is the addresses of the pictures doc shows, in document order.
func imageSources(t *testing.T, doc []siteapi.EmailBlock) []string {
	t.Helper()
	raw, err := json.Marshal(doc)
	require.NoError(t, err)
	type block struct {
		Type     string         `json:"type"`
		Props    map[string]any `json:"props"`
		Children []block        `json:"children"`
	}
	var blocks []block
	require.NoError(t, json.Unmarshal(raw, &blocks))
	var srcs []string
	var walk func(b block)
	walk = func(b block) {
		if b.Type == "image" {
			src, _ := b.Props["url"].(string)
			srcs = append(srcs, src)
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	for _, b := range blocks {
		walk(b)
	}
	return srcs
}

// A logo uploaded to the image library is the Brand kit's logo by its address: the kit takes the
// upload's address as it takes any picture's, and a starter Template made from the kit opens with
// that picture.
func TestSiteBrandKitLogoIsAnUploadedPicture(t *testing.T) {
	env := testhelper.Setup(t)
	art := uploader(t, env, fixtures.VandelayOwnerArtEmail)
	ctx := t.Context()
	logo, err := art.SiteImagesCreate(ctx,
		siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2, 2))},
		siteapi.SiteImagesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	require.NoError(t, err)

	in := brandKitInput()
	in.LogoURL = logo.URL
	saved := saveBrandKit(t, art, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), in)
	assert.Equal(t, logo.URL, saved.LogoURL)

	list, err := art.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID), Search: siteapi.NewOptString("Welcome")})
	require.NoError(t, err)
	starter, ok := lo.Find(list.Items, func(tpl siteapi.SiteEmailTemplateResource) bool { return tpl.Name == "Welcome" })
	require.True(t, ok, "the first save made the Welcome starter")
	welcome, err := art.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID), TemplateID: starter.ID})
	require.NoError(t, err)
	require.NotNil(t, welcome.Doc)
	pictures := imageSources(t, welcome.Doc)
	served := fetch(t, env, logo.URL)

	assert.Equal(t, []string{logo.URL}, pictures)
	assert.Equal(t, http.StatusOK, served.status, "the logo's address serves the picture")
}

// The starter Templates have nothing to warn about (ADR 0188): made from a Brand kit with a website
// their buttons link there, and without one the button keeps a placeholder, which is warned about.
func TestSiteBrandKitStartersWarnOnlyOfAButtonWithoutAWebsite(t *testing.T) {
	for _, tc := range []struct {
		website string
		button  []siteapi.LintCode
	}{
		{"https://vandelay.industries", []siteapi.LintCode{}},
		{"", []siteapi.LintCode{siteapi.LintCodeReservedHost}},
	} {
		t.Run("website "+tc.website, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
			ctx := t.Context()
			// The default colors and fonts, no logo, no footer (the default one) and the website of the case.
			defaults := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
			in := &siteapi.SiteSaveBrandKitInput{
				AccentColor: siteapi.HexColor(defaults.AccentColor), TextColor: siteapi.HexColor(defaults.TextColor),
				BackgroundColor: siteapi.HexColor(defaults.BackgroundColor), HeadingFont: siteapi.FontFamily(defaults.HeadingFont),
				BodyFont: siteapi.FontFamily(defaults.BodyFont), ButtonTextColor: siteapi.HexColor(defaults.ButtonTextColor),
				ButtonRadius: defaults.ButtonRadius, WebsiteURL: tc.website, Footer: []siteapi.EmailBlock{},
			}
			s := env.DB.Scoped(fixtures.VandelayID)
			lastBefore := s.EmailTemplate().Query().Order(ent.Desc(emailtemplate.FieldID)).FirstX(ctx).ID

			saveBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID), in)

			warned := map[string][]siteapi.LintCode{}
			for _, id := range s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore)).IDsX(ctx) {
				starter, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID), TemplateID: testhelper.EID[siteapi.EntityID](id)})
				require.NoError(t, err)
				got := lo.Map(starter.Warnings, func(f siteapi.LintFinding, _ int) siteapi.LintCode { return f.Code })
				warned[starter.Name] = got
			}
			none := []siteapi.LintCode{}
			assert.Equal(t, map[string][]siteapi.LintCode{
				"Welcome": tc.button, "Receipt": none, "Digest": none, "One button": tc.button,
			}, warned)
		})
	}
}
