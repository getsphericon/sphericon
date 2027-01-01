package staff_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/consentrecord"
	"github.com/getsphericon/sphericon/ent/signupitemversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Staff member keeps the Sign-up items in step with the market (#737): reorders, rewords and
// deletes them, and reads every version of an item. The items are the fixture ones,
// brought into use where a test needs them.

// reorder sends the new order of the items and returns the answer.
func reorder(t *testing.T, c *staffapi.Client, ids ...staffapi.EntityID) (*staffapi.StaffSignupItemList, error) {
	t.Helper()
	// test writes: the reorder is the operation under test: every caller asserts the order it sets or its refusal
	return c.StaffSignUpItemOrderReplace(t.Context(), &staffapi.StaffSignupItemOrder{Ids: ids})
}

// deleteItem deletes the item and returns the answer.
func deleteItem(t *testing.T, c *staffapi.Client, id staffapi.EntityID) error {
	t.Helper()
	// test writes: the sign-up item delete is the operation under test: every caller asserts what it removes or its refusal
	return c.StaffSignUpItemsDelete(t.Context(), staffapi.StaffSignUpItemsDeleteParams{SignUpItemID: id})
}

// deleted deletes the item, which must succeed.
func deleted(t *testing.T, c *staffapi.Client, id staffapi.EntityID) {
	t.Helper()
	err := deleteItem(t, c, id)
	require.NoError(t, err, "the item is deleted")
}

// listedKeys is the keys of the items the Staff console lists, in their order.
func listedKeys(t *testing.T, c *staffapi.Client) []staffapi.SignupItemKey {
	t.Helper()
	list, err := c.StaffSignUpItemsList(t.Context())
	require.NoError(t, err)
	return lo.Map(list.Items, func(it staffapi.StaffSignupItemResource, _ int) staffapi.SignupItemKey { return it.Key })
}

// tryUpdate changes the item and returns the answer.
func tryUpdate(t *testing.T, c *staffapi.Client, id staffapi.EntityID, u staffapi.StaffSignupItemUpdate) (*staffapi.StaffSignupItemResource, error) {
	t.Helper()
	// test writes: the sign-up item update is the operation under test: every caller asserts what it changes or its refusal
	return c.StaffSignUpItemsUpdate(t.Context(), &u, staffapi.StaffSignUpItemsUpdateParams{SignUpItemID: id})
}

// update is tryUpdate for a change that is expected to be taken.
func update(t *testing.T, c *staffapi.Client, id staffapi.EntityID, u staffapi.StaffSignupItemUpdate) *staffapi.StaffSignupItemResource {
	t.Helper()
	item, err := tryUpdate(t, c, id, u)
	require.NoError(t, err)
	return item
}

// getItem is the item as the Staff console shows it.
func getItem(t *testing.T, c *staffapi.Client, id staffapi.EntityID) *staffapi.StaffSignupItemResource {
	t.Helper()
	item, err := c.StaffSignUpItemsGet(t.Context(), staffapi.StaffSignUpItemsGetParams{SignUpItemID: id})
	require.NoError(t, err)
	return item
}

// versions is the item's versions as the Staff console lists them.
func versions(t *testing.T, c *staffapi.Client, id staffapi.EntityID) []staffapi.StaffSignupItemVersion {
	t.Helper()
	list, err := c.StaffSignUpItemsListVersions(t.Context(), staffapi.StaffSignUpItemsListVersionsParams{SignUpItemID: id})
	require.NoError(t, err)
	return list.Items
}

// numbers is the numbers of versions, in their order.
func numbers(versions []staffapi.StaffSignupItemVersion) []int32 {
	return lo.Map(versions, func(v staffapi.StaffSignupItemVersion, _ int) int32 { return v.Number })
}

// askedKeys is the keys of the items a visitor's sign-up form asks, in its order.
func (h *harness) askedKeys(t *testing.T) []siteapi.SignupItemKey {
	t.Helper()
	visible := h.visibleItems(t)
	return lo.Map(visible, func(it siteapi.SiteSignupItem, _ int) siteapi.SignupItemKey { return it.Key })
}

