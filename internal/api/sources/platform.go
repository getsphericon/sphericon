package sources

import (
	"encoding/json"
	"strings"

	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
)

// platform is what differs between the customer data platforms that speak the Segment spec: its
// path and how it turns a request body into a message. Both share the parser of the spec; a
// difference of a platform (how it batches, retries or names its time) is its own method's.
type platform interface {
	// name is the platform's name as a path segment, the Source of its tracking attempts and the
	// platform of its Event sources.
	name() string
	// platform is the platform of the Event sources that receive here.
	platform() eventsources.Platform
	// message reads the body of one request.
	message(body []byte) (segmentspec.Message, error)
}

// segment is Segment's webhook destination: the message as the spec says it.
type segment struct{}

func (segment) name() string { return paths.SourceSegment }

func (segment) platform() eventsources.Platform { return eventsource.PlatformSegment }

func (segment) message(body []byte) (segmentspec.Message, error) { return segmentspec.Parse(body) }

// rudderstack is RudderStack's webhook destination: the same message with RudderStack's own fields
// (`rudderId`, `request_ip`, `channel`) alongside, which the spec's parser leaves in Raw.
type rudderstack struct{}

func (rudderstack) name() string { return paths.SourceRudderStack }

func (rudderstack) platform() eventsources.Platform { return eventsource.PlatformRudderstack }

func (rudderstack) message(body []byte) (segmentspec.Message, error) { return segmentspec.Parse(body) }

// item is the request as a tracking attempt stores it: the body, with the facts Live Events reads
// under their own names (action, subjectId, visitorId, clientEventId, email, phone). A body that is
// no JSON object is stored as nothing.
func item(m segmentspec.Message, body []byte) map[string]any {
	payload := m.Raw
	if payload == nil {
		decoder := json.NewDecoder(strings.NewReader(string(body)))
		decoder.UseNumber()
		if decoder.Decode(&payload) != nil {
			return nil
		}
	}
	payload["action"] = m.Event
	payload["subjectId"] = m.UserID
	payload["visitorId"] = m.AnonymousID
	payload["clientEventId"] = m.MessageID
	payload["email"] = m.Email
	payload["phone"] = m.Phone
	return payload
}
