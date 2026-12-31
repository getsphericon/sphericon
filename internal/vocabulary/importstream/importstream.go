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
	// Idle is a stream no run of which has started since its settings were saved.
	Idle Phase = "idle"
	// InProgress is a run the app's job reads on (ADR 0350).
	InProgress Phase = "in_progress"
	// Paused is a run stopped short of its end that resumes from its position.
	Paused   Phase = "paused"
	Complete Phase = "complete"
	Failed   Phase = "failed"
)

// Values is every Phase as a string, for the ent enum column typed with it.
func (Phase) Values() []string {
	return []string{string(Idle), string(InProgress), string(Paused), string(Complete), string(Failed)}
}

type Progress struct {
	Created, Updated, Skipped int64
	Processed                 int64
	// Failures counts the run's reads that failed in a row since its last committed page.
	Failures int `json:",omitempty"`
	// StartedAt is when the run started from the beginning: a change made since then may have been
	// missed by a page read before it, so the stream's first reconciliation reads from there.
	StartedAt *time.Time `json:",omitempty"`
	// KeepsSubscribers says that the run keeps whom the service calls subscribed (ADR 0428). A run of a
	// release that did not has none, and a save of the settings keeps this and OwesSubscribers.
	KeepsSubscribers bool `json:",omitempty"`
	// OwesSubscribers says that a run before this one kept none, and that this one has not brought them
	// yet: it goes once the run is complete.
	OwesSubscribers bool `json:",omitempty"`
}

// LacksSubscribers reports whether people of a started stream were read by a run that kept no
// subscriber, and by none since that did to its end.
func (p Progress) LacksSubscribers() bool { return !p.KeepsSubscribers || p.OwesSubscribers }

// State is the configuration and most recent committed position of a single stream.
type State struct {
	// DisplayName is the name the manifest last gave the stream.
	DisplayName    string
	Phase          Phase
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
