package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An update writes the form whole (ADR 0203): an empty text clears a field, and a field written
// back as read keeps it. Anchor contact 1 (alice@example.com) has an email, a first name and a last
// name.
func TestSiteContactsUpdateEmptyClearsUnchangedKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactAliceID)}

	body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.FirstName = ""
	})
	got, err := c.SiteContactsUpdate(ctx, body, params)
	require.NoError(t, err)
	assert.Empty(t, got.FirstName, "first name cleared by an empty text")
	assert.Equal(t, "Smith", got.LastName, "unchanged last name kept")
	assert.Equal(t, fixtures.ContactAliceEmail, got.Email, "unchanged email kept")

	// The clear is persisted, not just echoed.
	fetched, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: params.ContactID})
	require.NoError(t, err)
	assert.Empty(t, fetched.FirstName)
	stored := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Nil(t, stored.FirstName, "an empty text is stored as none")
}

// The create answers with the likely typo of the address (ADR 0238): the warning and the suggested
// address, or neither.
func TestSiteContactsCreateAnswersWithALikelyTypo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	create := func(email string) *siteapi.SiteCreatedContact {
		t.Helper()
		// test writes: the create is the operation under test
		created, err := c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(email)}, params)
		require.NoError(t, err)
		return created
	}

	typo := create("typo.person@gmial.com")
	fine := create("fine.person@example.com")

	assert.Equal(t, []siteapi.SiteContactCreateWarning{siteapi.SiteContactCreateWarningEmailTypo}, typo.Warnings)
	assert.Equal(t, siteapi.NewNilEmailAddress("typo.person@gmail.com"), typo.SuggestedEmail)
	assert.Equal(t, "typo.person@gmial.com", typo.Email)
	assert.Empty(t, fine.Warnings)
	assert.True(t, fine.SuggestedEmail.IsNull())
}

// An update that carries the custom fields as read keeps them (ADR 0206, ADR 0415). Fixture contact
// 100 has some.
func TestSiteContactsUpdateKeepsCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](100)}
	before, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams(params))
	require.NoError(t, err)
	require.NotEmpty(t, before.CustomFields.Value)

	body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.ContactID), func(in *siteapi.SiteUpdateContactInput) {
		in.City = "Lisbon"
	})
	got, err := c.SiteContactsUpdate(ctx, body, params)
	require.NoError(t, err)
	assert.Equal(t, before.CustomFields, got.CustomFields)
	assert.Equal(t, "Lisbon", got.City)
	assert.Equal(t, "Liam", got.FirstName, "unchanged first name kept")
}

// An update writes the custom fields it names and keeps the others, a null clears one, and a value of
// another type or a key of no field is refused at its key (ADR 0415).
func TestSiteContactsUpdateChangesTheNamedCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactLiamID)}
	update := func(fields siteapi.JSONObject) (*siteapi.SiteContactResource, error) {
		body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactLiamID, func(in *siteapi.SiteUpdateContactInput) {
			in.CustomFields = siteapi.NewOptNilJSONObject(fields)
		})
		// test writes: the update of the custom fields is the operation under test
		return c.SiteContactsUpdate(ctx, body, params)
	}

	got, err := update(siteapi.JSONObject{"plan": jx.Raw(`"team"`), "is_trial": jx.Raw(`null`)})
	require.NoError(t, err)
	want := siteapi.JSONObject{"plan": jx.Raw(`"team"`), "signup_source": jx.Raw(`"youtube"`), "courses_completed": jx.Raw(`3`)}
	assert.Equal(t, want, got.CustomFields.Value)

	_, err = update(siteapi.JSONObject{"courses_completed": jx.Raw(`"four"`)})
	mistyped := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = update(siteapi.JSONObject{"no_such_field": jx.Raw(`1`)})
	unknown := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, mistyped.Fields, "customFields.courses_completed")
	assert.Contains(t, unknown.Fields, "customFields.no_such_field")
}

// The list's search narrows by a case-insensitive part of the stored email or name, and never
// reaches another Workspace's contact (ContactGlobex, pat@globex.test, belongs to Globex).
func TestSiteContactsListSearchesByEmailAndName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	emails := func(search string) []string {
		res, err := c.SiteContactsList(ctx, siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Search:      siteapi.NewOptString(search),
		})
		require.NoError(t, err)
		listed := res
		out := make([]string, 0, len(listed.Items))
		for _, item := range listed.Items {
			out = append(out, item.Email)
		}
		return out
	}

	assert.Equal(t, []string{fixtures.ContactAliceEmail}, emails("ALICE@Example"), "a hit, whatever the case")
	assert.Equal(t, []string{fixtures.ContactBobEmail}, emails("bob@"), "a part of the address")
	assert.Contains(t, emails("sMITH"), fixtures.ContactAliceEmail, "a part of the last name")
	assert.Empty(t, emails("nobody"), "a miss")
	assert.Empty(t, emails(fixtures.ContactGlobexEmail), "another Workspace's contact is never returned")
}

