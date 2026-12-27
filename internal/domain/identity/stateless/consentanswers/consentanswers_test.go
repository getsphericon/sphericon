package consentanswers_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

var (
	terms   = consentanswers.Item{VersionID: 11, Key: "terms", Kind: signupitemkind.RequiredAcceptance, Version: 2}
	privacy = consentanswers.Item{VersionID: 12, Key: "privacy", Kind: signupitemkind.RequiredAcceptance, Version: 1}
	news    = consentanswers.Item{VersionID: 21, Key: "news", Kind: signupitemkind.OptionalConsent, Version: 1}
	notice  = consentanswers.Item{VersionID: 31, Key: "notice", Kind: signupitemkind.Notice, Version: 1}
	items   = []consentanswers.Item{terms, privacy, news, notice}
)

// refused is the fields a refused decision names; the decision must have been refused.
func refused(t *testing.T, err error) []string {
	t.Helper()
	fields, ok := errors.AsType[*validation.FieldsError](err)
	require.Truef(t, ok, "refused, got %v", err)
	return slices.Sorted(maps.Keys(fields.Messages()))
}

func TestEveryAnsweredItemIsRecordedAndEveryNoticeShown(t *testing.T) {
	entries, err := consentanswers.Decide(items, []consentanswers.Answer{
		{Key: "terms", Version: 2, Accepted: true},
		{Key: "privacy", Version: 1, Accepted: true},
		{Key: "news", Version: 1, Accepted: false},
	})

	require.NoError(t, err)
	assert.Equal(t, []consentanswers.Entry{
		{VersionID: terms.VersionID, Decision: consentdecision.Accepted},
		{VersionID: privacy.VersionID, Decision: consentdecision.Accepted},
		{VersionID: news.VersionID, Decision: consentdecision.Declined},
		{VersionID: notice.VersionID, Decision: consentdecision.Shown},
	}, entries)
}

func TestAnOptionalConsentLeftOutIsNotRecorded(t *testing.T) {
	entries, err := consentanswers.Decide(items, []consentanswers.Answer{
		{Key: "terms", Version: 2, Accepted: true},
		{Key: "privacy", Version: 1, Accepted: true},
	})

	require.NoError(t, err)
	recorded := lo.Map(entries, func(e consentanswers.Entry, _ int) int64 { return e.VersionID })
	assert.Equal(t, []int64{terms.VersionID, privacy.VersionID, notice.VersionID}, recorded)
}

func TestARequiredAcceptanceAnsweredUntickedIsRefusedOnTheBoxOfItsAnswer(t *testing.T) {
	_, err := consentanswers.Decide(items, []consentanswers.Answer{
		{Key: "news", Version: 1, Accepted: true},
		{Key: "terms", Version: 2, Accepted: false},
		{Key: "privacy", Version: 1, Accepted: false},
	})

	fields := refused(t, err)
	assert.Equal(t, []string{"signupItems[1].accepted", "signupItems[2].accepted"}, fields)
}

func TestARequiredAcceptanceNotAnsweredIsRefusedOnTheAnswers(t *testing.T) {
	_, err := consentanswers.Decide(items, []consentanswers.Answer{
		{Key: "terms", Version: 2, Accepted: true},
		{Key: "news", Version: 1, Accepted: true},
	})

	fields := refused(t, err)
	assert.Equal(t, []string{"signupItems"}, fields)
}

func TestAnUnknownItemAStaleVersionOrATwiceNamedItemRefusesTheForm(t *testing.T) {
	valid := []consentanswers.Answer{{Key: "terms", Version: 2, Accepted: true}, {Key: "privacy", Version: 1, Accepted: true}}
	cases := map[string]consentanswers.Answer{
		"unknown item":  {Key: "gone", Version: 1, Accepted: true},
		"stale version": {Key: "news", Version: 0, Accepted: true},
		"named twice":   {Key: "terms", Version: 2, Accepted: true},
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := consentanswers.Decide(items, append(slices.Clone(valid), extra))

			fields := refused(t, err)
			assert.Equal(t, []string{"signupItems"}, fields)
		})
	}
}

func TestWithNoItemsInEffectNothingIsAskedOrRecorded(t *testing.T) {
	entries, err := consentanswers.Decide(nil, nil)

	require.NoError(t, err)
	assert.Empty(t, entries)
}

// genItems draws the items in effect: distinct keys, each kind, one of two versions.
func genItems(t *rapid.T) []consentanswers.Item {
	keys := rapid.SliceOfDistinct(rapid.SampledFrom([]string{"a", "b", "c", "d"}), rapid.ID).Draw(t, "keys")
	kinds := []signupitemkind.Kind{signupitemkind.RequiredAcceptance, signupitemkind.OptionalConsent, signupitemkind.Notice}
	items := make([]consentanswers.Item, len(keys))
	for i, key := range keys {
		items[i] = consentanswers.Item{
			VersionID: int64(i + 1), Key: key,
			Kind:    rapid.SampledFrom(kinds).Draw(t, "kind"),
			Version: rapid.IntRange(1, 2).Draw(t, "version"),
		}
	}
	return items
}

