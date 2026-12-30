package accountcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
)

func TestAsksOfFeed(t *testing.T) {
	for name, tc := range map[string]struct {
		use      accountcheck.FeedUse
		turnedOn bool
		want     bool
	}{
		"a Provider that takes none":            {turnedOn: true},
		"nothing but a feed":                    {use: accountcheck.FeedUse{Taken: true, Alone: true}, want: true},
		"other uses and no feed":                {use: accountcheck.FeedUse{Taken: true}},
		"other uses and a feed":                 {use: accountcheck.FeedUse{Taken: true}, turnedOn: true, want: true},
		"other uses and a feed being turned on": {use: accountcheck.FeedUse{Taken: true, TurningOn: true}, want: true},
	} {
		got, err := accountcheck.AsksOfFeed(tc.use, func() (bool, error) { return tc.turnedOn, nil })
		require.NoError(t, err, name)
		assert.Equal(t, tc.want, got, name)
	}
}
