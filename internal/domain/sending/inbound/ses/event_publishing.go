package ses

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// handleEventPublishing reads the event-publishing form: the request is verified by HTTP basic auth
// against the user name and the password the Integration holds, and only then is the body read as
// the SES event itself. The event's id is its eventId; a body without one is malformed.
func handleEventPublishing(in inbound.Input, s inbound.SESEventPublishingForm) (inbound.Result, error) {
	if err := inbound.VerifyBasicAuth(in.Request, s.User, s.Secret.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	var head struct {
		EventID string `json:"eventId"`
	}
	if err := json.Unmarshal(in.Request.Body, &head); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not an SES event: %w", inbound.ErrMalformed, err)
	}
	if head.EventID == "" {
		return inbound.Result{}, fmt.Errorf("%w: the SES event has no eventId", inbound.ErrMalformed)
	}
	return readEvent(head.EventID, in.Request.Body)
}
