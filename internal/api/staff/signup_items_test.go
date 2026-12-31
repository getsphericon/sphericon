package staff_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Sign-up items (ADR 0062, ADR 0407) are a core section of the Staff console: every
// test here runs on an Instance without a License key.

// console is the core /ui-staff client of the enrolled fixture Staff member, signed in.
func (h *harness) console(t *testing.T) *staffapi.Client {
	t.Helper()
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
	return h.env.StaffWithToken(t, cookie.Value)
}

// addItem adds a Sign-up item through the Staff console and returns it.
func addItem(t *testing.T, c *staffapi.Client, in staffapi.StaffSignupItemInput) *staffapi.StaffSignupItemResource {
	t.Helper()
	// test writes: adding the sign-up item is the operation under test: every caller asserts what the item asks and shows
	item, err := c.StaffSignUpItemsCreate(t.Context(), &in)
	require.NoError(t, err)
	return item
}

// visibleItems is what a visitor's sign-up form reads.
func (h *harness) visibleItems(t *testing.T) []siteapi.SiteSignupItem {
	t.Helper()
	res, err := h.env.SiteAnonymous(t).SiteSignUpItemsList(t.Context())
	require.NoError(t, err)
	return res.Items
}

// asked is the item with this key as the sign-up form shows it, failing when it does not.
func (h *harness) asked(t *testing.T, key string) siteapi.SiteSignupItem {
	t.Helper()
	item, ok := lo.Find(h.visibleItems(t), func(i siteapi.SiteSignupItem) bool { return string(i.Key) == key })
	require.True(t, ok, "the form asks %s", key)
	return item
}

// refusedFields is the fields a 400 of the Staff console names.
func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	p := refused(t, err)
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// conflictFields is the fields a 409 of the Staff console names: a taken key or mailings consent.
func conflictFields(t *testing.T, err error) []string {
	t.Helper()
	p := testhelper.StaffRefusal(t, err, http.StatusConflict, "not a 409")
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// refused is the problem of a 400 the Staff console answered with; anything else fails the test.
func refused(t *testing.T, err error) staffapi.ProblemDetails {
	t.Helper()
	return testhelper.StaffRefusal(t, err, http.StatusBadRequest, "not a 400")
}

// The Instance before anyone signed up has no Sign-up item: nothing is asked of a visitor.
func TestWithNoSignupItemsTheAnonymousItemsReadIsEmpty(t *testing.T) {
	h := newHarness(t, testhelper.WithFirstRun())

	items := h.visibleItems(t)

	assert.Empty(t, items)
}

// RetiredOffers is deleted and PartnerOffers has no line: neither is asked.
func TestTheAnonymousItemsReadHoldsTheItemsInEffectWithALineOnly(t *testing.T) {
	h := newHarness(t)

	items := h.visibleItems(t)

	asked := lo.Map(items, func(it siteapi.SiteSignupItem, _ int) siteapi.SignupItemKey { return it.Key })
	assert.Equal(t, []siteapi.SignupItemKey{
		siteapi.SignupItemKey(fixtures.ServiceTermsKey), siteapi.SignupItemKey(fixtures.OperatorNewsKey), siteapi.SignupItemKey(fixtures.DataNoticeKey),
	}, asked)
}

// An item from before items had a line (ADR 0407): the Staff console lists it without one, and it is asked
// once a Staff member writes it.
func TestAnItemWithoutALineIsListedInTheConsoleAndAskedOnceItHasOne(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	list, err := c.StaffSignUpItemsList(t.Context())
	require.NoError(t, err)
	before := h.askedKeys(t)
	saved := update(t, c, testhelper.EID[staffapi.EntityID](fixtures.PartnerOffersID), staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("I want offers from your partners")})

	listed, ok := lo.Find(list.Items, func(it staffapi.StaffSignupItemResource) bool { return it.Key == fixtures.PartnerOffersKey })
	require.True(t, ok, "the Staff console lists it")
	assert.False(t, listed.CurrentVersion.Set, "it has no line")
	assert.NotContains(t, before, siteapi.SignupItemKey(fixtures.PartnerOffersKey))
	assert.EqualValues(t, 1, saved.CurrentVersion.Value.Number)
	offers := h.asked(t, fixtures.PartnerOffersKey)
	assert.Equal(t, siteapi.SiteSignupItem{Key: fixtures.PartnerOffersKey, Line: "I want offers from your partners", Kind: siteapi.SignupItemKindOptionalConsent, Version: 1}, offers)
}

