package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentrecord"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// The optional consents in account settings (ADR 0062). MemberMary signed up answering the fixture
// items: the news consent declined, at its first version. InitechMemberMax accepted that version, and
// the line has changed since. OwnerJohn signed up before any item existed and has no record. Mary also
// accepted RetiredOffers, which a Staff member then deleted: her answer stays, and no read lists it.

// The lines of OperatorNewsStale and of OperatorNewsCurrent.
const (
	staleNewsLine   siteapi.SignupItemLine = "I want to read [news from us](https://example.com/news/2026-01-01)"
	currentNewsLine siteapi.SignupItemLine = "I want to read [news from us](https://example.com/news/2026-02-01) about once a month"
)

func optionalConsentKeys(consents *siteapi.SiteOptionalConsentList) []siteapi.SignupItemKey {
	return lo.Map(consents.Items, func(consent siteapi.SiteOptionalConsent, _ int) siteapi.SignupItemKey { return consent.Key })
}

// A consent that does not stand is listed with the current version of its line.
func TestTheReadListsADeclinedConsentAtItsCurrentVersionWithTheDayOfTheAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	consents, err := mary.SiteOptionalConsentsList(t.Context())

	require.NoError(t, err)
	keys := optionalConsentKeys(consents)
	require.Equal(t, []siteapi.SignupItemKey{fixtures.OperatorNewsKey}, keys)
	news := consents.Items[0]
	assert.Equal(t, siteapi.SiteOptionalConsentDecisionDeclined, news.Decision.Value)
	assert.Equal(t, currentNewsLine, news.Line)
	assert.Equal(t, int32(fixtures.OperatorNewsCurrentNumber), news.Version)
	decidedOn := time.Time(news.DecidedAt.Value).UTC().Format(time.DateOnly)
	assert.Equal(t, "2026-01-05", decidedOn)
}

func TestTheReadListsAConsentTheUserNeverAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	consents, err := john.SiteOptionalConsentsList(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteOptionalConsent{{
		Key: fixtures.OperatorNewsKey, Line: currentNewsLine, Version: fixtures.OperatorNewsCurrentNumber,
	}}, consents.Items)
}

// The words the User agreed to stand beside their consent, not the ones the line has now.
func TestTheReadListsAConsentThatStandsAtTheVersionTheUserAccepted(t *testing.T) {
	env := testhelper.Setup(t)
	maxwell := env.SiteActor(t, fixtures.InitechMemberMaxEmail)

	consents, err := maxwell.SiteOptionalConsentsList(t.Context())

	require.NoError(t, err)
	keys := optionalConsentKeys(consents)
	require.Equal(t, []siteapi.SignupItemKey{fixtures.OperatorNewsKey}, keys)
	news := consents.Items[0]
	assert.Equal(t, siteapi.SiteOptionalConsentDecisionAccepted, news.Decision.Value)
	assert.Equal(t, staleNewsLine, news.Line)
	assert.Equal(t, int32(fixtures.OperatorNewsStaleNumber), news.Version)
}

// An Instance with no sign-up items has no optional consent in effect.
func TestWithNoOptionalConsentInEffectTheReadIsEmpty(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithFirstRunKeeping("users.yml"))
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)

	consents, err := oscar.SiteOptionalConsentsList(t.Context())

	require.NoError(t, err)
	assert.Empty(t, consents.Items)
}

func TestGivingAConsentIsRecordedWithTheSourceAccountSettings(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteOptionalConsentsAcceptParams{Key: fixtures.OperatorNewsKey}
	form := &siteapi.SiteOptionalConsentAcceptance{Version: fixtures.OperatorNewsCurrentNumber}

	given, err := mary.SiteOptionalConsentsAccept(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOptionalConsentDecisionAccepted, given.Decision.Value)
	assert.Equal(t, currentNewsLine, given.Line)
	record := latestConsentOf(t, env, fixtures.MemberMaryID)
	assert.Equal(t, consentdecision.AccountSettings, record.Source)
	assert.Equal(t, consentdecision.Accepted, record.Decision)
	assert.Equal(t, int64(fixtures.OperatorNewsCurrentID), record.VersionID)
}

