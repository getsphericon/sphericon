package events

import (
	"fmt"
	"strconv"
)

// UserOf is the id of the User an actor is, 0 for any other actor. A User actor whose id is no
// number is an error, never "the system".
func UserOf(actor Actor) (int64, error) {
	if actor.Kind != ActorUser {
		return 0, nil
	}
	id, err := strconv.ParseInt(actor.ID, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("events: the User actor's id %q is no number: %w", actor.ID, err)
	}
	return id, nil
}
