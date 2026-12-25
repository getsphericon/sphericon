package staff_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Sign-up items and their Legal documents (ADR 0062) are a core section of the console: every
// test here runs on an Instance without a License key.

// console is the core /ui-staff client of the enrolled fixture Staff member, signed in.
func (h *harness) console(t *testing.T) *staffapi.Client {
	t.Helper()
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
	return h.env.StaffWithToken(t, cookie.Value)
}

// addItem adds a Sign-up item through the console and returns it.
func addItem(t *testing.T, c *staffapi.Client, in staffapi.StaffSignupItemInput) *staffapi.StaffSignupItemResource {
	t.Helper()
	// test writes: adding the sign-up item is the operation under test: every caller asserts what the item asks and shows
	item, err := c.StaffSignUpItemsCreate(t.Context(), &in)
	require.NoError(t, err)
	return item
}

// saveDraft writes the item's draft through the console.
func saveDraft(t *testing.T, c *staffapi.Client, id staffapi.EntityID, markdown string) *staffapi.StaffSignupItemResource {
	t.Helper()
	// test writes: saving the draft is the operation under test: every caller asserts the document it holds or its refusal
	item, err := c.StaffSignUpItemsSaveDraft(t.Context(), &staffapi.StaffLegalDocumentDraftInput{Draft: staffapi.LegalDocumentMarkdown(markdown)}, staffapi.StaffSignUpItemsSaveDraftParams{SignUpItemID: id})
	require.NoError(t, err)
	return item
}

// publish publishes the item's draft under label and returns the answer.
func publish(t *testing.T, c *staffapi.Client, id staffapi.EntityID, label string) (*staffapi.StaffSignupItemResource, error) {
	t.Helper()
	// test writes: publishing the item version is the operation under test: every caller asserts what it publishes or its refusal
	return c.StaffSignUpItemsCreateVersion(t.Context(), &staffapi.StaffLegalDocumentPublishInput{Label: staffapi.LegalDocumentLabel(label)}, staffapi.StaffSignUpItemsCreateVersionParams{SignUpItemID: id})
}

// published publishes the item's draft under label, which must succeed.
func published(t *testing.T, c *staffapi.Client, id staffapi.EntityID, label string) *staffapi.StaffSignupItemResource {
	t.Helper()
	item, err := publish(t, c, id, label)
	require.NoError(t, err)
	return item
}

// visibleItems is what a visitor's sign-up form reads.
func (h *harness) visibleItems(t *testing.T) []siteapi.SiteSignupItem {
	t.Helper()
	res, err := h.env.SiteAnonymous(t).SiteLegalDocumentsSignUpItemsList(t.Context())
	require.NoError(t, err)
	return res.Items
}

// termsVersion is the version the sign-up form shows for the Terms, failing when it shows none.
func (h *harness) termsVersion(t *testing.T) siteapi.LegalDocumentLabel {
	t.Helper()
	item, ok := lo.Find(h.visibleItems(t), func(i siteapi.SiteSignupItem) bool { return string(i.Key) == fixtures.ServiceTermsKey })
	require.True(t, ok, "the form shows the Terms")
	return item.Version
}

// publicDocument is what a visitor reads on the public page of key.
func (h *harness) publicDocument(t *testing.T, key string) (*siteapi.SiteLegalDocument, error) {
	t.Helper()
	return h.env.SiteAnonymous(t).SiteLegalDocumentsGet(t.Context(), siteapi.SiteLegalDocumentsGetParams{Key: siteapi.SignupItemKey(key)})
}

// readDocument is the public page of key, which must be served.
func (h *harness) readDocument(t *testing.T, key string) *siteapi.SiteLegalDocument {
	t.Helper()
	doc, err := h.publicDocument(t, key)
	require.NoError(t, err)
	return doc
}

