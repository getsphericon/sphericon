package sources

import "github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"

// item is the normalized facts and, for a single result, the original body Live Events reads.
func item(m eventsourceintake.Message, body []byte) map[string]any {
	payload, err := decodeObject(body)
	if err != nil || payload == nil {
		if m.Kind == 0 {
			return nil
		}
		payload = make(map[string]any)
	}
	payload["action"] = m.Action
	payload["subjectId"] = m.UserID
	payload["visitorId"] = m.AnonymousID
	payload["clientEventId"] = m.MessageID
	payload["email"] = m.Email
	payload["phone"] = m.Phone
	return payload
}
