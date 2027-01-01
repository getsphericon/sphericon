package staff_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentrecord"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Staff member keeps the Sign-up items in step with the market (#737): reorders, rewords and
// deletes them, and reads every version of an item. The items are the fixture ones.

// items is the Sign-up items module, for the state a request starts from that no row holds.
func (h *harness) items() *signupitems.Module {
	return testhelper.Module[*signupitems.Module](h.env)
}

func itemID(id int64) staffapi.EntityID { return testhelper.EID[staffapi.EntityID](id) }

// item is the Sign-up item's row.
func (h *harness) item(t *testing.T, id int64) *ent.SignupItem {
	t.Helper()
	row, err := h.env.DB.SignupItem.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// orderedKeys is the keys of the items that are not deleted, in the order the form asks them.
func (h *harness) orderedKeys(t *testing.T) []string {
	t.Helper()
	rows, err := h.env.DB.SignupItem.Query().Where(signupitem.DiscardedAtIsNil()).Order(ent.Asc(signupitem.FieldPosition)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.SignupItem, _ int) string { return r.Key })
}

// fixtureKeys is the keys of the fixtures' items in use, in their order.
func fixtureKeys() []string {
	return []string{fixtures.ServiceTermsKey, fixtures.OperatorNewsKey, fixtures.DataNoticeKey, fixtures.PartnerOffersKey}
}

// versionNumbers is the numbers of the item's versions, latest first.
func (h *harness) versionNumbers(t *testing.T, id int64) []int {
	t.Helper()
	rows, err := h.env.DB.SignupItemVersion.Query().Where(signupitemversion.ItemID(id)).Order(ent.Desc(signupitemversion.FieldNumber)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.SignupItemVersion, _ int) int { return r.Number })
}

// askedKeys is the keys of the items the sign-up form asked, in its order.
func askedKeys(list []siteapi.SiteSignupItem) []string {
	return lo.Map(list, func(it siteapi.SiteSignupItem, _ int) string { return string(it.Key) })
}

func reordered() *staffapi.StaffSignupItemOrder {
	return &staffapi.StaffSignupItemOrder{Ids: []staffapi.EntityID{
		itemID(fixtures.DataNoticeID), itemID(fixtures.OperatorNewsID), itemID(fixtures.ServiceTermsID), itemID(fixtures.PartnerOffersID),
	}}
}

func TestReorderingChangesTheOrderOfTheItems(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := reordered()

	list, err := staff.StaffSignUpItemOrderReplace(t.Context(), form)

	require.NoError(t, err)
	want := []string{fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.PartnerOffersKey}
	listed := lo.Map(list.Items, func(it staffapi.StaffSignupItemResource, _ int) string { return string(it.Key) })
	assert.Equal(t, want, listed)
	keys := h.orderedKeys(t)
	assert.Equal(t, want, keys)
}

func TestTheFormAsksTheItemsInTheirNewOrder(t *testing.T) {
	h := newHarness(t)
	// test writes: the reorder is part of the rule under test, what the form then asks
	_, err := h.items().Reorder(t.Context(), fixtures.StaffEnrolledID, []int64{
		fixtures.DataNoticeID, fixtures.OperatorNewsID, fixtures.ServiceTermsID, fixtures.PartnerOffersID,
	})
	require.NoError(t, err)
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey}, askedKeys(list.Items))
}

func TestAnOrderThatIsNotEveryItemOnceIsRefused(t *testing.T) {
	every := []staffapi.EntityID{itemID(fixtures.ServiceTermsID), itemID(fixtures.OperatorNewsID), itemID(fixtures.DataNoticeID), itemID(fixtures.PartnerOffersID)}
	orders := map[string][]staffapi.EntityID{
		"an item missing": every[1:],
		"an item twice":   append([]staffapi.EntityID{itemID(fixtures.OperatorNewsID)}, every...),
		"an unknown item": append(every[1:], itemID(999999)),
		"a deleted item":  append([]staffapi.EntityID{itemID(fixtures.RetiredOffersID)}, every...),
		"no item":         {},
	}
	for name, ids := range orders {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			form := &staffapi.StaffSignupItemOrder{Ids: ids}

			_, err := staff.StaffSignUpItemOrderReplace(t.Context(), form)

			refused := refusedFields(t, err)
			assert.Equal(t, []string{"/ids"}, refused)
			keys := h.orderedKeys(t)
			assert.Equal(t, fixtureKeys(), keys, "the order is unchanged")
		})
	}
}

func TestAChangedLineIsSavedAsTheNextVersion(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.ServiceTermsID)}
	form := &staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("I agree to the terms of use")}

	item, err := staff.StaffSignUpItemsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(3), item.CurrentVersion.Value.Number)
	assert.Equal(t, form.Line.Value, item.CurrentVersion.Value.Line)
	versions := h.versionNumbers(t, fixtures.ServiceTermsID)
	assert.Equal(t, []int{3, fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, versions)
}