// refusedFields is the fields a 400 of the console names.
func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	p := refused(t, err)
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// conflictFields is the fields a 409 of the console names: a taken key, label or mailings consent.
func conflictFields(t *testing.T, err error) []string {
	t.Helper()
	p := testhelper.StaffRefusal(t, err, http.StatusConflict, "not a 409")
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// refused is the problem of a 400 the console answered with; anything else fails the test.
func refused(t *testing.T, err error) staffapi.ProblemDetails {
	t.Helper()
	return testhelper.StaffRefusal(t, err, http.StatusBadRequest, "not a 400")
}

// request sends a bodiless request with the given method to the server.
func request(t *testing.T, h http.Handler, method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// The Instance before anyone signed up has no Sign-up item: nothing is asked of a visitor.
func TestWithNoSignupItemsTheAnonymousItemsReadIsEmpty(t *testing.T) {
	h := newHarness(t, testhelper.WithFirstRun())

	items := h.visibleItems(t)

	assert.Empty(t, items)
}

// RetiredOffers is deleted and PartnerOffers has no published version: neither is asked.
func TestTheAnonymousItemsReadHoldsTheItemsInEffectWithAVersionOnly(t *testing.T) {
	h := newHarness(t)

	items := h.visibleItems(t)

	asked := lo.Map(items, func(it siteapi.SiteSignupItem, _ int) siteapi.SignupItemKey { return it.Key })
	// Neither the deleted RetiredOffers nor the unpublished PartnerOffers is among them.
	assert.Equal(t, []siteapi.SignupItemKey{
		siteapi.SignupItemKey(fixtures.ServiceTermsKey), siteapi.SignupItemKey(fixtures.OperatorNewsKey), siteapi.SignupItemKey(fixtures.DataNoticeKey),
	}, asked)
}

func TestAnAddedItemWithoutAPublishedVersionIsListedInTheConsoleButNotToVisitors(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	item := addItem(t, c, staffapi.StaffSignupItemInput{Key: "terms", Title: "Terms of service", Kind: staffapi.SignupItemKindRequiredAcceptance})
	saveDraft(t, c, item.ID, "# Terms")

	assert.EqualValues(t, "terms", item.Key)
	assert.False(t, item.CurrentVersion.Set, "nothing is published yet")
	list, err := c.StaffSignUpItemsList(t.Context())
	require.NoError(t, err)
	listed := list
	added, ok := lo.Find(listed.Items, func(it staffapi.StaffSignupItemResource) bool { return it.Key == "terms" })
	require.True(t, ok, "the added item is listed")
	assert.EqualValues(t, "Terms of service", added.Title)
	asked := h.askedKeys(t)
	assert.NotContains(t, asked, siteapi.SignupItemKey("terms"), "an item without a published version is not asked")
	testhelper.SiteRefusal(t, testhelper.ErrOf(h.publicDocument(t, "terms")), http.StatusNotFound, "a draft has no public page")
}

// The acceptance path of #736: a Staff member without a License key adds an item, writes a draft,
// publishes it, and the anonymous reads return it.
func TestAPublishedItemIsAskedAndItsDocumentIsReadAnonymously(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	notice := addItem(t, c, staffapi.StaffSignupItemInput{Key: "privacy-notice", Title: "Privacy notice", Kind: staffapi.SignupItemKindNotice})
	saveDraft(t, c, notice.ID, "# Privacy\n\nWe keep your address.")

	item := published(t, c, notice.ID, "2026-10")

	require.True(t, item.CurrentVersion.Set)
	assert.EqualValues(t, "2026-10", item.CurrentVersion.Value.Label)
	visible := h.visibleItems(t)
	privacy, asked := lo.Find(visible, func(it siteapi.SiteSignupItem) bool { return it.Key == "privacy-notice" })
	require.True(t, asked, "the form asks it")
	assert.Equal(t, siteapi.SiteSignupItem{Key: "privacy-notice", Title: "Privacy notice", Kind: siteapi.SignupItemKindNotice, Version: "2026-10"}, privacy)
	doc := h.readDocument(t, "privacy-notice")
	assert.EqualValues(t, "2026-10", doc.Version)
	assert.Equal(t, "Privacy notice", doc.Title)
	assert.EqualValues(t, "# Privacy\n\nWe keep your address.", doc.Markdown)
}

func TestTheItemsAreAskedInTheOrderTheyWereAdded(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	for _, key := range []string{"terms", "privacy", "news"} {
		it := addItem(t, c, staffapi.StaffSignupItemInput{Key: staffapi.SignupItemKey(key), Title: staffapi.SignupItemTitle(key), Kind: staffapi.SignupItemKindOptionalConsent})
		saveDraft(t, c, it.ID, "text of "+key)
		published(t, c, it.ID, "v1")
	}

	added := h.askedKeys(t)

	asked := lo.Filter(added, func(key siteapi.SignupItemKey, _ int) bool {
		return slices.Contains([]siteapi.SignupItemKey{"terms", "privacy", "news"}, key)
	})
	assert.Equal(t, []siteapi.SignupItemKey{"terms", "privacy", "news"}, asked)
}

func TestEditingTheDraftChangesNothingAVisitorSeesUntilItIsPublished(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	before := h.readDocument(t, fixtures.ServiceTermsKey)

	edited := saveDraft(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "third text")

	assert.EqualValues(t, "third text", edited.Draft)
	assert.EqualValues(t, fixtures.ServiceTermsCurrentLabel, edited.CurrentVersion.Value.Label)
	unchanged := h.readDocument(t, fixtures.ServiceTermsKey)
	assert.Equal(t, before, unchanged)
	version := h.termsVersion(t)
	assert.EqualValues(t, fixtures.ServiceTermsCurrentLabel, version)

	published(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "2026-03")

	after := h.readDocument(t, fixtures.ServiceTermsKey)
	assert.EqualValues(t, "third text", after.Markdown)
	assert.EqualValues(t, "2026-03", after.Version)
	version = h.termsVersion(t)
	assert.EqualValues(t, "2026-03", version)
}

func TestAPublishedVersionCannotBeRepublishedUnderItsLabel(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	before := h.readDocument(t, fixtures.ServiceTermsKey)
	saveDraft(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "a new text")

	_, err := publish(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), fixtures.ServiceTermsCurrentLabel)

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/label"}, conflicting)
	after := h.readDocument(t, fixtures.ServiceTermsKey)
	assert.Equal(t, before, after, "the published version is unchanged")
}

func TestThereIsNoOperationThatChangesOrRemovesAPublishedVersion(t *testing.T) {
	h := newHarness(t)
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
	before := h.readDocument(t, fixtures.ServiceTermsKey)

	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rec := request(t, h.env.Server, method, "/ui-staff/sign-up-items/"+strconv.FormatInt(fixtures.ServiceTermsID, 10)+"/versions", cookie)
		assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, rec.Code, method)
	}
	after := h.readDocument(t, fixtures.ServiceTermsKey)
	assert.Equal(t, before, after)
}

