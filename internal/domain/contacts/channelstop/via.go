package channelstop

import (
	"fmt"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// viaOf reads how an opt-out was made (one of events.UnsubscribedBy*) as the row's own enum, or
// refuses a value that names no way of stopping.
func viaOf(via string) (unsubscribevia.Via, error) {
	v, ok := closedset.ParseValid(via, unsubscribe.ViaValidator)
	if !ok {
		return "", fmt.Errorf("opt-out via %q is no way of stopping", via)
	}
	return v, nil
}
