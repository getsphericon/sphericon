package bad

import (
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/medium"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func withDefault(c channels.Channel) string {
	switch c {
	case channels.Email:
		return "mail"
	default: // want `rule 19: the switch on channels.Channel has a default clause`
		return "other"
	}
}

func missing(c channels.Channel) string {
	switch c { // want `rule 19: the switch on channels.Channel does not name channels.SMS, channels.Telegram`
	case channels.Email:
		return "mail"
	}
	return ""
}

func derived(m medium.Medium) string {
	switch m {
	case medium.Email:
		return "mail"
	default: // want `rule 19: the switch on channels.Channel has a default clause`
		return "other"
	}
}

func deeper(m medium.Deeper) string {
	switch m { // want `rule 19: the switch on channels.Channel does not name channels.Telegram`
	case medium.Deeper(medium.Email), medium.Deeper(medium.SMS):
		return "mail"
	}
	return ""
}

func alias(m medium.Alias) string {
	switch m { // want `rule 19: the switch on channels.Channel does not name channels.Email`
	case channels.SMS, channels.Telegram:
		return "text"
	}
	return ""
}

var partial = map[channels.Channel]string{ // want `rule 19: the map keyed by channels.Channel does not list channels.SMS`
	channels.Email:    "mail",
	channels.Telegram: "bot",
}

type table map[medium.Medium]int

var derivedTable = table{medium.SMS: 1} // want `rule 19: the map keyed by channels.Channel does not list channels.Email, channels.Telegram`

// order stands in for closedset.Order: a generic map type, instantiated with the enum as its key.
type order[T ~string] map[T]int

var genericTable = order[channels.Channel]{channels.Email: 0, channels.SMS: 1} // want `rule 19: the map keyed by channels.Channel does not list channels.Telegram`

func oneChannel(c channels.Channel) string {
	if c == channels.SMS { // want `rule 19: the if on channels.Channel`
		return "sms"
	} else if channels.Telegram != c { // want `rule 19: the if on channels.Channel`
		return "other"
	}
	return "telegram"
}

func compound(c channels.Channel, enabled bool) bool {
	if enabled && c == channels.Email { // want `rule 19: the if on channels.Channel`
		return true
	}
	return false
}

func comparedPredicate(c channels.Channel, enabled bool) bool {
	if (c == channels.SMS) == enabled { // want `rule 19: the if on channels.Channel`
		return true
	}
	return false
}

func deliveryWithDefault(s outboundmessage.DeliveryState) string {
	switch s {
	case outboundmessage.DeliveryStateSent:
		return "sent"
	default: // want `rule 19: the switch on outboundmessage.DeliveryState has a default clause`
		return "other"
	}
}
