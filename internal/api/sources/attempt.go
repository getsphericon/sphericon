package sources

import (
	"encoding/json"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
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
	payload["action"] = actionOf(m)
	payload["subjectId"] = m.UserID
	payload["visitorId"] = m.AnonymousID
	payload["clientEventId"] = m.MessageID
	payload["email"] = m.Email
	payload["phone"] = m.Phone
	return payload
}

// actionOf is the action an attempt shows: a track's event, the action the intake records for a page
// and a screen, and none for the other calls.
func actionOf(m segmentspec.Message) string {
	switch m.Type {
	case segmentspec.TypePage:
		return eventsourceintake.ActionPageView
	case segmentspec.TypeScreen:
		return eventsourceintake.ActionScreenView
	case segmentspec.TypeTrack:
		return m.Event
	}
	return ""
}