// latestConsentOf is the last answer the User gave to a Sign-up item.
func latestConsentOf(t *testing.T, env *testhelper.TestEnv, userID int64) *ent.ConsentRecord {
	t.Helper()
	record, err := env.Unscoped.ConsentRecord.Query().
		Where(consentrecord.UserID(userID)).Order(ent.Desc(consentrecord.FieldCreatedAt, consentrecord.FieldID)).First(t.Context())
	require.NoError(t, err)
	return record
}

// A consent is withdrawn on the version the User accepted, which the page showed, and is offered again at
// the current one.
func TestWithdrawingAConsentShowsTheCurrentVersion(t *testing.T) {
	env := testhelper.Setup(t)
	maxwell := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	params := siteapi.SiteOptionalConsentsWithdrawParams{Key: fixtures.OperatorNewsKey}
	form := &siteapi.SiteOptionalConsentWithdrawal{Version: fixtures.OperatorNewsStaleNumber}

	withdrawn, err := maxwell.SiteOptionalConsentsWithdraw(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOptionalConsentDecisionWithdrawn, withdrawn.Decision.Value)
	assert.Equal(t, currentNewsLine, withdrawn.Line)
	assert.Equal(t, int32(fixtures.OperatorNewsCurrentNumber), withdrawn.Version)
	record := latestConsentOf(t, env, fixtures.InitechMemberMaxID)
	assert.Equal(t, consentdecision.Withdrawn, record.Decision)
	assert.Equal(t, consentdecision.AccountSettings, record.Source)
	assert.Equal(t, int64(fixtures.OperatorNewsStaleID), record.VersionID, "the version the User had accepted")
}

// Only the version in effect is accepted: the User agrees to the words the page shows now.
func TestGivingAConsentOnAStaleVersionIsRefusedAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteOptionalConsentsAcceptParams{Key: fixtures.OperatorNewsKey}
	form := &siteapi.SiteOptionalConsentAcceptance{Version: fixtures.OperatorNewsStaleNumber}
	before := consentsOf(t, env, fixtures.MemberMaryID)

	_, err := mary.SiteOptionalConsentsAccept(t.Context(), form, params)

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"version"}, lo.Keys(map[string]string(problem.Fields)))
	after := consentsOf(t, env, fixtures.MemberMaryID)
	assert.Equal(t, before, after)
}

// consentsOf are the answers to Sign-up items the User has on record, each with all its fields.
func consentsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	records, err := env.Unscoped.ConsentRecord.Query().Where(consentrecord.UserID(userID)).Order(ent.Asc(consentrecord.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(records, func(record *ent.ConsentRecord, _ int) string { return record.String() })
}

// Account settings changes an optional consent in effect alone: a required acceptance and a notice are
// refused, an item deleted since is not found.
func TestAnItemThatIsNoOptionalConsentInEffectCannotBeWithdrawn(t *testing.T) {
	for name, tc := range map[string]struct {
		key     siteapi.SignupItemKey
		version int32
		status  int
	}{
		"a required acceptance": {fixtures.ServiceTermsKey, fixtures.ServiceTermsCurrentNumber, http.StatusBadRequest},
		"a notice":              {fixtures.DataNoticeKey, fixtures.DataNoticeCurrentNumber, http.StatusBadRequest},
		"a deleted consent":     {fixtures.RetiredOffersKey, fixtures.RetiredOffersCurrentNumber, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteOptionalConsentsWithdrawParams{Key: tc.key}
			form := &siteapi.SiteOptionalConsentWithdrawal{Version: tc.version}
			before := consentsOf(t, env, fixtures.MemberMaryID)

			_, err := mary.SiteOptionalConsentsWithdraw(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := consentsOf(t, env, fixtures.MemberMaryID)
			assert.Equal(t, before, after)
		})
	}
}
