package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func erased(t *testing.T) func(origin string) float64 {
	t.Helper()
	value := metricstest.ScrapeMetrics(t).Reader(t)
	return func(origin string) float64 {
		return value("contacts_writes_total", map[string]string{"op": "erased", "origin": origin})
	}
}

// An Erasure counts the Contact it erases under the door it was asked at: an API token's under
// api, a User's under manual.
func TestAnErasureCountsTheContactItErasesUnderTheDoorOfItsRequester(t *testing.T) {
	for name, tc := range map[string]struct {
		by     contacterasure.Requester
		origin string
	}{
		"an API token": {apiRequester, "api"},
		"a User":       {contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: fixtures.OwnerJohnID}, "manual"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			metricstest.StartMetrics(t)

			// test writes: Erase is the operation under test
			err := testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.InitechID), contacterasure.Identifier{ContactID: fixtures.ContactErasableID}, tc.by)

			require.NoError(t, err)
			got := erased(t)(tc.origin)
			assert.InDelta(t, 1, got, 0)
		})
	}
}

// A requester of a kind that has no door is refused before anything is erased.
func TestAnErasureOfAnUnknownKindOfRequesterIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: Erase is the operation under test
	err := testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.InitechID), contacterasure.Identifier{ContactID: fixtures.ContactErasableID}, contacterasure.Requester{Kind: "robot"})

	require.ErrorContains(t, err, `no origin for a requester of kind "robot"`)
	kept := contactExists(t, env, fixtures.ContactErasableID)
	assert.True(t, kept)
}

// The Instance erases a User's Contacts itself, and counts them under the instance
// origin, not under the User's door.
func TestTheErasureOfAUsersContactIsCountedUnderTheInstanceOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return testhelper.Module[*contacterasure.UseCase](env).EraseOfUsersIn(t.Context(), tx, fixtures.ActivityPerryID)
	})

	require.NoError(t, err)
	got := erased(t)
	assert.InDelta(t, 1, got("instance"), 0)
	assert.Zero(t, got("manual"))
}
