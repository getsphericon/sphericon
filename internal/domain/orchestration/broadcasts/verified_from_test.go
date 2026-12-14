package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// A Broadcast already scheduled whose From leaves the verified domains is still held when it sends
// (unverified_domain): saving is not a start, and the start was legitimate. The refusal at the
// start is the site and external API's tests. Relay's scheduled one is from news.relay.test, a
// domain that is not verified.
func TestAScheduledBroadcastWhoseFromLosesItsDomainIsStillHeldAtSendTime(t *testing.T) {
	d := newRelayDelivery(t, time.Now)
	ctx := d.t.Context()

	_, err := d.del.Plan(ctx, d.s, fixtures.BroadcastBcRelayScheduledNewsID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.UnverifiedDomain, held.Reason)
}