// namedIn is the keys that name one of the items, in their order: a test asserts the order of the
// items it names, never the whole list of the Instance.
func namedIn[K comparable](keys []K, named ...K) []K {
	return lo.Filter(keys, func(key K, _ int) bool { return slices.Contains(named, key) })
}

func TestReorderingChangesTheOrderTheFormAsks(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	list, err := reorder(t, c, testhelper.EID[staffapi.EntityID](fixtures.DataNoticeID), testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID), testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), testhelper.EID[staffapi.EntityID](fixtures.PartnerOffersID))

	require.NoError(t, err)
	listed := lo.Map(list.Items, func(it staffapi.StaffSignupItemResource, _ int) staffapi.SignupItemKey { return it.Key })
	assert.Equal(t, []staffapi.SignupItemKey{fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.PartnerOffersKey},
		namedIn(listed, fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.PartnerOffersKey))
	asked := namedIn(h.askedKeys(t), fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey)
	assert.Equal(t, []siteapi.SignupItemKey{fixtures.DataNoticeKey, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey}, asked)
}

func TestADeletedItemIsNotPartOfTheOrder(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	id := func(i int64) staffapi.EntityID { return testhelper.EID[staffapi.EntityID](i) }

	_, withDeleted := reorder(t, c, id(fixtures.OperatorNewsID), id(fixtures.RetiredOffersID), id(fixtures.DataNoticeID), id(fixtures.ServiceTermsID), id(fixtures.PartnerOffersID))
	list, err := reorder(t, c, id(fixtures.OperatorNewsID), id(fixtures.ServiceTermsID), id(fixtures.DataNoticeID), id(fixtures.PartnerOffersID))

	refused := refusedFields(t, withDeleted)
	assert.Equal(t, []string{"/ids"}, refused, "a deleted item is not in the order")
	require.NoError(t, err)
	listed := lo.Map(list.Items, func(it staffapi.StaffSignupItemResource, _ int) staffapi.SignupItemKey { return it.Key })
	assert.Equal(t, []staffapi.SignupItemKey{fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.DataNoticeKey, fixtures.PartnerOffersKey},
		namedIn(listed, fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.DataNoticeKey, fixtures.PartnerOffersKey))
	asked := namedIn(h.askedKeys(t), fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.DataNoticeKey)
	assert.Equal(t, []siteapi.SignupItemKey{fixtures.OperatorNewsKey, fixtures.ServiceTermsKey, fixtures.DataNoticeKey}, asked)
}

func TestAnOrderThatIsNotEveryItemOnceIsRefused(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	every := []staffapi.EntityID{testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID), testhelper.EID[staffapi.EntityID](fixtures.DataNoticeID), testhelper.EID[staffapi.EntityID](fixtures.PartnerOffersID)}
	orders := map[string][]staffapi.EntityID{
		"an item missing": every[1:],
		"an item twice":   append([]staffapi.EntityID{testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID)}, every...),
		"an unknown item": append(every[1:], testhelper.EID[staffapi.EntityID](999999)),
		"no item":         {},
	}

	before := h.askedKeys(t)
	for name, ids := range orders {
		t.Run(name, func(t *testing.T) {
			_, err := reorder(t, c, ids...)

			refused := refusedFields(t, err)
			assert.Equal(t, []string{"/ids"}, refused)
			asked := h.askedKeys(t)
			assert.Equal(t, before, asked, "the order is unchanged")
		})
	}
}

func TestAChangedLineIsAskedAtOnceAsTheNextVersion(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	item := update(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID), staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("I agree to the terms of use")})

	assert.EqualValues(t, 3, item.CurrentVersion.Value.Number)
	terms := h.asked(t, fixtures.ServiceTermsKey)
	assert.Equal(t, siteapi.SiteSignupItem{Key: fixtures.ServiceTermsKey, Line: "I agree to the terms of use", Kind: siteapi.SignupItemKindRequiredAcceptance, Version: 3}, terms)
	listed := versions(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))
	assert.Equal(t, []int32{3, fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, numbers(listed))
}

