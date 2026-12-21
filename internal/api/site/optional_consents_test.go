package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// The optional consents in account settings (ADR 0062). MemberMary signed up answering the fixture
// items: the news consent declined. OwnerJohn signed up before any item existed and has no record.

// optionalConsents is the User's optional consents, each as its key and current decision ("none"
// with no answer).
func optionalConsents(t *testing.T, site *siteapi.Client) []string {
	t.Helper()
	res, err := site.SiteOptionalConsentsList(t.Context())
	require.NoError(t, err)
	return lo.Map(res.Items, func(c siteapi.SiteOptionalConsent, _ int) string {
		return string(c.Key) + ": " + string(c.Decision.Or("none"))
	})
}

func setOptionalConsent(t *testing.T, site *siteapi.Client, key, version string, accepted bool) (*siteapi.SiteOptionalConsent, error) {
	t.Helper()
	if accepted {
		// test writes: giving or withdrawing the consent in account settings is the operation under test: every caller asserts the answer it records or the refusal
		return site.SiteOptionalConsentsAccept(t.Context(), &siteapi.SiteOptionalConsentAcceptance{
			Version: siteapi.LegalDocumentLabel(version),
		}, siteapi.SiteOptionalConsentsAcceptParams{Key: siteapi.SignupItemKey(key)})
	}
	// test writes: giving or withdrawing the consent in account settings is the operation under test: every caller asserts the answer it records or the refusal
	return site.SiteOptionalConsentsWithdraw(t.Context(), &siteapi.SiteOptionalConsentWithdrawal{
		Version: siteapi.LegalDocumentLabel(version),
	}, siteapi.SiteOptionalConsentsWithdrawParams{Key: siteapi.SignupItemKey(key)})
}

func TestTheReadListsEachOptionalConsentInEffectWithTheUsersCurrentAnswer(t *testing.T) {
	env := testhelper.Setup(t)

	mary := optionalConsents(t, env.SiteActor(t, fixtures.MemberMaryEmail))
	john := optionalConsents(t, env.SiteActor(t, fixtures.OwnerJohnEmail))

	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": declined"}, mary)
	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": none"}, john)
}

func TestTheReadShowsTheCurrentVersionAndWhenTheAnswerWasGiven(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteOptionalConsentsList(t.Context())
	require.NoError(t, err)

	titles := lo.Map(res.Items, func(c siteapi.SiteOptionalConsent, _ int) string { return c.Title })
	require.Equal(t, []string{"News from us"}, titles)
	news := res.Items[0]
	assert.Equal(t, "News from us", news.Title)
	assert.Equal(t, siteapi.LegalDocumentLabel(fixtures.OperatorNewsCurrentLabel), news.Version)
	decidedOn := time.Time(news.DecidedAt.Value).UTC().Format(time.DateOnly)
	assert.Equal(t, "2026-01-05", decidedOn)
}

// An Instance with no sign-up items has no optional consent in effect: the read of a User there is
// empty.
func TestWithNoOptionalConsentInEffectTheReadIsEmpty(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithFirstRunKeeping("users.yml"))

	consents := optionalConsents(t, env.SiteActor(t, fixtures.OutsiderOscarEmail))

	assert.Empty(t, consents)
}

// Mary accepted RetiredOffers, which a Staff member then deleted: her answer stays, and the read
// lists only the consents in effect.
func TestAConsentOfAnItemNotInEffectIsNotListed(t *testing.T) {
	env := testhelper.Setup(t)

	consents := optionalConsents(t, env.SiteActor(t, fixtures.MemberMaryEmail))

	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": declined"}, consents)
}

func TestGivingAndWithdrawingAConsentEachChangeTheCurrentAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	given, err := setOptionalConsent(t, mary, fixtures.OperatorNewsKey, fixtures.OperatorNewsCurrentLabel, true)
	require.NoError(t, err)
	afterGiving := optionalConsents(t, mary)
	_, err = setOptionalConsent(t, mary, fixtures.OperatorNewsKey, fixtures.OperatorNewsCurrentLabel, false)
	require.NoError(t, err)
	afterWithdrawing := optionalConsents(t, mary)

	assert.Equal(t, siteapi.SiteOptionalConsentDecisionAccepted, given.Decision.Value)
	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": accepted"}, afterGiving)
	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": withdrawn"}, afterWithdrawing)
}

func TestAChangeIsRecordedWithTheSourceAccountSettings(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setOptionalConsent(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.OperatorNewsKey, fixtures.OperatorNewsCurrentLabel, true)
	require.NoError(t, err)

	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	news, ok := lo.Find(records, func(r consentrecords.Record) bool { return r.Key == fixtures.OperatorNewsKey })
	require.True(t, ok)
	assert.Equal(t, consentdecision.AccountSettings, news.Source)
	assert.Equal(t, consentdecision.Accepted, news.Decision)
}

func TestARequiredAcceptanceOrANoticeCannotBeChangedInAccountSettings(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	before := currentAnswers(t, env, fixtures.MemberMaryID)
	cases := map[string][2]string{
		"required acceptance": {fixtures.ServiceTermsKey, fixtures.ServiceTermsCurrentLabel},
		"notice":              {fixtures.DataNoticeKey, fixtures.DataNoticeCurrentLabel},
	}
	for name, item := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := setOptionalConsent(t, mary, item[0], item[1], false)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			answers := currentAnswers(t, env, fixtures.MemberMaryID)
			assert.Equal(t, before, answers)
		})
	}
}

func TestAChangeOnAStaleVersionIsRefusedAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := setOptionalConsent(t, mary, fixtures.OperatorNewsKey, "an-older-version", true)

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/version"}, lo.Keys(testhelper.FieldDetails(problem.Errors)))
	consents := optionalConsents(t, mary)
	assert.Equal(t, []string{fixtures.OperatorNewsKey + ": declined"}, consents)
}

func TestAConsentNotInEffectIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	cases := map[string]string{
		"deleted": fixtures.RetiredOffersKey,
		"unknown": "no-such-item",
	}
	for name, key := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := setOptionalConsent(t, mary, key, fixtures.OperatorNewsCurrentLabel, true)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}
