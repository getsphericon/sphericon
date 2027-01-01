package staff_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// The Sign-up items (ADR 0062, ADR 0407) are a core section of the Staff console: every
// test here runs on an Instance without a License key.

// refusedFields is the fields a 400 of the Staff console names.
func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	p := requireProblem(t, err, http.StatusBadRequest)
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// conflictFields is the fields a 409 of the Staff console names: a taken key or mailings consent.
func conflictFields(t *testing.T, err error) []string {
	t.Helper()
	p := requireProblem(t, err, http.StatusConflict)
	return lo.Keys(testhelper.FieldDetails(p.Errors))
}

// itemsOfKey are the items with this key.
func (h *harness) itemsOfKey(t *testing.T, key string) []*ent.SignupItem {
	t.Helper()
	rows, err := h.env.DB.SignupItem.Query().Where(signupitem.Key(key)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// lines is the lines of the versions of the item with this key, latest first.
func (h *harness) lines(t *testing.T, key string) []string {
	t.Helper()
	rows, err := h.env.DB.SignupItemVersion.Query().
		Where(signupitemversion.HasItemWith(signupitem.Key(key))).
		Order(ent.Desc(signupitemversion.FieldNumber)).
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.SignupItemVersion, _ int) string { return r.Line })
}

// add adds a Sign-up item as StaffEnrolled does.
func (h *harness) add(t *testing.T, key, line string, kind signupitemkind.Kind) {
	t.Helper()
	// test writes: the added item is part of the rule under test, what the form then asks
	_, err := h.items().Add(t.Context(), fixtures.StaffEnrolledID, signupitems.Input{Key: key, Line: line, Kind: kind})
	require.NoError(t, err)
}

// The Instance before anyone signed up has no Sign-up item: nothing is asked of a visitor.
func TestWithNoSignupItemsTheAnonymousItemsReadIsEmpty(t *testing.T) {
	h := newHarness(t, testhelper.WithFirstRun())
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	assert.Empty(t, list.Items)
}

// RetiredOffers is deleted and PartnerOffers has no line: neither is asked.
func TestTheAnonymousItemsReadHoldsTheItemsInEffectWithALineOnly(t *testing.T) {
	h := newHarness(t)
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.ServiceTermsKey, fixtures.OperatorNewsKey, fixtures.DataNoticeKey}, askedKeys(list.Items))
}

// An item from before items had a line (ADR 0407): the Staff console lists it without one. A deleted
// item is not listed.
func TestTheConsoleListsTheItemsInUse(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	list, err := staff.StaffSignUpItemsList(t.Context())

	require.NoError(t, err)
	keys := lo.Map(list.Items, func(it staffapi.StaffSignupItemResource, _ int) string { return string(it.Key) })
	assert.Equal(t, fixtureKeys(), keys)
	listed := lo.KeyBy(list.Items, func(it staffapi.StaffSignupItemResource) string { return string(it.Key) })
	assert.False(t, listed[fixtures.PartnerOffersKey].CurrentVersion.Set, "it has no line")
}

// An item without a line is asked once a Staff member writes it.
func TestAnItemWithoutALineIsAskedOnceItHasOne(t *testing.T) {
	h := newHarness(t)
	// test writes: the first line is part of the rule under test, what the form then asks
	_, err := h.items().Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.PartnerOffersID, Line: new("I want offers from your partners")})
	require.NoError(t, err)
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	offers := lo.KeyBy(list.Items, func(it siteapi.SiteSignupItem) string { return string(it.Key) })[fixtures.PartnerOffersKey]
	assert.Equal(t, siteapi.SiteSignupItem{Key: fixtures.PartnerOffersKey, Line: "I want offers from your partners", Kind: siteapi.SignupItemKindOptionalConsent, Version: 1}, offers)
}

const personalDataLine = "I consent to the [processing of my data](https://example.com/consent) and its [transfer abroad](https://example.com/transfer)"

// A Staff member without a License key adds an item with its line.
func TestAnItemIsAddedWithItsLine(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Line = personalDataLine
	form.Kind = staffapi.SignupItemKindRequiredAcceptance

	item, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, form.Key, item.Key)
	assert.Equal(t, form.Kind, item.Kind)
	row, err := h.env.DB.SignupItem.Query().Where(signupitem.Key(string(form.Key))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, signupitemkind.RequiredAcceptance, row.Kind)
	assert.Equal(t, form.Line, item.CurrentVersion.Value.Line)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffEnrolledEmail), item.CurrentVersion.Value.CreatedBy.Email)
	lines := h.lines(t, string(form.Key))
	assert.Equal(t, []string{personalDataLine}, lines)
}

func TestAnAddedItemIsAskedAtOnce(t *testing.T) {
	h := newHarness(t)
	h.add(t, "personal-data", personalDataLine, signupitemkind.RequiredAcceptance)
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	asked := lo.KeyBy(list.Items, func(it siteapi.SiteSignupItem) string { return string(it.Key) })["personal-data"]
	assert.Equal(t, siteapi.SiteSignupItem{Key: "personal-data", Line: personalDataLine, Kind: siteapi.SignupItemKindRequiredAcceptance, Version: 1}, asked)
}

func TestTheItemsAreAskedInTheOrderTheyWereAdded(t *testing.T) {
	h := newHarness(t)
	added := []string{"terms", "privacy", "news"}
	for _, key := range added {
		h.add(t, key, key, signupitemkind.OptionalConsent)
	}
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	asked := lo.Filter(askedKeys(list.Items), func(key string, _ int) bool { return slices.Contains(added, key) })
	assert.Equal(t, added, asked)
}