func TestAChangedLineIsAskedAtOnce(t *testing.T) {
	h := newHarness(t)
	// test writes: the change of the line is part of the rule under test, what the form then asks
	_, err := h.items().Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.ServiceTermsID, Line: new("I agree to the terms of use")})
	require.NoError(t, err)
	visitor := h.env.SiteAnonymous(t)

	list, err := visitor.SiteSignUpItemsList(t.Context())

	require.NoError(t, err)
	terms := lo.KeyBy(list.Items, func(it siteapi.SiteSignupItem) string { return string(it.Key) })[fixtures.ServiceTermsKey]
	assert.Equal(t, siteapi.SiteSignupItem{Key: fixtures.ServiceTermsKey, Line: "I agree to the terms of use", Kind: siteapi.SignupItemKindRequiredAcceptance, Version: 3}, terms)
}

// Deleting keeps the versions and the answers, so consent stays provable.
func TestADeletedItemKeepsItsVersionsAndAnswers(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: itemID(fixtures.ServiceTermsID)}

	err := staff.StaffSignUpItemsDelete(t.Context(), params)

	require.NoError(t, err)
	item := h.item(t, fixtures.ServiceTermsID)
	assert.NotNil(t, item.DiscardedAt)
	versions := h.versionNumbers(t, fixtures.ServiceTermsID)
	assert.Equal(t, []int{fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, versions)
	answers, err := h.env.DB.ConsentRecord.Query().
		Where(consentrecord.UserID(fixtures.MemberMaryID), consentrecord.HasVersionWith(signupitemversion.ItemID(fixtures.ServiceTermsID))).
		IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.MaryTermsAcceptedID}, answers)
}

func TestADeletedItemIsReadById(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsGetParams{SignUpItemID: itemID(fixtures.RetiredOffersID)}

	item, err := staff.StaffSignUpItemsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, item.DiscardedAt.Set)
}

func TestTheVersionsOfADeletedItemAreListed(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsListVersionsParams{SignUpItemID: itemID(fixtures.RetiredOffersID)}

	list, err := staff.StaffSignUpItemsListVersions(t.Context(), params)

	require.NoError(t, err)
	numbers := lo.Map(list.Items, func(v staffapi.StaffSignupItemVersion, _ int) int32 { return v.Number })
	assert.Equal(t, []int32{fixtures.RetiredOffersCurrentNumber}, numbers)
}

func TestDeletingADeletedItemKeepsTheMomentItWasDeleted(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: itemID(fixtures.RetiredOffersID)}
	before := h.item(t, fixtures.RetiredOffersID)
	require.NotNil(t, before.DiscardedAt, "the fixture item is deleted")

	err := staff.StaffSignUpItemsDelete(t.Context(), params)

	require.NoError(t, err)
	item := h.item(t, fixtures.RetiredOffersID)
	assert.Equal(t, before.DiscardedAt, item.DiscardedAt)
}

func TestTheMailingsConsentIsNotDeletedWhileItIsMarked(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: itemID(fixtures.OperatorNewsID)}

	err := staff.StaffSignUpItemsDelete(t.Context(), params)

	refused := refusedFields(t, err)
	assert.Equal(t, []string{"/mailingsConsent"}, refused)
	item := h.item(t, fixtures.OperatorNewsID)
	assert.Nil(t, item.DiscardedAt)
}

// unmarkNews takes the mailings consent mark off OperatorNews.
func (h *harness) unmarkNews(t *testing.T) {
	t.Helper()
	// test writes: the unmarking is part of the rule under test, what it then allows
	_, err := h.items().Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(false)})
	require.NoError(t, err)
}

func TestAnUnmarkedMailingsConsentIsDeleted(t *testing.T) {
	h := newHarness(t)
	h.unmarkNews(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: itemID(fixtures.OperatorNewsID)}

	err := staff.StaffSignUpItemsDelete(t.Context(), params)

	require.NoError(t, err)
	item := h.item(t, fixtures.OperatorNewsID)
	assert.NotNil(t, item.DiscardedAt)
}

func TestADeletedItemCannotBeChanged(t *testing.T) {
	changes := map[string]staffapi.StaffSignupItemUpdate{
		"reworded": {Line: staffapi.NewOptSignupItemLine("I want offers")},
		"marked":   {MailingsConsent: staffapi.NewOptBool(true)},
	}
	for name, form := range changes {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			params := staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: itemID(fixtures.RetiredOffersID)}

			_, err := staff.StaffSignUpItemsUpdate(t.Context(), &form, params)

			requireProblem(t, err, http.StatusNotFound)
			versions := h.versionNumbers(t, fixtures.RetiredOffersID)
			assert.Equal(t, []int{fixtures.RetiredOffersCurrentNumber}, versions)
			item := h.item(t, fixtures.RetiredOffersID)
			assert.False(t, item.MailingsConsent)
		})
	}
}

func TestTheVersionsAreListedLatestFirstWithWhoSavedThem(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	params := staffapi.StaffSignUpItemsListVersionsParams{SignUpItemID: itemID(fixtures.ServiceTermsID)}

	list, err := staff.StaffSignUpItemsListVersions(t.Context(), params)

	require.NoError(t, err)
	numbers := lo.Map(list.Items, func(v staffapi.StaffSignupItemVersion, _ int) int32 { return v.Number })
	assert.Equal(t, []int32{fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, numbers)
	authors := lo.Map(list.Items, func(v staffapi.StaffSignupItemVersion, _ int) staffapi.EmailAddress { return v.CreatedBy.Email })
	assert.Equal(t, []staffapi.EmailAddress{fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledEmail}, authors)
}
