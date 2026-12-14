package sources

import (
	"encoding/json"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
)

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
	payload["action"] = m.Action()
	payload["subjectId"] = m.UserID
	payload["visitorId"] = m.AnonymousID
	payload["clientEventId"] = m.MessageID
	payload["email"] = m.Email
	payload["phone"] = m.Phone
	return payload
}
