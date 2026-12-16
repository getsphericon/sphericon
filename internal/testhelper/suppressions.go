package testhelper

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// SendingSourceIn is src as a request to the external API names it: its kind, and an Automation's
// or a Topic's id.
func SendingSourceIn(src sendingsource.Source) externalapi.OptSendingSourceInput {
	in := externalapi.SendingSourceInput{Kind: externalapi.SendingSourceKind(src.Kind())}
	if id, ok := src.AutomationID(); ok {
		in.AutomationId = externalapi.NewOptEntityId(EID[externalapi.EntityId](id))
	}
	if id, ok := src.TopicID(); ok {
		in.TopicId = externalapi.NewOptEntityId(EID[externalapi.EntityId](id))
	}
	return externalapi.NewOptSendingSourceInput(in)
}
