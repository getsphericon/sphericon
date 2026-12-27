package waitingobservation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/waitingobservation"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

func TestMergeKeepsTheLatestOfEachKind(t *testing.T) {
	early := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	stop := whatsappobservation.Waiting{Kind: whatsappobservation.Stop, At: early, DedupID: "first"}
	later := whatsappobservation.Waiting{Kind: whatsappobservation.Stop, At: early.Add(time.Minute), DedupID: "later"}
	start := whatsappobservation.Waiting{Kind: whatsappobservation.Start, At: early, DedupID: "start"}

	added := waitingobservation.Merge([]whatsappobservation.Waiting{stop}, start)
	replaced := waitingobservation.Merge([]whatsappobservation.Waiting{stop}, later)
	kept := waitingobservation.Merge([]whatsappobservation.Waiting{later}, stop)

	assert.Equal(t, []whatsappobservation.Waiting{stop, start}, added)
	assert.Equal(t, []whatsappobservation.Waiting{later}, replaced)
	assert.Equal(t, []whatsappobservation.Waiting{later}, kept)
}

func TestOptOutWaitsOnlyForAStop(t *testing.T) {
	stop := []whatsappobservation.Waiting{{Kind: whatsappobservation.Start}, {Kind: whatsappobservation.Stop}}
	start := []whatsappobservation.Waiting{{Kind: whatsappobservation.Start}}

	assert.True(t, waitingobservation.OptOutWaits(stop))
	assert.False(t, waitingobservation.OptOutWaits(start))
}
