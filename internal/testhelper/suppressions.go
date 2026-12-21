package testhelper

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// SendingSourceIn is src as a request to the external API names it: its kind, and an Automation's
// or a Topic's id.
func SendingSourceIn(src sendingsource.Source) externalapi.OptSendingSourceInput {
	in := externalapi.SendingSourceInput{Kind: sendingSourceKindIn(src.Kind())}
	if id, ok := src.AutomationID(); ok {
		in.AutomationID = externalapi.NewOptEntityID(EID[externalapi.EntityID](id))
	}
	if id, ok := src.TopicID(); ok {
		in.TopicID = externalapi.NewOptEntityID(EID[externalapi.EntityID](id))
	}
	return externalapi.NewOptSendingSourceInput(in)
}

// sendingSourceKindIn is the external API's name for a Sending source's kind; empty for the zero
// Source, which a request carries as none.
func sendingSourceKindIn(k sendingsource.Kind) externalapi.SendingSourceKind {
	switch k {
	case sendingsource.KindEverything:
		return externalapi.SendingSourceKindEverything
	case sendingsource.KindBroadcasts:
		return externalapi.SendingSourceKindBroadcasts
	case sendingsource.KindAutomation:
		return externalapi.SendingSourceKindAutomation
	case sendingsource.KindTopic:
		return externalapi.SendingSourceKindTopic
	}
	return ""
}
