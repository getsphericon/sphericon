// Package botcheck tells a bot's Form submit from a person's (ADR 0312, ADR 0315).
package botcheck

import (
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/botcheckbounds"
)

// minFillTime is the shortest a person takes from being shown a form to submitting it. The contract
// states it, so the tracker holds back to the same figure.
const minFillTime = botcheckbounds.FillMillisecondsMin * time.Millisecond

// Caught reports whether a submit whose proof holds is a bot's: its hidden field was filled, or it
// was sent `after` its form was shown, sooner than a person can.
func Caught(honeypot string, after time.Duration) bool {
	return honeypot != "" || after < minFillTime
}
