package sources_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The app's own limit on what one delivery normalizes to is worded in the Instance's language for
// Live events (ADR 0381). The stub stands for an adapter that hands back more than the limit: the
// Segment-format adapters refuse such a batch themselves, with a code.
func TestMoreResultsThanTheLimitReadInTheInstancesLanguageInLiveEvents(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	results := make([]*v1.EventSourceResult, providerexec.MaxEventSourceOperations+1)
	for i := range results {
		results[i] = &v1.EventSourceResult{MessageId: "m", UserId: "user-1"}
	}
	env := setup(t, testhelper.WithLocale(t, "es"), testhelper.WithProviderExecutor(normalizedAdapter{Registry: registry, results: results}))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Contains(t, problem, "batch exceeds the limit of 100 messages")
	reasons := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.Source("segment")).Select(trackingattempt.FieldReason).StringsX(t.Context())
	tooLarge := i18n.TIn(i18n.Spanish, i18n.ErrorsMessageBatchTooLarge, map[string]any{"Limit": 100})
	assert.Contains(t, reasons, tooLarge)
}

// liveReasons is the reason of each Segment attempt Live events keep of Stark, in the order they were stored.
func liveReasons(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.Source("segment")).
		Order(ent.Asc(trackingattempt.FieldID)).Select(trackingattempt.FieldReason).StringsX(t.Context())
}

// A batch over the limit is refused by the Segment adapter itself, which answers the sender in
// English; Live events word its code with the limit (ADR 0381).
func TestABatchOverTheLimitReadsInTheInstancesLanguageInLiveEvents(t *testing.T) {
	item := map[string]any{"type": "track", "userId": "user-1", "event": "Seen", "messageId": "m"}
	body := testhelper.Document(t, map[string]any{"batch": slices.Repeat([]any{item}, providerexec.MaxEventSourceOperations+1)})
	env := setup(t, testhelper.WithLocale(t, "es"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Contains(t, problem, "batch exceeds the limit of 100 messages")
	reasons := liveReasons(t, env)
	tooLarge := i18n.TIn(i18n.Spanish, i18n.ErrorsMessageBatchTooLarge, map[string]any{"Limit": 100})
	assert.Contains(t, reasons, tooLarge)
}

// One refused and one ignored message of a batch read in the Instance's language, live and as a
// test delivery, where a refusal carries no words of the app's around it.
func TestARefusedAndAnIgnoredMessageOfABatchReadInTheInstancesLanguage(t *testing.T) {
	const body = `{"batch":[
		{"type":"track","userId":"user-1","event":"Seen","messageId":"bad-time","timestamp":"yesterday"},
		{"type":"group","userId":"user-1","groupId":"g-1","messageId":"a-group"}]}`
	badTime := invalidTimestamp()
	groupCall := i18n.TIn(i18n.Spanish, i18n.ErrorsLiveGroupCall, nil)
	cases := map[string]struct{ path, refused string }{
		"live":            {segmentPath, rejectedInSpanish(badTime)},
		"a test delivery": {segmentTestPath, badTime.In(i18n.Spanish)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "es"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: body})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			reasons := liveReasons(t, env)
			assert.Subset(t, reasons, []string{c.refused, groupCall})
		})
	}
}

// The sender of a refused message is answered with the adapter's English reason.
func TestTheSenderOfARefusedMessageIsAnsweredInTheAdaptersEnglish(t *testing.T) {
	env := setup(t, testhelper.WithLocale(t, "es"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey,
		body: `{"batch":[{"type":"track","userId":"user-1","event":"Seen","messageId":"m","timestamp":"yesterday"}]}`})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Equal(t, "the event was refused: timestamp is not an RFC 3339 time", problem)
}

// A message with an unreadable timestamp and no messageId is told of for the timestamp, which is
// what the adapter's code names, whether it is the whole body or one message of a batch.
func TestAMessageWithAnUnreadableTimestampAndNoMessageIDNamesTheTimestamp(t *testing.T) {
	const message = `{"type":"track","userId":"user-1","event":"Seen","timestamp":"yesterday"}`
	const refusedForTime = "the event was refused: timestamp is not an RFC 3339 time"
	badTime := invalidTimestamp()
	said := badTime.In(i18n.Spanish)
	cases := map[string]struct{ path, body, reason, answered string }{
		"live": {segmentPath, message, said, refusedForTime},
		"live, in a batch": {segmentPath, testhelper.Document(t, map[string]any{"batch": []json.RawMessage{json.RawMessage(message)}}),
			rejectedInSpanish(badTime), refusedForTime},
		"a test delivery": {segmentTestPath, message, said,
			"the event was refused: No sample messages could be parsed"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "es"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: c.body})

			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			problem := problemOf(t, rec)
			assert.Equal(t, c.answered, problem)
			reasons := liveReasons(t, env)
			assert.Equal(t, []string{c.reason}, reasons)
		})
	}
}

