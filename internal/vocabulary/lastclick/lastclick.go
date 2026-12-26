// Package lastclick is a Contact's last human click that earns a credit (ADR 0064): what sent the
// clicked message, the message, the Channel it was on and the time of the click. What is credited to
// it, an Order or another figure, is the reader's.
package lastclick

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Click is the click, with the message's Channel (ADR 0211) and the click's time.
type Click struct {
	Source    Source
	MessageID int64
	Channel   channels.Channel
	At        time.Time
}

// Source is what sent the clicked message: a Broadcast (BroadcastSource) or the send Step of an
// Automation's version (AutomationSource), never both and never neither.
type Source interface {
	isSource()
}

// BroadcastSource is a Broadcast's message.
type BroadcastSource struct {
	BroadcastID int64
}

func (BroadcastSource) isSource() {}

// AutomationSource is an Automation's message, with the version and the Step that sent it (ADR
// 0122), as the click Event names them, so a Step's figure outlives the message (ADR 0191).
type AutomationSource struct {
	automationstep.Sender
}

func (AutomationSource) isSource() {}