// The console sends the label as it was typed: the spaces around it are not part of it.
func TestAPublishedLabelIsStoredWithoutTheSpacesAroundIt(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	saveDraft(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "a new text")

	item := published(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "  2026-03 ")

	assert.EqualValues(t, "2026-03", item.CurrentVersion.Value.Label)
}

func TestABlankLabelIsRefusedOnItsField(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	saveDraft(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "a new text")

	_, err := publish(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "   ")

	refused := refusedFields(t, err)
	assert.Equal(t, []string{"/label"}, refused)
	version := h.termsVersion(t)
	assert.EqualValues(t, fixtures.ServiceTermsCurrentLabel, version, "no version is published")
}

func TestPublishingAnItemWithoutADraftIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, err := publish(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "2026-03")

	refused(t, err)
	version := h.termsVersion(t)
	assert.EqualValues(t, fixtures.ServiceTermsCurrentLabel, version, "no version is published")
}

// The console's editor holds the draft as it is read: an item with none reads a blank one, which
// is saved as written and is no draft to publish.
func TestABlankDraftIsNoDraftToPublish(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	read, err := c.StaffSignUpItemsGet(t.Context(), staffapi.StaffSignUpItemsGetParams{SignUpItemID: testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID)})
	require.NoError(t, err)
	assert.Empty(t, read.Draft, "no draft is written yet")

	saveDraft(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "  ")
	_, err = publish(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), "2026-03")

	refused(t, err)
	version := h.termsVersion(t)
	assert.EqualValues(t, fixtures.ServiceTermsCurrentLabel, version, "no version is published")
}

func TestATakenKeyIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, err := c.StaffSignUpItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{Key: fixtures.ServiceTermsKey, Title: "Other terms", Kind: staffapi.SignupItemKindNotice})

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/key"}, conflicting)
}

// The console's add form keeps the mailings box it ticked before its kind changed: an item of
// another kind is added, and never stands for the mailings consent.
func TestAnItemOfAnotherKindIsAddedWithoutTheMailingsConsentItWasSent(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	added := addItem(t, c, staffapi.StaffSignupItemInput{Key: "terms", Title: "Terms", Kind: staffapi.SignupItemKindRequiredAcceptance, MailingsConsent: staffapi.NewOptBool(true)})

	stored := getItem(t, c, added.ID)
	assert.False(t, added.MailingsConsent)
	assert.False(t, stored.MailingsConsent)
}

func TestMarkingAnItemOfAnotherKindAsTheMailingsConsentIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, marked := tryUpdate(t, c, testhelper.EID[staffapi.EntityID](fixtures.DataNoticeID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)})

	refused := refusedFields(t, marked)
	assert.Equal(t, []string{"/mailingsConsent"}, refused)
}

func TestASecondMailingsConsentIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, added := c.StaffSignUpItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{Key: "events", Title: "Events", Kind: staffapi.SignupItemKindOptionalConsent, MailingsConsent: staffapi.NewOptBool(true)})
	_, marked := tryUpdate(t, c, testhelper.EID[staffapi.EntityID](fixtures.PartnerOffersID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)})

	conflictingCreate := conflictFields(t, added)
	assert.Equal(t, []string{"/mailingsConsent"}, conflictingCreate)
	conflictingUpdate := conflictFields(t, marked)
	assert.Equal(t, []string{"/mailingsConsent"}, conflictingUpdate)
	news := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID))
	assert.True(t, news.MailingsConsent, "the first item keeps the mark")
}

func TestTheMailingsConsentMovesOnceItIsUnmarked(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	update(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(false)})
	moved := update(t, c, testhelper.EID[staffapi.EntityID](fixtures.PartnerOffersID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)})

	assert.True(t, moved.MailingsConsent)
}

func TestAnUnknownItemIsNotFound(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, err := c.StaffSignUpItemsGet(t.Context(), staffapi.StaffSignUpItemsGetParams{SignUpItemID: testhelper.EID[staffapi.EntityID](999999)})

	testhelper.StaffRefusal(t, err, http.StatusNotFound)
}

func TestTheSignupItemsNeedAStaffSession(t *testing.T) {
	h := newHarness(t)

	_, err := h.env.StaffAnonymous(t).StaffSignUpItemsList(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}
