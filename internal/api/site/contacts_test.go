package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteContactsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
	form := fakeContactForm(gofakeit.New(1))
	form.FirstName = ""

	_, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	contact, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Get(t.Context(), fixtures.ContactLiamID)
	require.NoError(t, err)
	assert.Empty(t, contact.FirstName)
	assert.Equal(t, form.LastName, *contact.LastName)
	assert.Equal(t, form.Email, contact.Email.String())
	assert.Equal(t, form.City, *contact.City)
}

func TestSiteContactsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}

	contact, err := john.SiteContactsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, contact.Email)
}

// The create answers with the likely typo of the address (ADR 0238): the warning and the suggested address.
func TestSiteContactsCreateWarnsOfALikelyTypo(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Email = siteapi.NewOptString("typo.person@gmial.com")

	contact, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "typo.person@gmial.com", contact.Email)
	assert.Equal(t, []siteapi.SiteContactCreateWarning{siteapi.SiteContactCreateWarningEmailTypo}, contact.Warnings)
	assert.Equal(t, siteapi.NewNilEmailAddress("typo.person@gmail.com"), contact.SuggestedEmail)
}

// Only a likely typo is warned of: that an address is disposable or a role's is not told here.
func TestSiteContactsCreateDoesNotWarnOfAnAddressWithoutATypo(t *testing.T) {
	for name, email := range map[string]string{
		"a fine address":            "fine.person@example.com",
		"a disposable role address": "sales@mailinator.com",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewContactForm(gofakeit.New(1))
			form.Email = siteapi.NewOptString(email)

			contact, err := john.SiteContactsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Empty(t, contact.Warnings)
			assert.True(t, contact.SuggestedEmail.IsNull())
		})
	}
}

func TestSiteContactsCreateStoresTheAddressTrimmedAndLowerCased(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Email = siteapi.NewOptString("  New.Person@Example.com ")

	created, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Contact.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, "new.person@example.com", stored.Email.String())
	assert.Equal(t, form.FirstName.Value, *stored.FirstName)
	assert.Equal(t, form.LastName.Value, *stored.LastName)
	assert.Equal(t, form.City.Value, *stored.City)
}

// A new contact answers with its tags ordered by name.
func TestSiteContactsCreateWithTags(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Tags = []string{"zeta", "alpha"}

	contact, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "zeta"}, contact.Tags)
}

// The tags of an update are the complete set: Alice carries newsletter and vip.
func TestSiteContactsUpdateSetsTheTags(t *testing.T) {
	for name, tags := range map[string][]string{
		"kept":     {fixtures.TagNewsletterName, fixtures.TagVipName},
		"replaced": {"beta"},
		"cleared":  {},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
			form := fakeContactForm(gofakeit.New(1))
			form.Tags = tags

			contact, err := john.SiteContactsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tags, contact.Tags)
		})
	}
}

// An update without custom fields keeps every one of them (ADR 0206, ADR 0415).
func TestSiteContactsUpdateKeepsCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
	form := fakeContactForm(gofakeit.New(1))

	contact, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.JSONObject{
		"plan": jx.Raw(`"pro"`), "signup_source": jx.Raw(`"youtube"`), "courses_completed": jx.Raw(`3`), "is_trial": jx.Raw(`false`),
	}, contact.CustomFields.Value)
}

// An update writes the custom fields it names, clears one given null and keeps the others (ADR 0415).
func TestSiteContactsUpdateChangesTheNamedCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
	form := fakeContactForm(gofakeit.New(1))
	form.CustomFields = siteapi.NewOptNilJSONObject(siteapi.JSONObject{"plan": jx.Raw(`"team"`), "is_trial": jx.Raw(`null`)})

	contact, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.JSONObject{
		"plan": jx.Raw(`"team"`), "signup_source": jx.Raw(`"youtube"`), "courses_completed": jx.Raw(`3`),
	}, contact.CustomFields.Value)
}

// A value of another type, or a key of no field, is refused at its key (ADR 0415).
func TestSiteContactsUpdateRefusesACustomField(t *testing.T) {
	for name, fields := range map[string]siteapi.JSONObject{
		"courses_completed": {"courses_completed": jx.Raw(`"four"`)},
		"no_such_field":     {"no_such_field": jx.Raw(`1`)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
			form := fakeContactForm(gofakeit.New(1))
			form.CustomFields = siteapi.NewOptNilJSONObject(fields)

			_, err := john.SiteContactsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "customFields."+name)
		})
	}
}

