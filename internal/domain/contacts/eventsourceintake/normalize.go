package eventsourceintake

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

func (u *Module) normalized(ctx context.Context, platform eventsources.Platform, body []byte) ([]*v1.EventSourceResult, error) {
	if u.executor == nil {
		return nil, errNormalization
	}
	version := u.executor.ForwardedSettingsVersion(ctx, platform)
	if version == 0 {
		return nil, errNormalization
	}
	req := &v1.NormalizeEventSourceRequest{ProviderId: platform, SettingsVersion: version, Body: body}
	res, err := u.executor.NormalizeEventSource(ctx, req)
	if err != nil {
		return nil, errNormalization
	}
	results := res.GetResults()
	if res.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED || len(results) == 0 {
		return nil, errNormalization
	}
	return results, nil
}

func toMessage(item *v1.EventSourceResult) (Message, error) {
	message := Message{
		MessageID: item.GetMessageId(), UserID: item.GetUserId(), AnonymousID: item.GetAnonymousId(),
		Email: item.GetEmail(), Phone: item.GetPhone(),
	}
	if occurred := item.GetOccurredAt(); occurred != nil {
		if err := occurred.CheckValid(); err != nil {
			return message, errNormalization
		}
		message.OccurredAt = occurred.AsTime()
	}
	switch operation := item.GetOperation().(type) {
	case *v1.EventSourceResult_Track:
		if operation == nil || operation.Track == nil {
			return message, errNormalization
		}
		message.Kind = Track
		message.Action = operation.Track.GetAction()
		var ok bool
		if message.Properties, ok = businessfacts.ParseObject(operation.Track.GetPropertiesJson()); !ok {
			return message, errNormalization
		}
	case *v1.EventSourceResult_Identify:
		if operation == nil || operation.Identify == nil {
			return message, errNormalization
		}
		message.Kind = Identify
		var ok bool
		if message.Traits, ok = businessfacts.ParseObject(operation.Identify.GetTraitsJson()); !ok {
			return message, errNormalization
		}
	case *v1.EventSourceResult_Ignore:
		if operation == nil || operation.Ignore == nil {
			return message, errNormalization
		}
		message.Kind = Ignore
		message.Reason = operation.Ignore.GetReason()
		message.Why = ignoreWords(operation.Ignore)
	case *v1.EventSourceResult_Refusal:
		if operation == nil || operation.Refusal == nil {
			return message, errNormalization
		}
		message.Kind = Refusal
		message.Reason = operation.Refusal.GetReason()
		message.Why = refusalWords(operation.Refusal)
	default:
		return message, errNormalization
	}
	return message, nil
}

// callOf records Identify, Group and Alias separately from the Event action.
func callOf(result *v1.EventSourceResult) trackingcall.Call {
	switch result.GetCall() {
	case v1.EventSourceCall_EVENT_SOURCE_CALL_UNSPECIFIED, v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK:
		return trackingcall.Event
	case v1.EventSourceCall_EVENT_SOURCE_CALL_IDENTIFY:
		return trackingcall.Identify
	case v1.EventSourceCall_EVENT_SOURCE_CALL_GROUP:
		return trackingcall.Group
	case v1.EventSourceCall_EVENT_SOURCE_CALL_ALIAS:
		return trackingcall.Alias
	}
	return trackingcall.Event
}