// Duff's three Contacts at @filter.test: two VIPs (one also in beta), in GB and DE, and a plain one
// in GB.
func TestSiteContactsListFiltersByTagsAndCountry(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	ctx := t.Context()

	emails := func(params siteapi.SiteContactsListParams) []string {
		params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.DuffID)
		params.Search = siteapi.NewOptString("@filter.test")
		res, err := c.SiteContactsList(ctx, params)
		require.NoError(t, err)
		listed := res
		out := make([]string, 0, len(listed.Items))
		for _, item := range listed.Items {
			out = append(out, item.Email)
		}
		return out
	}

	assert.ElementsMatch(t, []string{fixtures.ContactDuffVipGbEmail, fixtures.ContactDuffVipDeEmail},
		emails(siteapi.SiteContactsListParams{Tags: []string{"filter-vip"}}))
	assert.Empty(t, emails(siteapi.SiteContactsListParams{Tags: []string{"filter"}}),
		"a tag matches by its whole name")
	assert.ElementsMatch(t, []string{fixtures.ContactDuffVipGbEmail, fixtures.ContactDuffPlainGbEmail},
		emails(siteapi.SiteContactsListParams{Country: []siteapi.CountryCode{"GB"}}))
	assert.ElementsMatch(t, []string{fixtures.ContactDuffVipGbEmail, fixtures.ContactDuffVipDeEmail, fixtures.ContactDuffPlainGbEmail},
		emails(siteapi.SiteContactsListParams{Country: []siteapi.CountryCode{"GB", "DE"}}), "any of the countries picked")
	assert.Equal(t, []string{fixtures.ContactDuffVipGbEmail}, emails(siteapi.SiteContactsListParams{
		Tags:    []string{"filter-vip"},
		Country: []siteapi.CountryCode{"GB"},
	}), "the filters narrow together")
}

// Tags ride on the contact: create gives them, an update sets the complete set, one written back as
// read keeps it, and every read shows them ordered by name.
func TestSiteContactsCarryTheirTags(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("tagged@example.com"), Tags: []string{"zeta", "alpha"}}, siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "zeta"}, created.Tags)

	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: created.ID}
	writeBack := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateContactInput) {
		in.FirstName = "Tagged"
	})
	kept, err := c.SiteContactsUpdate(ctx, writeBack, params)
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "zeta"}, kept.Tags, "the set written back as read is kept")

	replace := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateContactInput) {
		in.Tags = []string{"beta"}
	})
	replaced, err := c.SiteContactsUpdate(ctx, replace, params)
	require.NoError(t, err)
	assert.Equal(t, []string{"beta"}, replaced.Tags)

	emptied := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateContactInput) {
		in.Tags = nil
	})
	cleared, err := c.SiteContactsUpdate(ctx, emptied, params)
	require.NoError(t, err)
	assert.Empty(t, cleared.Tags, "an empty set clears the tags")

	got, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: created.ID})
	require.NoError(t, err)
	assert.Empty(t, got.Tags)
}

// The list filters by the Topic an email address left, exactly it (ADR 0276): a contact that left
// another Topic, or everything, is not listed, and a Topic given twice lists the contacts of either.
func TestSiteContactsListFiltersByTheTopicLeft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	writer := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	ctx := t.Context()
	leave := func(email string, source sendingsource.Source) {
		// test writes: the opt-out of a Topic is the input of the list filter under test, and no fixture holds one
		_, err := writer.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
			Destination: email, SendingSource: testhelper.SendingSourceIn(source),
		}, externalapi.UnsubscribesCreateParams{})
		require.NoError(t, err)
	}
	leave(fixtures.ContactAliceEmail, sendingsource.Topic(fixtures.TopicPromotionsID))
	leave(fixtures.ContactBobEmail, sendingsource.Topic(fixtures.TopicProductUpdatesID))
	leave(fixtures.ContactCarolEmail, sendingsource.Everything())

	listed := func(topics ...int64) []string {
		res, err := c.SiteContactsList(ctx, siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			LeftTopic:   lo.Map(topics, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) }),
		})
		require.NoError(t, err)
		return lo.Map(res.Items, func(item siteapi.SiteContactListItem, _ int) string { return item.Email })
	}

	assert.Equal(t, []string{fixtures.ContactAliceEmail}, listed(fixtures.TopicPromotionsID))
	assert.Equal(t, []string{fixtures.ContactBobEmail}, listed(fixtures.TopicProductUpdatesID))
	assert.ElementsMatch(t, []string{fixtures.ContactAliceEmail, fixtures.ContactBobEmail}, listed(fixtures.TopicPromotionsID, fixtures.TopicProductUpdatesID))
	assert.Empty(t, listed(fixtures.TopicGlobexID), "a Topic of another Workspace keeps nobody")
}

// The list keeps the Contacts created, and last changed, at the moment asked for or later: Liam was
// created two days before the fixtures' instant, Sophia fifteen, and Emma four, changed a day before.
func TestSiteContactsListFiltersByWhenCreatedAndChanged(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	since := siteapi.NewOptTimestamp(siteapi.Timestamp(env.FixturesNow().Add(-72 * time.Hour)))

	ids := func(params siteapi.SiteContactsListParams) []siteapi.EntityID {
		params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
		res, err := c.SiteContactsList(t.Context(), params)
		require.NoError(t, err)
		out := make([]siteapi.EntityID, 0, len(res.Items))
		for _, item := range res.Items {
			out = append(out, item.ID)
		}
		return out
	}
	liam := testhelper.EID[siteapi.EntityID](fixtures.ContactLiamID)
	emma := testhelper.EID[siteapi.EntityID](fixtures.ContactEmmaID)

	python := siteapi.NewOptString(".python@codebasics.dev")
	assert.Equal(t, []siteapi.EntityID{liam}, ids(siteapi.SiteContactsListParams{Search: python, CreatedAfter: since}))
	sql := siteapi.NewOptString("emma.sql@")
	assert.Empty(t, ids(siteapi.SiteContactsListParams{Search: sql, CreatedAfter: since}))
	assert.Equal(t, []siteapi.EntityID{emma}, ids(siteapi.SiteContactsListParams{Search: sql, UpdatedAfter: since}))
}
