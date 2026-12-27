// Package waitingobservation keeps the Consent observations that wait under a WhatsApp user id
// whose number is not known (ADR 0155).
package waitingobservation

import (
	"slices"

	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

// Merge is waiting with o, keeping of each kind the one that occurred last. It writes into waiting.
func Merge(waiting []whatsappobservation.Waiting, o whatsappobservation.Waiting) []whatsappobservation.Waiting {
	i := slices.IndexFunc(waiting, func(w whatsappobservation.Waiting) bool { return w.Kind == o.Kind })
	if i < 0 {
		return append(waiting, o)
	}
	if o.At.After(waiting[i].At) {
		waiting[i] = o
	}
	return waiting
}

// OptOutWaits reports whether a stop waits among them.
func OptOutWaits(waiting []whatsappobservation.Waiting) bool {
	return slices.ContainsFunc(waiting, func(w whatsappobservation.Waiting) bool { return w.Kind == whatsappobservation.Stop })
}
