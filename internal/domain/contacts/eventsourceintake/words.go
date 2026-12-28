package eventsourceintake

import (
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// refusalWords says in the app's words why an adapter refuses a message (ADR 0381). The code and
// its arguments are the adapter's data, and a remote adapter may be newer or older than the app:
// a code the app does not know, no code, or a code without what its words name leaves the adapter's
// own English reason.
func refusalWords(r *v1.EventSourceRefusal) i18n.Text {
	switch r.GetCode() {
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNSPECIFIED:
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BODY_NOT_JSON:
		return i18n.Msg(i18n.ErrorsLiveBodyNotJson, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNEXPECTED_BODY:
		return i18n.Msg(i18n.ErrorsLiveBodyUnexpected, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_BATCH:
		return i18n.Msg(i18n.ErrorsLiveBatchInvalid, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BATCH_TOO_LARGE:
		if limit := r.GetLimit(); limit > 0 {
			return i18n.Msg(i18n.ErrorsMessageBatchTooLarge, map[string]any{"Limit": limit})
		}
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_MESSAGE_NOT_OBJECT:
		return i18n.Msg(i18n.ErrorsLiveMessageNotObject, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NESTED_BATCH:
		return i18n.Msg(i18n.ErrorsLiveBatchNested, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_TYPE:
		return i18n.Msg(i18n.ErrorsLiveTypeMissing, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNKNOWN_TYPE:
		return i18n.Msg(i18n.ErrorsLiveTypeUnknown, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_IDENTITY:
		return i18n.Msg(i18n.ErrorsLiveIdentityMissing, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_TIME:
		if field := r.GetField(); field != "" {
			return i18n.Msg(i18n.ErrorsLiveTimeInvalid, map[string]any{"Field": field})
		}
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_FIELD:
		if field := r.GetField(); field != "" {
			return i18n.Msg(i18n.ErrorsLiveFieldInvalid, map[string]any{"Field": field})
		}
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_MESSAGE_ID:
		return i18n.Msg(i18n.ErrorsEventMessageIdRequired, nil)
	case v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_EVENT_NAME:
		return i18n.Msg(i18n.ErrorsTrackNeedsEvent, nil)
	}
	return i18n.Raw(r.GetReason())
}

// ignoreWords is refusalWords for a message an adapter ignores. What it ignores of a provider's own
// webhook has no code.
func ignoreWords(i *v1.EventSourceIgnore) i18n.Text {
	switch i.GetCode() {
	case v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_UNSPECIFIED:
	case v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_GROUP_CALL:
		return i18n.Msg(i18n.ErrorsLiveGroupCall, nil)
	case v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_ALIAS_CALL:
		return i18n.Msg(i18n.ErrorsLiveAliasCall, nil)
	case v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_OTHER_CALL:
		return i18n.Msg(i18n.ErrorsLiveUnnamedCall, nil)
	}
	return i18n.Raw(i.GetReason())
}
