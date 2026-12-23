package consentorder_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// An observation changes a consent state only when it occurred later than the one that set it
// (ADR 0154): within one bot by its update_id, otherwise by time, and of the same moment the
// refusal wins.
func TestLater(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	const botA, botB = 1, 2
	cases := []struct {
		name     string
		standing consentorder.Occurrence
		next     consentorder.Occurrence
		refusal  bool
		later    bool
	}{
		{"a later grant", consentorder.At(t0), consentorder.At(t0.Add(time.Second)), false, true},
		{"an earlier grant", consentorder.At(t0), consentorder.At(t0.Add(-time.Second)), false, false},
		{"a grant of the same moment", consentorder.At(t0), consentorder.At(t0), false, false},
		{"a refusal of the same moment", consentorder.At(t0), consentorder.At(t0), true, true},
		{"a refusal of the same microsecond", consentorder.At(t0), consentorder.At(t0.Add(time.Nanosecond)), true, true},
		{"a later update of the bot dated earlier", consentorder.Occurrence{At: t0, IntegrationID: botA, Sequence: 100},
			consentorder.Occurrence{At: t0.Add(-time.Minute), IntegrationID: botA, Sequence: 101}, false, true},
		{"an earlier update of the bot dated later", consentorder.Occurrence{At: t0, IntegrationID: botA, Sequence: 101},
			consentorder.Occurrence{At: t0.Add(time.Minute), IntegrationID: botA, Sequence: 100}, true, false},
		{"another bot's update is ordered by time", consentorder.Occurrence{At: t0, IntegrationID: botA, Sequence: 101},
			consentorder.Occurrence{At: t0.Add(time.Second), IntegrationID: botB, Sequence: 7}, false, true},
		{"an unnumbered observation after a numbered one", consentorder.Occurrence{At: t0, IntegrationID: botA, Sequence: 101},
			consentorder.At(t0.Add(-time.Second)), true, false},
		{"the bot's observation without a number is ordered by time", consentorder.Occurrence{At: t0, IntegrationID: botA, Sequence: 101},
			consentorder.Occurrence{At: t0.Add(time.Second), IntegrationID: botA}, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.later, consentorder.Later(c.next, &c.standing, c.refusal))
		})
	}
}

func TestLaterNothingStandingAdmitsAnything(t *testing.T) {
	assert.True(t, consentorder.Later(consentorder.At(time.Time{}), nil, false))
}

// Of two observations by time alone, a grant orders them strictly: exactly one is later unless they
// are the same moment, and a refusal wins the tie, so which state stands never depends on the order
// the observations arrived in.
func TestLaterByTimeIsAStrictOrderAndARefusalWinsATie(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
		a := consentorder.At(base.Add(time.Duration(rapid.Int64Range(0, 5).Draw(t, "a")) * time.Second))
		b := consentorder.At(base.Add(time.Duration(rapid.Int64Range(0, 5).Draw(t, "b")) * time.Second))
		c := consentorder.At(base.Add(time.Duration(rapid.Int64Range(0, 5).Draw(t, "c")) * time.Second))

		aOverB, bOverA := consentorder.Later(a, &b, false), consentorder.Later(b, &a, false)
		chain := aOverB && consentorder.Later(b, &c, false)

		assert.Equal(t, !a.At.Equal(b.At), aOverB != bOverA, "of two different moments exactly one is later, of one none")
		assert.False(t, chain && !consentorder.Later(a, &c, false), "transitive")
		assert.Equal(t, !a.At.Before(b.At), consentorder.Later(a, &b, true), "a refusal wins the tie: it is replaced only by an earlier one")
	})
}

// Within one bot the update number orders, whatever the times say, and strictly.
func TestLaterWithinOneBotIsOrderedByItsNumber(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		at := func(label string) time.Time {
			return time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(rapid.Int64Range(0, 100).Draw(t, label)) * time.Second)
		}
		a := consentorder.Occurrence{At: at("aAt"), IntegrationID: 7, Sequence: rapid.Int64Range(1, 5).Draw(t, "aSeq")}
		b := consentorder.Occurrence{At: at("bAt"), IntegrationID: 7, Sequence: rapid.Int64Range(1, 5).Draw(t, "bSeq")}
		refusal := rapid.Bool().Draw(t, "refusal")

		assert.Equal(t, a.Sequence > b.Sequence, consentorder.Later(a, &b, refusal))
	})
}

var provenances = []provenance.Confirmation{
	provenance.Carried, provenance.DoubleOptIn, provenance.Keyword,
	provenance.ImportedConfirmation, provenance.Grandfathered,
}

// The order of evidence (ADR 0077): the person's own act first, then consent collected elsewhere
// with its evidence, then a prior basis an admin asserted, then the one a change of address carried.
func TestTheStrongestProvenanceIsThePersonsOwnAct(t *testing.T) {
	assert.True(t, consentorder.Stronger(provenance.DoubleOptIn, provenance.Keyword))
	assert.True(t, consentorder.Stronger(provenance.Keyword, provenance.ImportedConfirmation))
	assert.True(t, consentorder.Stronger(provenance.ImportedConfirmation, provenance.Grandfathered))
	assert.True(t, consentorder.Stronger(provenance.Grandfathered, provenance.Carried))
}

// Stronger is a strict total order over the provenances: of two different ones exactly one is
// stronger, none is stronger than itself, and it is transitive, so which Confirmation stands never
// depends on the order they were recorded in.
func TestStrongerIsAStrictTotalOrder(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		pick := rapid.SampledFrom(provenances)
		a, b, c := pick.Draw(t, "a"), pick.Draw(t, "b"), pick.Draw(t, "c")

		aOverB, bOverA := consentorder.Stronger(a, b), consentorder.Stronger(b, a)
		chain := aOverB && consentorder.Stronger(b, c)
		ac := consentorder.Stronger(a, c)
		itself := consentorder.Stronger(a, a)

		assert.False(t, itself, "%s is not stronger than itself", a)
		assert.Equal(t, a != b, aOverB != bOverA, "of two different provenances exactly one is stronger, of one none")
		assert.False(t, chain && !ac, "%s > %s > %s implies %s > %s", a, b, c, a, c)
	})
}

func TestAnOptOutByAnotherRouteTakesOverAnAPIOne(t *testing.T) {
	assert.True(t, consentorder.TakesOver(unsubscribevia.API, unsubscribevia.Link))
	assert.False(t, consentorder.TakesOver(unsubscribevia.API, unsubscribevia.API), "an API opt-out never takes over another")
	assert.False(t, consentorder.TakesOver(unsubscribevia.Link, unsubscribevia.Link), "only an API opt-out is taken over")
	assert.False(t, consentorder.TakesOver(unsubscribevia.Link, unsubscribevia.API))
}