// A Staff member without a License key adds an item with its line, and the form asks it at once.
func TestAnAddedItemIsAskedAtOnce(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	line := "I consent to the [processing of my data](https://example.com/consent) and its [transfer abroad](https://example.com/transfer)"

	item := addItem(t, c, staffapi.StaffSignupItemInput{Key: "personal-data", Line: staffapi.SignupItemLine(line), Kind: staffapi.SignupItemKindRequiredAcceptance})

	assert.EqualValues(t, line, item.CurrentVersion.Value.Line)
	assert.EqualValues(t, fixtures.StaffEnrolledEmail, item.CurrentVersion.Value.CreatedBy.Email)
	asked := h.asked(t, "personal-data")
	assert.Equal(t, siteapi.SiteSignupItem{Key: "personal-data", Line: siteapi.SignupItemLine(line), Kind: siteapi.SignupItemKindRequiredAcceptance, Version: 1}, asked)
}

func TestTheItemsAreAskedInTheOrderTheyWereAdded(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	for _, key := range []string{"terms", "privacy", "news"} {
		addItem(t, c, staffapi.StaffSignupItemInput{Key: staffapi.SignupItemKey(key), Line: staffapi.SignupItemLine(key), Kind: staffapi.SignupItemKindOptionalConsent})
	}

	added := h.askedKeys(t)

	asked := lo.Filter(added, func(key siteapi.SignupItemKey, _ int) bool {
		return slices.Contains([]siteapi.SignupItemKey{"terms", "privacy", "news"}, key)
	})
	assert.Equal(t, []siteapi.SignupItemKey{"terms", "privacy", "news"}, asked)
}

// What a line may hold is the rule's own tests (stateless/signupline): here its refusal reaches the
// field, of a new item and of a change, and saves nothing.
func TestALineThatIsNotTextAndHTTPSLinksIsRefusedOnItsField(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	before := h.visibleItems(t)

	_, added := c.StaffSignUpItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{Key: "terms", Line: "I agree to the **terms**", Kind: staffapi.SignupItemKindNotice})
	_, changed := tryUpdate(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("[Terms](http://example.com/terms)")})

	markup := testhelper.FieldDetails(refused(t, added).Errors)
	link := testhelper.FieldDetails(refused(t, changed).Errors)
	assert.Equal(t, []string{"/line"}, lo.Keys(markup))
	assert.Equal(t, []string{"/line"}, lo.Keys(link))
	after := h.visibleItems(t)
	assert.Equal(t, before, after, "nothing is saved")
}

// The length is counted in characters, whatever the alphabet: 1,000 of these take 1,975 bytes.
func TestALineOfTheGreatestLengthInAnotherAlphabetIsSaved(t *testing.T) {
	h := newHarness(t)
	line := staffapi.SignupItemLine("[" + strings.Repeat("я", 975) + "](https://example.com/a)")
	require.Equal(t, 1000, utf8.RuneCountInString(string(line)))

	item := addItem(t, h.console(t), staffapi.StaffSignupItemInput{Key: "long", Line: line, Kind: staffapi.SignupItemKindNotice})

	assert.Equal(t, line, item.CurrentVersion.Value.Line)
}

func TestATakenKeyIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, err := c.StaffSignUpItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{Key: fixtures.ServiceTermsKey, Line: "Other terms", Kind: staffapi.SignupItemKindNotice})

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/key"}, conflicting)
}

// The Staff console's add form keeps the mailings box it ticked before its kind changed: an item of
// another kind is added, and never stands for the mailings consent.
func TestAnItemOfAnotherKindIsAddedWithoutTheMailingsConsentItWasSent(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	added := addItem(t, c, staffapi.StaffSignupItemInput{Key: "terms", Line: "Terms", Kind: staffapi.SignupItemKindRequiredAcceptance, MailingsConsent: staffapi.NewOptBool(true)})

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

	_, added := c.StaffSignUpItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{Key: "events", Line: "Events", Kind: staffapi.SignupItemKindOptionalConsent, MailingsConsent: staffapi.NewOptBool(true)})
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