// The search narrows by a case-insensitive part of the stored email or name, and never reaches
// another Workspace's contact.
func TestSiteContactsListSearches(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, tc := range map[string]struct {
		search string
		want   []string
	}{
		"email in another case":       {"ALICE@Example", []string{fixtures.ContactAliceEmail}},
		"part of the email":           {"bob@", []string{fixtures.ContactBobEmail}},
		"part of the last name":       {"sMITH", []string{fixtures.ContactAliceEmail}},
		"nobody":                      {"nobody", []string{}},
		"another Workspace's contact": {fixtures.ContactGlobexEmail, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.AcmeID), Search: siteapi.NewOptString(tc.search)}

			contacts, err := john.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, contactEmails(contacts))
		})
	}
}

// Duff's three Contacts at @filter.test: two VIPs (one also in beta), in GB and DE, and a plain one in GB.
func TestSiteContactsListFiltersByTagsAndCountry(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	vipGB, vipDE, plainGB := fixtures.ContactDuffVipGbEmail, fixtures.ContactDuffVipDeEmail, fixtures.ContactDuffPlainGbEmail
	for name, tc := range map[string]struct {
		tags      []string
		countries []siteapi.CountryCode
		want      []string
	}{
		"tag":               {tags: []string{"filter-vip"}, want: []string{vipGB, vipDE}},
		"part of a tag":     {tags: []string{"filter"}, want: []string{}},
		"country":           {countries: []siteapi.CountryCode{"GB"}, want: []string{vipGB, plainGB}},
		"either country":    {countries: []siteapi.CountryCode{"GB", "DE"}, want: []string{vipGB, vipDE, plainGB}},
		"tag and a country": {tags: []string{"filter-vip"}, countries: []siteapi.CountryCode{"GB"}, want: []string{vipGB}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{
				WorkspaceID: eid(fixtures.DuffID),
				Search:      siteapi.NewOptString("@filter.test"),
				Tags:        tc.tags,
				Country:     tc.countries,
			}

			contacts, err := dan.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, contactEmails(contacts))
		})
	}
}

// The list filters by the Topic an email address left, exactly it (ADR 0276): of BcTopic's Contacts
// Alice left Promotions, and the others left broadcasts, an Automation or everything.
func TestSiteContactsListFiltersByTheTopicLeft(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	alice := fixtures.ContactBcTopicAliceEmail
	for name, tc := range map[string]struct {
		topics []siteapi.EntityID
		want   []string
	}{
		"the Topic left":            {[]siteapi.EntityID{eid(fixtures.TopicBcTopicPromotionsID)}, []string{alice}},
		"a Topic nobody left":       {[]siteapi.EntityID{eid(fixtures.TopicBcTopicOtherID)}, []string{}},
		"either Topic":              {[]siteapi.EntityID{eid(fixtures.TopicBcTopicPromotionsID), eid(fixtures.TopicBcTopicOtherID)}, []string{alice}},
		"another Workspace's Topic": {[]siteapi.EntityID{eid(fixtures.TopicErasedOffersID)}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.BcTopicID), LeftTopic: tc.topics}

			contacts, err := owner.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, contactEmails(contacts))
		})
	}
}

// The list keeps the Contacts created, and last changed, at the moment asked for or later: Liam was
// created two days before the fixtures' instant, Sophia fifteen, and Emma four, changed a day before.
func TestSiteContactsListFiltersByWhenCreatedAndChanged(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	since := siteapi.NewOptTimestamp(siteapi.Timestamp(env.FixturesNow().Add(-72 * time.Hour)))
	for name, tc := range map[string]struct {
		params siteapi.SiteContactsListParams
		want   []string
	}{
		"created since":     {siteapi.SiteContactsListParams{Search: siteapi.NewOptString(".python@codebasics.dev"), CreatedAfter: since}, []string{fixtures.ContactLiamEmail}},
		"created before it": {siteapi.SiteContactsListParams{Search: siteapi.NewOptString("emma.sql@"), CreatedAfter: since}, []string{}},
		"changed since":     {siteapi.SiteContactsListParams{Search: siteapi.NewOptString("emma.sql@"), UpdatedAfter: since}, []string{fixtures.ContactEmmaEmail}},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.AcmeID)

			contacts, err := john.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, contactEmails(contacts))
		})
	}
}

// contactEmails is the addresses of the listed Contacts, in the list's order.
func contactEmails(contacts *siteapi.SiteContactsListOK) []string {
	return lo.Map(contacts.Items, func(contact siteapi.SiteContactListItem, _ int) string { return contact.Email })
}