// invalidTimestamp is the refusal of an unreadable timestamp field.
func invalidTimestamp() i18n.Text {
	return i18n.Msg(i18n.ErrorsLiveTimeInvalid, map[string]any{"Field": "timestamp"})
}

// rejectedInSpanish is what Live events say of an event refused for why.
func rejectedInSpanish(why i18n.Text) string {
	return i18n.Joined(": ", i18n.Msg(i18n.ErrorsEventRejected, nil), why).In(i18n.Spanish)
}

func refused(code v1.EventSourceRefusalCode, field string, limit uint32) *v1.EventSourceResult {
	return &v1.EventSourceResult{Operation: &v1.EventSourceResult_Refusal{Refusal: &v1.EventSourceRefusal{
		Code: code, Field: field, Limit: limit, Reason: fmt.Sprintf("adapter words of refusal %d %q %d", code, field, limit),
	}}}
}

func ignored(code v1.EventSourceIgnoreCode) *v1.EventSourceResult {
	return &v1.EventSourceResult{Operation: &v1.EventSourceResult_Ignore{Ignore: &v1.EventSourceIgnore{
		Code: code, Reason: fmt.Sprintf("adapter words of ignore %d", code),
	}}}
}

// stubbed is an env of the Instance in locale whose adapter answers results to whatever it is sent.
func stubbed(t *testing.T, locale string, results []*v1.EventSourceResult) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	return setup(t, testhelper.WithLocale(t, locale),
		testhelper.WithProviderExecutor(normalizedAdapter{Registry: registry, results: results}))
}

// Every code of the contract has words in each language of the Instance. A code the contract gains
// fails this test until it is given a row here, and so words.
func TestEveryCodeOfTheContractReadsInEachLanguage(t *testing.T) {
	refusals := []struct {
		code  v1.EventSourceRefusalCode
		field string
		limit uint32
		en    string
		id    i18n.ID
	}{
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BODY_NOT_JSON,
			en: "the body is not valid JSON", id: i18n.ErrorsLiveBodyNotJson},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNEXPECTED_BODY,
			en: "the body is valid JSON of a shape the source does not take", id: i18n.ErrorsLiveBodyUnexpected},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_BATCH,
			en: "a batch must be a nonempty array of messages", id: i18n.ErrorsLiveBatchInvalid},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BATCH_TOO_LARGE, limit: 7,
			en: "batch exceeds the limit of 7 messages", id: i18n.ErrorsMessageBatchTooLarge},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_MESSAGE_NOT_OBJECT,
			en: "the message is not a JSON object", id: i18n.ErrorsLiveMessageNotObject},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NESTED_BATCH,
			en: "nested batches are not accepted", id: i18n.ErrorsLiveBatchNested},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_TYPE,
			en: "the message has no type", id: i18n.ErrorsLiveTypeMissing},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNKNOWN_TYPE,
			en: "the source does not take a message of this type", id: i18n.ErrorsLiveTypeUnknown},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_IDENTITY,
			en: "the message names no one: it needs a user ID or an anonymous ID", id: i18n.ErrorsLiveIdentityMissing},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_TIME, field: "sentAt",
			en: "sentAt is not an RFC 3339 time", id: i18n.ErrorsLiveTimeInvalid},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_FIELD, field: "{{.Limit}}",
			en: "the field {{.Limit}} has the wrong type", id: i18n.ErrorsLiveFieldInvalid},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_MESSAGE_ID,
			en: "messageId is required: supply a stable ID and reuse it on retries", id: i18n.ErrorsEventMessageIdRequired},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_EVENT_NAME,
			en: "a track needs the name of its event", id: i18n.ErrorsTrackNeedsEvent},
	}
	ignores := []struct {
		code v1.EventSourceIgnoreCode
		en   string
		id   i18n.ID
	}{
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_GROUP_CALL,
			en: "a group call is not recorded", id: i18n.ErrorsLiveGroupCall},
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_ALIAS_CALL,
			en: "an alias call is not recorded", id: i18n.ErrorsLiveAliasCall},
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_OTHER_CALL,
			en: "this type of call is not recorded", id: i18n.ErrorsLiveUnnamedCall},
	}

	size := len(refusals) + len(ignores)
	results := make([]*v1.EventSourceResult, 0, size)
	en, es := make([]string, 0, size), make([]string, 0, size)
	// The unspecified code of each enum has no words of its own.
	refusalCodes, ignoreCodes := make([]int32, 1, 1+len(refusals)), make([]int32, 1, 1+len(ignores))
	for _, r := range refusals {
		results = append(results, refused(r.code, r.field, r.limit))
		refusalCodes = append(refusalCodes, int32(r.code))
		args := map[string]any{"Field": r.field, "Limit": r.limit}
		en, es = append(en, r.en), append(es, i18n.TIn(i18n.Spanish, r.id, args))
	}
	for _, i := range ignores {
		results = append(results, ignored(i.code))
		ignoreCodes = append(ignoreCodes, int32(i.code))
		en, es = append(en, i.en), append(es, i18n.TIn(i18n.Spanish, i.id, nil))
	}
	assert.ElementsMatch(t, slices.Collect(maps.Keys(v1.EventSourceRefusalCode_name)), refusalCodes)
	assert.ElementsMatch(t, slices.Collect(maps.Keys(v1.EventSourceIgnoreCode_name)), ignoreCodes)

	for locale, words := range map[string][]string{"en": en, "es": es} {
		t.Run(locale, func(t *testing.T) {
			env := stubbed(t, locale, results)

			rec := deliver(t, env, delivery{path: segmentTestPath, key: segmentKey, body: "{}"})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			reasons := liveReasons(t, env)
			assert.Equal(t, words, reasons)
		})
	}
}