func TestADeletedItemLeavesTheFormAndTheListButKeepsItsVersionsAndAnswers(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	deleted(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))

	asked := h.askedKeys(t)
	assert.NotContains(t, asked, siteapi.SignupItemKey(fixtures.ServiceTermsKey))
	assert.Contains(t, asked, siteapi.SignupItemKey(fixtures.DataNoticeKey))
	consoleKeys := listedKeys(t, c)
	assert.NotContains(t, consoleKeys, staffapi.SignupItemKey(fixtures.ServiceTermsKey), "the Staff console no longer lists it")
	assert.Contains(t, consoleKeys, staffapi.SignupItemKey(fixtures.DataNoticeKey))
	item := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))
	assert.True(t, item.DiscardedAt.Set, "it is still read by id, deleted")
	listed := versions(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))
	assert.Equal(t, []int32{fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, numbers(listed))
	answers, err := h.env.DB.ConsentRecord.Query().
		Where(consentrecord.UserID(fixtures.MemberMaryID), consentrecord.HasVersionWith(signupitemversion.ItemID(fixtures.ServiceTermsID))).
		IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.MaryTermsAcceptedID}, answers, "Mary's answer to it stays, so consent stays provable")
}

func TestDeletingADeletedItemKeepsTheMomentItWasDeleted(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	before := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID))
	require.True(t, before.DiscardedAt.Set, "the fixture item is deleted")

	deleted(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID))

	after := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID))
	assert.Equal(t, before.DiscardedAt, after.DiscardedAt)
}

func TestTheMailingsConsentIsNotDeletedWhileItIsMarked(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	refused := deleteItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID))
	kept := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID))
	update(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(false)})
	deleted(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID))

	refusedOn := refusedFields(t, refused)
	assert.Equal(t, []string{"/mailingsConsent"}, refusedOn)
	assert.False(t, kept.DiscardedAt.Set, "the marked item is kept")
	unmarked := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.OperatorNewsID))
	assert.True(t, unmarked.DiscardedAt.Set, "once unmarked it is deleted")
}

func TestADeletedItemCannotBeChanged(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	// RetiredOffers is deleted in the fixtures.

	_, reworded := tryUpdate(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID), staffapi.StaffSignupItemUpdate{Line: staffapi.NewOptSignupItemLine("I want offers")})
	_, marked := tryUpdate(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID), staffapi.StaffSignupItemUpdate{MailingsConsent: staffapi.NewOptBool(true)})

	testhelper.StaffRefusal(t, reworded, http.StatusNotFound)
	testhelper.StaffRefusal(t, marked, http.StatusNotFound)
	listed := versions(t, c, testhelper.EID[staffapi.EntityID](fixtures.RetiredOffersID))
	assert.Equal(t, []int32{fixtures.RetiredOffersCurrentNumber}, numbers(listed), "no version is saved")
}

func TestTheVersionsAreListedLatestFirstWithWhoSavedThem(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	listed := versions(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))

	assert.Equal(t, []int32{fixtures.ServiceTermsCurrentNumber, fixtures.ServiceTermsStaleNumber}, numbers(listed))
	authors := lo.Map(listed, func(v staffapi.StaffSignupItemVersion, _ int) staffapi.EmailAddress { return v.CreatedBy.Email })
	assert.Equal(t, []staffapi.EmailAddress{fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledEmail}, authors)
	item := getItem(t, c, testhelper.EID[staffapi.EntityID](fixtures.ServiceTermsID))
	assert.Equal(t, item.CurrentVersion.Value, listed[0], "the latest is the current version")
}

func TestTheVersionsOfAnUnknownItemAreNotFound(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	_, err := c.StaffSignUpItemsListVersions(t.Context(), staffapi.StaffSignUpItemsListVersionsParams{SignUpItemID: testhelper.EID[staffapi.EntityID](999999)})

	testhelper.StaffRefusal(t, err, http.StatusNotFound)
}

func TestDeletingAnUnknownItemIsNotFound(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	err := deleteItem(t, c, testhelper.EID[staffapi.EntityID](999999))

	testhelper.StaffRefusal(t, err, http.StatusNotFound)
}
