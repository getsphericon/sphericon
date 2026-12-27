package sendpolicy_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

func TestEachKindSaysWhatTheLimitsMakeOfIt(t *testing.T) {
	marketing := sendpolicy.Kind{Counts: true, Waits: true, Defers: true}
	broadcast := sendpolicy.Kind{Counts: true, Waits: true, Defers: true, LeavesHeadroom: true}
	own := sendpolicy.Kind{Defers: true}

	assert.Equal(t, broadcast, sendpolicy.KindOf(messagekind.Broadcast))
	assert.Equal(t, marketing, sendpolicy.KindOf(messagekind.Automation))
	assert.Equal(t, own, sendpolicy.KindOf(messagekind.Confirmation))
	assert.Equal(t, own, sendpolicy.KindOf(messagekind.Preference))
	assert.Equal(t, sendpolicy.Kind{}, sendpolicy.KindOf(messagekind.Transactional))
}

// What waits counts: a message held back by the recipient's limits takes a place under them.
func TestAKindThatWaitsCounts(t *testing.T) {
	for _, kind := range messagekind.All() {
		policy := sendpolicy.KindOf(kind)

		assert.False(t, policy.Waits && !policy.Counts, kind)
	}
}
