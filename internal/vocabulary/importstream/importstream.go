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
	Idle       Phase = ""
	InProgress Phase = "in_progress"
	Complete   Phase = "complete"
	Failed     Phase = "failed"
)

type Progress struct {
	Phase                     Phase
	Created, Updated, Skipped int64
	Processed                 int64
}

// State is the configuration and most recent committed position of a single stream.
type State struct {
	Settings       Settings
	Progress       Progress
	Checkpoint     []byte
	OccurredBefore *time.Time
	Revision       int64
}

// Reconciliation is the saved window and adapter checkpoint for one linked order stream.
type Reconciliation struct {
	Topic      string
	From       time.Time
	Until      time.Time
	Checkpoint []byte
	SyncMode   string
	Parameters map[string]string
}
