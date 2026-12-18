package sources

import (
	"bytes"
	"context"
	"encoding/json"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
)

var errNormalization = validation.Unavailable("event source normalization unavailable", i18n.ErrorsEventSourceAdapterUnavailable)

func (h *handler) normalize(ctx context.Context, platform eventsources.Platform, body []byte) ([]*v1.EventSourceResult, error) {
	if h.normalizer == nil {
		return nil, errNormalization
	}
	req := &v1.NormalizeEventSourceRequest{ProviderId: platform, SettingsVersion: providerexecutor.EventSourceSettingsVersion, Body: body}
	res, err := h.normalizer.NormalizeEventSource(ctx, req)
	if err != nil {
		return nil, errNormalization
	}
	results := res.GetResults()
	if res.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED || len(results) == 0 {
		return nil, errNormalization
	}
	return results, nil
}

func toMessage(item *v1.EventSourceResult) (eventsourceintake.Message, error) {
	message := eventsourceintake.Message{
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
		message.Kind = eventsourceintake.Track
		message.Action = operation.Track.GetAction()
		var err error
		message.Properties, err = decodeObject(operation.Track.GetPropertiesJson())
		return message, err
	case *v1.EventSourceResult_Identify:
		if operation == nil || operation.Identify == nil {
			return message, errNormalization
		}
		message.Kind = eventsourceintake.Identify
		var err error
		message.Traits, err = decodeObject(operation.Identify.GetTraitsJson())
		return message, err
	case *v1.EventSourceResult_Ignore:
		if operation == nil || operation.Ignore == nil {
			return message, errNormalization
		}
		message.Kind = eventsourceintake.Ignore
		message.Reason = operation.Ignore.GetReason()
	case *v1.EventSourceResult_Refusal:
		if operation == nil || operation.Refusal == nil {
			return message, errNormalization
		}
		message.Kind = eventsourceintake.Refusal
		message.Reason = operation.Refusal.GetReason()
	default:
		return message, errNormalization
	}
	return message, nil
}

func decodeObject(body []byte) (map[string]any, error) {
	if len(body) == 0 {
		return nil, nil
	}
	if !json.Valid(body) {
		return nil, errNormalization
	}
	var object map[string]any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&object); err != nil || object == nil {
		return nil, errNormalization
	}
	return object, nil
}

// callOf records Identify, Group and Alias separately from the Event action.
func callOf(result *v1.EventSourceResult) trackingattempt.Call {
	switch result.GetCall() {
	case v1.EventSourceCall_EVENT_SOURCE_CALL_UNSPECIFIED, v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK:
		return trackingattempt.CallEvent
	case v1.EventSourceCall_EVENT_SOURCE_CALL_IDENTIFY:
		return trackingattempt.CallIdentify
	case v1.EventSourceCall_EVENT_SOURCE_CALL_GROUP:
		return trackingattempt.CallGroup
	case v1.EventSourceCall_EVENT_SOURCE_CALL_ALIAS:
		return trackingattempt.CallAlias
	}
	return trackingattempt.CallEvent
}
