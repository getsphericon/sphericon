package accountcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
)

func TestAsksOfFeed(t *testing.T) {
	for name, tc := range map[string]struct {
		use  accountcheck.FeedUse
		want bool
	}{
		"a Provider that takes none": {use: accountcheck.FeedUse{Wanted: true}},
		"nothing but a feed":         {use: accountcheck.FeedUse{Taken: true, Alone: true}, want: true},
		"other uses and no feed":     {use: accountcheck.FeedUse{Taken: true}},
		"other uses and a feed":      {use: accountcheck.FeedUse{Taken: true, Wanted: true}, want: true},
	} {
		assert.Equal(t, tc.want, accountcheck.AsksOfFeed(tc.use), name)
	}
}
