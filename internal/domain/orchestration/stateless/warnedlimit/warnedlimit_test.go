package warnedlimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/warnedlimit"
)

var (
	sooner = time.Date(2030, 3, 4, 10, 0, 0, 0, time.UTC)
	later  = sooner.Add(time.Hour)
)

func TestTheLimitThatEndsTheBroadcastLaterIsWarnedOf(t *testing.T) {
	cases := []struct {
		name string
		ends warnedlimit.Ends
		want warnedlimit.Limit
	}{
		{"neither holds it back", warnedlimit.Ends{}, warnedlimit.None},
		{"the Send cap alone", warnedlimit.Ends{SendCap: sooner}, warnedlimit.SendCap},
		{"the Provider limit alone", warnedlimit.Ends{ProviderLimit: sooner}, warnedlimit.ProviderLimit},
		{"the Provider limit ends it later", warnedlimit.Ends{SendCap: sooner, ProviderLimit: later}, warnedlimit.ProviderLimit},
		{"the Send cap ends it later", warnedlimit.Ends{SendCap: later, ProviderLimit: sooner}, warnedlimit.SendCap},
		{"both end it alike", warnedlimit.Ends{SendCap: sooner, ProviderLimit: sooner}, warnedlimit.SendCap},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, warnedlimit.Later(c.ends))
		})
	}
}

func TestWhatAReviewWarnsOf(t *testing.T) {
	both := warnedlimit.Ends{SendCap: later, ProviderLimit: sooner}
	cases := []struct {
		name   string
		ends   warnedlimit.Ends
		review warnedlimit.Review
		want   warnedlimit.Limit
	}{
		{
			"within the Send cap's day, short only for what is counted",
			warnedlimit.Ends{SendCap: later},
			warnedlimit.Review{ToStart: true},
			warnedlimit.None,
		},
		{
			"within the Send cap's day, held back at a later start",
			warnedlimit.Ends{SendCap: later},
			warnedlimit.Review{ToStart: true, StartsLater: true},
			warnedlimit.SendCap,
		},
		{"a later start nothing holds back", warnedlimit.Ends{}, warnedlimit.Review{ToStart: true, StartsLater: true}, warnedlimit.None},
		{"a later time of one that is not to start", warnedlimit.Ends{SendCap: later}, warnedlimit.Review{StartsLater: true}, warnedlimit.None},
		{"more than the Send cap's day", warnedlimit.Ends{SendCap: later}, warnedlimit.Review{OverSendCap: true}, warnedlimit.SendCap},
		{"within that day, held back by both", both, warnedlimit.Review{ToStart: true}, warnedlimit.SendCap},
		{
			"the Provider limit of a Broadcast to start",
			warnedlimit.Ends{ProviderLimit: sooner},
			warnedlimit.Review{ToStart: true},
			warnedlimit.ProviderLimit,
		},
		{"the Provider limit of a held or a started one", warnedlimit.Ends{ProviderLimit: sooner}, warnedlimit.Review{}, warnedlimit.None},
		{"a held one over the Send cap's day", both, warnedlimit.Review{OverSendCap: true}, warnedlimit.SendCap},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, warnedlimit.InReview(c.ends, c.review))
		})
	}
}
