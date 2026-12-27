package optionalconsents_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/optionalconsents"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

var (
	terms  = consentanswers.Item{VersionID: 12, Key: "terms", Kind: signupitemkind.RequiredAcceptance, Version: 2}
	news   = consentanswers.Item{VersionID: 22, Key: "news", Kind: signupitemkind.OptionalConsent, Line: "the words of now", Version: 2}
	notice = consentanswers.Item{VersionID: 31, Key: "notice", Kind: signupitemkind.Notice, Version: 1}
)

// The version of the news item before its current one.
const (
	earlierVersion   = 1
	earlierVersionID = 21
)

// answered is a current answer to the news item, at its current version or the earlier one.
func answered(decision consentdecision.Decision, version int) *optionalconsents.Answer {
	versionID := map[int]int64{earlierVersion: earlierVersionID, news.Version: news.VersionID}[version]
	return &optionalconsents.Answer{VersionID: versionID, Version: version, Line: "the words of the time", Decision: decision}
}

func TestGivingAnOptionalConsentRecordsItAcceptedOnTheCurrentVersion(t *testing.T) {
	entry, err := optionalconsents.Change(news, answered(consentdecision.Declined, news.Version), news.Version, true)

	require.NoError(t, err)
	assert.Equal(t, &consentanswers.Entry{VersionID: news.VersionID, Decision: consentdecision.Accepted}, entry)
}

// The User takes back the words they agreed to, whatever the line says now.
func TestWithdrawingAConsentGivenToAnEarlierVersionRecordsItOnThatVersion(t *testing.T) {
	entry, err := optionalconsents.Change(news, answered(consentdecision.Accepted, earlierVersion), earlierVersion, false)

	require.NoError(t, err)
	assert.Equal(t, &consentanswers.Entry{VersionID: earlierVersionID, Decision: consentdecision.Withdrawn}, entry)
}

func TestAConsentGivenToAnEarlierVersionIsChangedAtNoOtherVersionThanItsOwnOrTheCurrentOne(t *testing.T) {
	given := answered(consentdecision.Accepted, earlierVersion)

	_, withdrawnAtTheCurrent := optionalconsents.Change(news, given, news.Version, false)
	_, givenAtTheEarlier := optionalconsents.Change(news, given, earlierVersion, true)

	require.ErrorIs(t, withdrawnAtTheCurrent, optionalconsents.ErrStaleVersion)
	require.ErrorIs(t, givenAtTheEarlier, optionalconsents.ErrStaleVersion)
}

func TestAConsentNeverAnsweredIsGivenAndOneNeverGivenHasNothingToWithdraw(t *testing.T) {
	given, err := optionalconsents.Change(news, nil, news.Version, true)
	require.NoError(t, err)
	withdrawn, err := optionalconsents.Change(news, nil, news.Version, false)
	require.NoError(t, err)

	assert.Equal(t, &consentanswers.Entry{VersionID: news.VersionID, Decision: consentdecision.Accepted}, given)
	assert.Nil(t, withdrawn)
}

func TestOnlyAnOptionalConsentAtItsCurrentVersionIsGiven(t *testing.T) {
	cases := map[string]struct {
		item    consentanswers.Item
		version int
		refusal error
	}{
		"required acceptance": {terms, terms.Version, optionalconsents.ErrNotOptional},
		"notice":              {notice, notice.Version, optionalconsents.ErrNotOptional},
		"stale version":       {news, earlierVersion, optionalconsents.ErrStaleVersion},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			entry, err := optionalconsents.Change(c.item, nil, c.version, true)

			require.ErrorIs(t, err, c.refusal)
			assert.Nil(t, entry)
		})
	}
}

// The words by the switch are the ones the User agreed to while the consent stands, and the current
// ones otherwise.
func TestTheVersionShownIsTheAcceptedOneWhileTheConsentStands(t *testing.T) {
	cases := map[string]struct {
		answer *optionalconsents.Answer
		line   string
		number int
	}{
		"never answered": {nil, news.Line, news.Version},
		"given":          {answered(consentdecision.Accepted, earlierVersion), "the words of the time", earlierVersion},
		"never given":    {answered(consentdecision.Declined, earlierVersion), news.Line, news.Version},
		"taken back":     {answered(consentdecision.Withdrawn, earlierVersion), news.Line, news.Version},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			shown := optionalconsents.Shown(news, c.answer)

			assert.Equal(t, c.line, shown.Line)
			assert.Equal(t, c.number, shown.Version)
			assert.Equal(t, c.answer != nil, shown.Decision != nil)
		})
	}
}

// Whatever the User answered before, the consent is given after a change exactly when the change
// gives it, and a change records nothing when the consent is already as asked at the current
// version.
func TestAChangeLeavesTheConsentGivenExactlyWhenItGivesIt(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawAnswer(t)
		accepted := rapid.Bool().Draw(t, "accepted")

		entry, err := optionalconsents.Change(news, before, shown(before, accepted), accepted)
		require.NoError(t, err)

		assert.Equal(t, accepted, givenAfter(before, entry))
		assert.Equal(t, alreadyAsAsked(before, accepted), entry == nil)
	})
}

// shown is the version a change is made on: the one the consent stands at when it is withdrawn, the
// current one otherwise.
func shown(before *optionalconsents.Answer, accepted bool) int {
	if !accepted && givenAfter(before, nil) {
		return before.Version
	}
	return news.Version
}

// drawAnswer is a current answer to the news item, at its current version or an older one, or
// none.
func drawAnswer(t *rapid.T) *optionalconsents.Answer {
	if !rapid.Bool().Draw(t, "answered") {
		return nil
	}
	decision := rapid.SampledFrom([]consentdecision.Decision{
		consentdecision.Accepted, consentdecision.Declined, consentdecision.Withdrawn,
	}).Draw(t, "decision")
	return answered(decision, rapid.SampledFrom([]int{news.Version, earlierVersion}).Draw(t, "version"))
}

// givenAfter is whether the consent is given once the entry, if any, is recorded.
func givenAfter(before *optionalconsents.Answer, entry *consentanswers.Entry) bool {
	if entry != nil {
		return entry.Decision == consentdecision.Accepted
	}
	return before != nil && before.Decision == consentdecision.Accepted
}

// alreadyAsAsked is whether the answer before already is what the change asks: given at the
// current version, or not given.
func alreadyAsAsked(before *optionalconsents.Answer, accepted bool) bool {
	given := before != nil && before.Decision == consentdecision.Accepted
	if accepted {
		return given && before.Version == news.Version
	}
	return !given
}
