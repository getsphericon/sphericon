package collect_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ADR 0075: Identify with a local number resolves the Contact that stores it in E.164 instead of
// making a second one; the country comes from the traits or from the Contact another key finds.
func TestCollectIdentifyWithALocalPhoneResolvesTheContactStoredInE164(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()
	identify := func(in collectapi.CollectIdentifyInput) {
		t.Helper()
		err := c.CollectIdentifyCreate(ctx, &in)
		require.NoError(t, err)
	}
	// ContactTexter's phone, +14155550810, written as a US local number.
	identify(collectapi.CollectIdentifyInput{
		VisitorID: "dev-phone-2",
		Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("(415) 555-0810")),
		Traits:    collectapi.NewOptNilJSONObject(collectapi.JSONObject{"country": jx.Raw(`"US"`)}),
	})

	withNumber, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.PhoneContains("5550810")).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.ContactTexterID}, withNumber, "one number in two formats is one Contact")
	v, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-phone-2")).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, v.ContactID)
	assert.Equal(t, int64(fixtures.ContactTexterID), *v.ContactID)
}

// A local number is read with the country of the Contact the email finds (Noah's, DE), so it is not
// refused; the claim gives that Contact no phone (ADR 0171).
func TestCollectIdentifyReadsALocalPhoneWithTheCountryOfTheContactItFindsAndGivesItNone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()

	err := c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "dev-noah",
		Email:     collectapi.NewOptNilEmailAddress(fixtures.ContactNoahEmail),
		Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("030 1234567")),
	})
	require.NoError(t, err)

	noah, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactNoahID)
	require.NoError(t, err)
	assert.Nil(t, noah.Phone, "a claim fills no alias key of a Contact that exists")
}

// A phone that is no number is what a visitor typed into a form: it does not cost the Contact the email
// beside it (ADR 0356).
func TestCollectIdentifyLeavesOutAPhoneThatIsNoNumberBesideAnotherKey(t *testing.T) {
	for name, phone := range map[string]string{"not a number": "call me", "no country": "415 555 0107", "too long": strings.Repeat("1", 300)} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()

			err := env.CollectAcme(t).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
				VisitorID: "dev-typo",
				Email:     collectapi.NewOptNilEmailAddress("typo@example.com"),
				Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone(phone)),
			})

			require.NoError(t, err)
			created, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email("typo@example.com")).Only(ctx)
			require.NoError(t, err)
			assert.Nil(t, created.Phone)
			attempt := scoped.New(env.DB, fixtures.AcmeID).TrackingAttempt().Query().Where(trackingattempt.VisitorID("dev-typo")).OnlyX(ctx)
			assert.Contains(t, attempt.Reason, "the phone was left out")
		})
	}
}

func TestCollectIdentifyRefusesALocalPhoneWithoutACountry(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := env.CollectAcme(t).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "dev-local",
		Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("415 555 0107")),
	})
	testhelper.CollectRefusal(t, err, http.StatusBadRequest)

	withNumber, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.PhoneContains("5550107")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, withNumber)
}
