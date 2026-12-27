package providerexecutor_test

import (
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func TestAThrottledCallIsPutOffForAsLongAsTheServiceAsks(t *testing.T) {
	for name, c := range map[string]struct {
		asked *durationpb.Duration
		want  time.Duration
	}{
		"no wait named":  {nil, 30 * time.Second},
		"a short one":    {durationpb.New(time.Second), 30 * time.Second},
		"a longer one":   {durationpb.New(10 * time.Minute), 10 * time.Minute},
		"a whole day":    {durationpb.New(24 * time.Hour), 6 * time.Hour},
		"a negative one": {durationpb.New(-time.Hour), 30 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			issue := &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: c.asked}
			err := providerexecutor.Throttle(issue, assert.AnError)
			require.ErrorIs(t, err, assert.AnError)
			wait, held := providerexecutor.Postponed(err)
			assert.True(t, held)
			assert.Equal(t, c.want, wait)
		})
	}
}

func TestOnlyAThrottleIsPutOff(t *testing.T) {
	for _, issue := range []*integrationv1.Issue{
		nil,
		{Kind: integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, RetryAfter: durationpb.New(time.Hour)},
		{Kind: integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED},
	} {
		_, held := providerexecutor.Postponed(providerexecutor.Throttle(issue, assert.AnError))
		assert.False(t, held, issue.GetKind())
	}
}