// What a line may hold is the rule's own tests (stateless/signupline): here its refusal reaches the
// field, of a new item and of a change, and saves nothing.
func TestANewLineThatIsNotTextAndHTTPSLinksIsRefusedOnItsField(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Line = "I agree to the **terms**"

	_, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	refused := refusedFields(t, err)
	assert.Equal(t, []string{"/line"}, refused)
	stored := h.itemsOfKey(t, string(form.Key))
	assert.Empty(t, stored)
}

func TestAChangedLineThatIsNotTextAndHTTPSLinksIsRefusedOnItsField(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.ServiceTermsID)}
	form := &staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("[Terms](http://example.com/terms)")}

	_, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	refused := refusedFields(t, err)
	assert.Equal(t, []string{"/line"}, refused)
	versions := h.versionNumbers(t, fixtures.ServiceTermsID)
	assert.Equal(t, []int{fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, versions)
}

// The length is counted in characters, whatever the alphabet: 1,000 of these take 1,975 bytes.
func TestALineOfTheGreatestLengthInAnotherAlphabetIsSaved(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Line = staffapi.SignupItemLine("[" + strings.Repeat("é", 975) + "](https://example.com/a)")
	require.Equal(t, 1000, utf8.RuneCountInString(string(form.Line)))

	item, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, form.Line, item.CurrentVersion.Value.Line)
	lines := h.lines(t, string(form.Key))
	assert.Equal(t, []string{string(form.Line)}, lines)
}

func TestATakenKeyIsRefused(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Key = fixtures.ServiceTermsKey
	before := h.lines(t, fixtures.ServiceTermsKey)

	_, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/key"}, conflicting)
	ids := lo.Map(h.itemsOfKey(t, fixtures.ServiceTermsKey), func(r *ent.SignupItem, _ int) int64 { return r.ID })
	assert.Equal(t, []int64{fixtures.ServiceTermsID}, ids)
	lines := h.lines(t, fixtures.ServiceTermsKey)
	assert.Equal(t, before, lines)
}

// The Staff console's add form keeps the mailings box it ticked before its kind changed: an item of
// another kind is added, and never stands for the mailings consent.
func TestAnItemOfAnotherKindIsAddedWithoutTheMailingsConsentItWasSent(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Kind = staffapi.SignupItemKindRequiredAcceptance
	form.MailingsConsent = staffapi.NewOptBool(true)

	added, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.False(t, added.MailingsConsent)
	item := h.item(t, testhelper.Key(added.ID))
	assert.False(t, item.MailingsConsent)
}

func TestMarkingAnItemOfAnotherKindAsTheMailingsConsentIsRefused(t *testing.T) {
	h := newHarness(t)
	h.unmarkNews(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.DataNoticeID)}
	form := &staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)}

	_, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	refused := refusedFields(t, err)
	assert.Equal(t, []string{"/mailingsConsent"}, refused)
	item := h.item(t, fixtures.DataNoticeID)
	assert.False(t, item.MailingsConsent)
}

func TestASecondNewMailingsConsentIsRefused(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))
	form.Kind = staffapi.SignupItemKindOptionalConsent
	form.MailingsConsent = staffapi.NewOptBool(true)

	_, err := staff.StaffSignUpItemsCreate(t.Context(), form)

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/mailingsConsent"}, conflicting)
	stored := h.itemsOfKey(t, string(form.Key))
	assert.Empty(t, stored)
	item := h.item(t, fixtures.OperatorNewsID)
	assert.True(t, item.MailingsConsent, "the first item keeps the mark")
}

func TestMarkingASecondMailingsConsentIsRefused(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.PartnerOffersID)}
	form := &staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)}

	_, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	conflicting := conflictFields(t, err)
	assert.Equal(t, []string{"/mailingsConsent"}, conflicting)
	item := h.item(t, fixtures.PartnerOffersID)
	assert.False(t, item.MailingsConsent)
	itemAfter := h.item(t, fixtures.OperatorNewsID)
	assert.True(t, itemAfter.MailingsConsent, "the first item keeps the mark")
}

func TestTheMailingsConsentIsUnmarked(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.OperatorNewsID)}
	form := &staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(false)}

	item, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, item.MailingsConsent)
	itemAfter := h.item(t, fixtures.OperatorNewsID)
	assert.False(t, itemAfter.MailingsConsent)
}

func TestTheMailingsConsentMovesOnceItIsUnmarked(t *testing.T) {
	h := newHarness(t)
	h.unmarkNews(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.PartnerOffersID)}
	form := &staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)}

	moved, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, moved.MailingsConsent)
	item := h.item(t, fixtures.PartnerOffersID)
	assert.True(t, item.MailingsConsent)
}

func TestAnUnknownSignupItemIsNotFound(t *testing.T) {
	calls := map[string]func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error{
		"read": func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffSignUpItemsGet(t.Context(), staffapi.StaffSignUpItemsGetParams{SignUpItemID: id}))
		},
		"its versions": func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffSignUpItemsListVersions(t.Context(), staffapi.StaffSignUpItemsListVersionsParams{SignUpItemID: id}))
		},
		"deleted": func(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
			t.Helper()
			// test writes: the refused delete is the operation under test
			return c.StaffSignUpItemsDelete(t.Context(), staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: id})
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			err := call(t, staff, itemID(999999))

			requireProblem(t, err, http.StatusNotFound)
		})
	}
}

func TestTheSignupItemsNeedAStaffSession(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSignUpItemsList(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}