// genAnswers draws answers that may name items not in effect, other versions and an item twice.
func genAnswers(t *rapid.T) []consentanswers.Answer {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) consentanswers.Answer {
		return consentanswers.Answer{
			Key:      rapid.SampledFrom([]string{"a", "b", "c", "d", "e"}).Draw(t, "key"),
			Version:  rapid.IntRange(1, 2).Draw(t, "version"),
			Accepted: rapid.Bool().Draw(t, "accepted"),
		}
	}), 0, 6).Draw(t, "answers")
}

// genTakenAnswers draws a form that is taken: each required acceptance ticked at its current
// version, any other item answered or not, ticked or not.
func genTakenAnswers(t *rapid.T, items []consentanswers.Item) []consentanswers.Answer {
	var answers []consentanswers.Answer
	for _, it := range items {
		required := it.Kind == signupitemkind.RequiredAcceptance
		if required || rapid.Bool().Draw(t, "answered") {
			answers = append(answers, consentanswers.Answer{Key: it.Key, Version: it.Version, Accepted: required || rapid.Bool().Draw(t, "accepted")})
		}
	}
	return answers
}

// wellFormed reports whether every answer names an item in effect, once, at its current version.
func wellFormed(items []consentanswers.Item, answers []consentanswers.Answer) bool {
	byKey := lo.KeyBy(items, func(it consentanswers.Item) string { return it.Key })
	keys := lo.Map(answers, func(a consentanswers.Answer, _ int) string { return a.Key })
	current := lo.EveryBy(answers, func(a consentanswers.Answer) bool { return byKey[a.Key].Version == a.Version && byKey[a.Key].Key != "" })
	return current && len(lo.Uniq(keys)) == len(keys)
}

// allAccepted reports whether every required acceptance is answered ticked.
func allAccepted(items []consentanswers.Item, answers []consentanswers.Answer) bool {
	required := lo.Filter(items, func(it consentanswers.Item, _ int) bool { return it.Kind == signupitemkind.RequiredAcceptance })
	return lo.EveryBy(required, func(it consentanswers.Item) bool {
		return lo.ContainsBy(answers, func(a consentanswers.Answer) bool { return a.Key == it.Key && a.Accepted })
	})
}

// A form is taken exactly when every answer names an item in effect once at its current version
// and every required acceptance is ticked; a refusal records nothing.
func TestAFormIsTakenExactlyWhenWellFormedAndEveryRequiredAcceptanceIsTicked(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		items := genItems(t)
		answers := genAnswers(t)

		entries, err := consentanswers.Decide(items, answers)

		want := wellFormed(items, answers) && allAccepted(items, answers)
		assert.Equal(t, want, err == nil, "taken")
		recordedOnRefusal := lo.Ternary(err != nil, entries, nil)
		assert.Empty(t, recordedOnRefusal, "a refusal records nothing")
	})
}

// A taken form records each required acceptance accepted, each notice shown, and nothing twice or
// outside the items in effect.
func TestATakenFormRecordsEveryRequiredAcceptanceAndNoticeOnceAtItsCurrentVersion(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		items := genItems(t)
		answers := genTakenAnswers(t, items)

		entries, err := consentanswers.Decide(items, answers)

		require.NoError(t, err)
		versions := lo.Map(entries, func(e consentanswers.Entry, _ int) int64 { return e.VersionID })
		assert.Equal(t, lo.Uniq(versions), versions, "no version twice")
		byVersion := lo.KeyBy(entries, func(e consentanswers.Entry) int64 { return e.VersionID })
		inEffect := lo.KeyBy(items, func(it consentanswers.Item) int64 { return it.VersionID })
		assert.True(t, lo.EveryBy(entries, func(e consentanswers.Entry) bool { _, ok := inEffect[e.VersionID]; return ok }))
		required := lo.Filter(items, func(it consentanswers.Item, _ int) bool { return it.Kind == signupitemkind.RequiredAcceptance })
		notices := lo.Filter(items, func(it consentanswers.Item, _ int) bool { return it.Kind == signupitemkind.Notice })
		assert.True(t, lo.EveryBy(required, func(it consentanswers.Item) bool {
			return byVersion[it.VersionID].Decision == consentdecision.Accepted
		}))
		assert.True(t, lo.EveryBy(notices, func(it consentanswers.Item) bool {
			return byVersion[it.VersionID].Decision == consentdecision.Shown
		}))
	})
}

func TestOnlyAnOptionalConsentLeftOutIsAnsweredUnticked(t *testing.T) {
	given := []consentanswers.Answer{{Key: "terms", Version: 2, Accepted: true}}

	all := consentanswers.DeclineUnanswered(items, given)

	assert.Equal(t, []consentanswers.Answer{
		{Key: "terms", Version: 2, Accepted: true},
		{Key: "news", Version: 1},
	}, all)
}

func TestAnAnsweredOptionalConsentIsKeptAsGiven(t *testing.T) {
	given := []consentanswers.Answer{{Key: "news", Version: 1, Accepted: true}}

	all := consentanswers.DeclineUnanswered(items, given)

	assert.Equal(t, given, all)
}
