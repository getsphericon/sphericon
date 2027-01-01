package consentstamps_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An observation changes a consent state only when it occurred later than the one that set it
// (ADR 0154); the order's combinations are consentorder's, here one case per outcome.
func TestAnObservationIsAdmittedOnlyWhenItOccurredLater(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		next     consentorder.Occurrence
		admitted bool
	}{
		{"a later grant", consentorder.At(t0.Add(time.Second)), true},
		{"an earlier grant", consentorder.At(t0.Add(-time.Second)), false},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, fixtures.AcmeID)
			k := consentstamps.Key{Channel: channels.Telegram, Destination: strconv.Itoa(9100 + i), Source: sendingsource.Everything()}
			first, err := consentstamps.New().Admit(t.Context(), s, consentstamps.Observation{Key: k, Fact: consentstamps.OptOut, Occurred: consentorder.At(t0), Refusal: true})
			require.NoError(t, err)
			require.True(t, first, "nothing has set the state yet")

			admitted, err := consentstamps.New().Admit(t.Context(), s, consentstamps.Observation{Key: k, Fact: consentstamps.OptOut, Occurred: c.next, Refusal: false})

			require.NoError(t, err)
			assert.Equal(t, c.admitted, admitted)
		})
	}
}

func TestAnObservationWithoutItsTimeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	k := consentstamps.Key{Channel: channels.Telegram, Destination: "9199", Source: sendingsource.Everything()}

	_, err := consentstamps.New().Admit(t.Context(), scoped.New(env.DB, fixtures.AcmeID), consentstamps.Observation{Key: k, Fact: consentstamps.OptOut, Refusal: true})

	require.ErrorIs(t, err, consentstamps.ErrNoOccurrence)
}
