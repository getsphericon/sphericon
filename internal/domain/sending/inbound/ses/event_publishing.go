package ses

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// handleEventPublishing reads the event-publishing form: the request is verified by HTTP basic auth
// against the user name and the password the Integration holds, and only then is the body read as
// the event Amazon EventBridge posts: the SES event is its detail, which carries no id of its own,
// and the id is the EventBridge event's, the same on a retry. A body without either is malformed.
func handleEventPublishing(in inbound.Input, s inbound.SESEventPublishingForm) (inbound.Result, error) {
	if err := inbound.VerifyBasicAuth(in.Request, s.User, s.Secret.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	var published struct {
		ID     string          `json:"id"`
		Detail json.RawMessage `json:"detail"`
	}
	if err := json.Unmarshal(in.Request.Body, &published); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not an EventBridge event: %w", inbound.ErrMalformed, err)
	}
	if published.ID == "" || len(published.Detail) == 0 {
		return inbound.Result{}, fmt.Errorf("%w: the EventBridge event has no id or no detail", inbound.ErrMalformed)
	}
	return readEvent(published.ID, published.Detail)
}
