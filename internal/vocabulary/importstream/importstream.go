// Package importstream defines saved configuration and progress for a Connection's Import streams.
package importstream

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
)

type Settings struct {
	Mode       customerimportmode.Mode
	Fields     []string
	SyncMode   string
	Parameters map[string]string
}

type Phase string

const (
	// Idle is the zero value before the first page is attempted.
	Idle Phase = ""
	// InProgress is a run the app's job reads on (ADR 0350).
	InProgress Phase = "in_progress"
	// Paused is a run stopped short of its end that resumes from its position.
	Paused   Phase = "paused"
	Complete Phase = "complete"
	Failed   Phase = "failed"
)

type Progress struct {
	Phase                     Phase
	Created, Updated, Skipped int64
	Processed                 int64
	// Failures counts the run's reads that failed in a row since its last committed page.
	Failures int `json:",omitempty"`
	// StartedAt is when the run started from the beginning: a change made since then may have been
	// missed by a page read before it, so the stream's first reconciliation reads from there.
	StartedAt *time.Time `json:",omitempty"`
}

// State is the configuration and most recent committed position of a single stream.
type State struct {
	Settings       Settings
	Progress       Progress
	Checkpoint     []byte
	OccurredBefore *time.Time
	Revision       int64
}

// Reconciliation is the saved window and adapter checkpoint of one reconciled stream. The window
// moves only once it is read whole.
type Reconciliation struct {
	// Topic is the topic subscription that keeps the stream live, empty of a stream with none.
	Topic string
	// Since is when the reconciliation of a stream with no live topic began: what occurred from then
	// on is live, what occurred before is history (ADR 0044).
	Since      *time.Time `json:",omitempty"`
	From       time.Time
	Until      time.Time
	Checkpoint []byte
	SyncMode   string
	Parameters map[string]string
	// Failures counts the reads of the window that failed in a row since its last committed page.
	Failures int `json:",omitempty"`
}
