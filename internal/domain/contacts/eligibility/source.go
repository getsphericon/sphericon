package eligibility

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Sending sources — the unit a destination unsubscribes from. A source is
// automatic, never hand-authored: it IS the sender. All broadcasts share one
// scope; each automation is its own; "everything" is the reserved deliberate
// "leave entirely" opt-out (only ever an unsubscribe scope, never a send source).
const (
	SourceBroadcasts = "broadcasts"
	SourceEverything = "everything"
)

// AutomationSource is the per-automation unsubscribe scope.
func AutomationSource(automationID int64) string {
	return fmt.Sprintf("automation:%d", automationID)
}

// ParseAutomationSource is the inverse of AutomationSource: it returns the
// automation id when src is an "automation:<id>" scope, and false otherwise.
func ParseAutomationSource(src string) (int64, bool) {
	rest, ok := strings.CutPrefix(src, "automation:")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// ErrInvalidSource refuses a sending source that is none of `broadcasts`, `everything` and
// `automation:<id>`.
var ErrInvalidSource = validation.RefuseField(fieldname.SendingSource, "consent: sendingSource must be broadcasts, everything or automation:<id>", i18n.ErrorsSendingSourceInvalid)

// CheckSource holds src to the grammar of a sending source: `broadcasts`, `everything` or
// `automation:<id>`; anything else is ErrInvalidSource. Whether the Automation of an
// `automation:<id>` source exists is its owner's to say.
func CheckSource(src string) error {
	if _, isAutomation := ParseAutomationSource(src); isAutomation || src == SourceBroadcasts || src == SourceEverything {
		return nil
	}
	return ErrInvalidSource
}