// A code this version does not know, no code at all, and a code that came without what its words
// name leave the adapter's own words: a remote adapter may be newer than the app, or older.
func TestARefusalTheAppCannotWordShowsTheAdaptersReason(t *testing.T) {
	results := []*v1.EventSourceResult{
		refused(v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNSPECIFIED, "", 0),
		refused(v1.EventSourceRefusalCode(999), "", 0),
		refused(v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BATCH_TOO_LARGE, "", 0),
		refused(v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_TIME, "", 0),
		refused(v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_FIELD, "", 0),
		ignored(v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_UNSPECIFIED),
		ignored(v1.EventSourceIgnoreCode(999)),
	}
	words := []string{
		`adapter words of refusal 0 "" 0`, `adapter words of refusal 999 "" 0`, `adapter words of refusal 4 "" 0`,
		`adapter words of refusal 10 "" 0`, `adapter words of refusal 11 "" 0`,
		"adapter words of ignore 0", "adapter words of ignore 999",
	}
	env := stubbed(t, "es", results)

	rec := deliver(t, env, delivery{path: segmentTestPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	reasons := liveReasons(t, env)
	assert.Subset(t, reasons, words)
}

// A body that is no JSON, and a message that names no messageId, are refused by the adapter in
// English and said in Live events in the Instance's language (ADR 0381).
func TestAnAdaptersRefusalReadsInTheInstancesLanguage(t *testing.T) {
	notJSON := i18n.TIn(i18n.Spanish, i18n.ErrorsLiveBodyNotJson, nil)
	needsID := i18n.Msg(i18n.ErrorsEventMessageIdRequired, nil)
	const (
		noID      = `{"type":"track","userId":"u-1","event":"Seen"}`
		noSamples = "the event was refused: No sample messages could be parsed"
	)
	cases := map[string]struct{ path, body, reason, answered string }{
		"not JSON":           {segmentPath, `{"type":`, notJSON, "the event was refused: the body is not valid JSON"},
		"not JSON, a sample": {segmentTestPath, `{"type":`, notJSON, noSamples},
		"no messageId": {segmentPath, noID,
			rejectedInSpanish(needsID),
			"the event was refused: messageId is required: supply a stable ID and reuse it on retries"},
		"no messageId, a sample": {segmentTestPath, noID,
			needsID.In(i18n.Spanish), noSamples},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "es"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: c.body})

			problem := problemOf(t, rec)
			assert.Equal(t, c.answered, problem, "the API answers in English")
			reasons := liveReasons(t, env)
			assert.Equal(t, []string{c.reason}, reasons)
		})
	}
}
