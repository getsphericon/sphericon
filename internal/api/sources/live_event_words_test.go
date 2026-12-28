package sources_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The app's own limit on what one delivery normalizes to is worded in the Instance's language for
// Live events (ADR 0381). The stub stands for an adapter that hands back more than the limit: the
// Segment-format adapters refuse such a batch themselves, with a code.
func TestMoreResultsThanTheLimitReadInTheInstancesLanguageInLiveEvents(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	results := make([]*v1.EventSourceResult, providerexec.MaxEventSourceOperations+1)
	for i := range results {
		results[i] = &v1.EventSourceResult{MessageId: "m", UserId: "user-1"}
	}
	env := setup(t, testhelper.WithLocale(t, "ru"), testhelper.WithProviderExecutor(normalizedAdapter{Registry: registry, results: results}))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Contains(t, problem, "batch exceeds the limit of 100 messages")
	reasons := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.Source("segment")).Select(trackingattempt.FieldReason).StringsX(t.Context())
	assert.Contains(t, reasons, "пакет превышает лимит сообщений: 100")
}

// liveReasons is the reason of each Segment attempt Live events keep.
func liveReasons(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.Source("segment")).
		Select(trackingattempt.FieldReason).StringsX(t.Context())
}

// A batch over the limit is refused by the Segment adapter itself, which answers the sender in
// English; Live events word its code with the limit (ADR 0381).
func TestABatchOverTheLimitReadsInTheInstancesLanguageInLiveEvents(t *testing.T) {
	items := strings.Repeat(`{"type":"track","userId":"user-1","event":"Seen","messageId":"m"},`, providerexec.MaxEventSourceOperations)
	body := `{"batch":[` + items + `{"type":"track","userId":"user-1","event":"Seen","messageId":"m"}]}`
	env := setup(t, testhelper.WithLocale(t, "ru"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Contains(t, problem, "batch exceeds the limit of 100 messages")
	reasons := liveReasons(t, env)
	assert.Contains(t, reasons, "пакет превышает лимит сообщений: 100")
}

// One refused and one ignored message of a batch read in the Instance's language, live and as a
// test delivery, where a refusal carries no words of the app's around it.
func TestARefusedAndAnIgnoredMessageOfABatchReadInTheInstancesLanguage(t *testing.T) {
	const body = `{"batch":[
		{"type":"track","userId":"user-1","event":"Seen","messageId":"bad-time","timestamp":"yesterday"},
		{"type":"group","userId":"user-1","groupId":"g-1","messageId":"a-group"}]}`
	cases := map[string]struct{ path, refused string }{
		"live":            {segmentPath, "событие отклонено: поле timestamp: время не в формате RFC 3339"},
		"a test delivery": {segmentPath + "/test", "поле timestamp: время не в формате RFC 3339"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "ru"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: body})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			reasons := liveReasons(t, env)
			assert.Subset(t, reasons, []string{c.refused, "вызовы group не записываются"})
		})
	}
}

// The sender of a refused message is answered with the adapter's English reason.
func TestTheSenderOfARefusedMessageIsAnsweredInTheAdaptersEnglish(t *testing.T) {
	env := setup(t, testhelper.WithLocale(t, "ru"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey,
		body: `{"batch":[{"type":"track","userId":"user-1","event":"Seen","messageId":"m","timestamp":"yesterday"}]}`})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Equal(t, "the event was refused: timestamp is not an RFC 3339 time", problem)
}

// A message with an unreadable timestamp and no messageId is told of for the timestamp, which is
// what the adapter's code names.
func TestAMessageWithAnUnreadableTimestampAndNoMessageIDNamesTheTimestamp(t *testing.T) {
	const body = `{"type":"track","userId":"user-1","event":"Seen","timestamp":"yesterday"}`
	cases := map[string]struct{ path, reason string }{
		"live":            {segmentPath, "поле timestamp: время не в формате RFC 3339"},
		"a test delivery": {segmentPath + "/test", "поле timestamp: время не в формате RFC 3339"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "ru"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: body})

			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			reasons := liveReasons(t, env)
			assert.Contains(t, reasons, c.reason)
		})
	}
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
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	return setup(t, testhelper.WithLocale(t, locale),
		testhelper.WithProviderExecutor(normalizedAdapter{Registry: registry, results: results}))
}

// Every code of the contract has words in each language of the Instance. A code the contract gains
// fails this test until it is given a row here, and so words.
func TestEveryCodeOfTheContractReadsInEachLanguage(t *testing.T) {
	refusals := []struct {
		code       v1.EventSourceRefusalCode
		field      string
		limit      uint32
		en, ru, es string
	}{
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BODY_NOT_JSON,
			en: "the body is not valid JSON", ru: "тело запроса не является корректным JSON",
			es: "el cuerpo de la solicitud no es un JSON válido"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNEXPECTED_BODY,
			en: "the body is valid JSON of a shape the source does not take",
			ru: "тело запроса — корректный JSON, но такую структуру источник не принимает",
			es: "el cuerpo de la solicitud es un JSON válido, pero la fuente no admite su estructura"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_BATCH,
			en: "a batch must be a nonempty array of messages", ru: "пакет должен быть непустым массивом сообщений",
			es: "un lote necesita una lista de mensajes que no esté vacía"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_BATCH_TOO_LARGE, limit: 7,
			en: "batch exceeds the limit of 7 messages", ru: "пакет превышает лимит сообщений: 7",
			es: "el lote supera el límite de 7 mensajes"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_MESSAGE_NOT_OBJECT,
			en: "the message is not a JSON object", ru: "сообщение не является JSON-объектом",
			es: "el mensaje no es un objeto JSON"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NESTED_BATCH,
			en: "nested batches are not accepted", ru: "вложенные пакеты не принимаются",
			es: "no se admiten lotes anidados"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_TYPE,
			en: "the message has no type", ru: "у сообщения не указан тип", es: "el mensaje no tiene tipo"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_UNKNOWN_TYPE,
			en: "the source does not take a message of this type", ru: "источник не принимает сообщения такого типа",
			es: "la fuente no admite mensajes de este tipo"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_IDENTITY,
			en: "the message names no one: it needs a user ID or an anonymous ID",
			ru: "в сообщении не указано, о ком оно: нужен ID пользователя или анонимный ID",
			es: "el mensaje no identifica a nadie: necesita un ID de usuario o un ID anónimo"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_TIME, field: "sentAt",
			en: "sentAt is not an RFC 3339 time", ru: "поле sentAt: время не в формате RFC 3339",
			es: "el campo sentAt no es una hora en formato RFC 3339"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_INVALID_FIELD, field: "{{.Limit}}",
			en: "the field {{.Limit}} has the wrong type", ru: "у поля {{.Limit}} неверный тип",
			es: "el campo {{.Limit}} tiene un tipo incorrecto"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_MESSAGE_ID,
			en: "messageId is required: supply a stable ID and reuse it on retries",
			ru: "нужен messageId: передайте постоянный ID и повторяйте его при повторных отправках",
			es: "falta messageId: envía un ID estable y repítelo en los reintentos"},
		{code: v1.EventSourceRefusalCode_EVENT_SOURCE_REFUSAL_CODE_NO_EVENT_NAME,
			en: "a track needs the name of its event", ru: "для track нужно имя события",
			es: "un track necesita el nombre de su evento"},
	}
	ignores := []struct {
		code       v1.EventSourceIgnoreCode
		en, ru, es string
	}{
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_GROUP_CALL,
			en: "a group call is not recorded", ru: "вызовы group не записываются",
			es: "las llamadas group no se registran"},
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_ALIAS_CALL,
			en: "an alias call is not recorded", ru: "вызовы alias не записываются",
			es: "las llamadas alias no se registran"},
		{code: v1.EventSourceIgnoreCode_EVENT_SOURCE_IGNORE_CODE_OTHER_CALL,
			en: "this type of call is not recorded", ru: "вызовы такого типа не записываются",
			es: "las llamadas de este tipo no se registran"},
	}

	size := len(refusals) + len(ignores)
	results := make([]*v1.EventSourceResult, 0, size)
	en, ru, es := make([]string, 0, size), make([]string, 0, size), make([]string, 0, size)
	// The unspecified code of each enum has no words of its own.
	refusalCodes, ignoreCodes := make([]int32, 1, 1+len(refusals)), make([]int32, 1, 1+len(ignores))
	for _, r := range refusals {
		results = append(results, refused(r.code, r.field, r.limit))
		refusalCodes = append(refusalCodes, int32(r.code))
		en, ru, es = append(en, r.en), append(ru, r.ru), append(es, r.es)
	}
	for _, i := range ignores {
		results = append(results, ignored(i.code))
		ignoreCodes = append(ignoreCodes, int32(i.code))
		en, ru, es = append(en, i.en), append(ru, i.ru), append(es, i.es)
	}
	assert.ElementsMatch(t, slices.Collect(maps.Keys(v1.EventSourceRefusalCode_name)), refusalCodes)
	assert.ElementsMatch(t, slices.Collect(maps.Keys(v1.EventSourceIgnoreCode_name)), ignoreCodes)

	for locale, words := range map[string][]string{"en": en, "ru": ru, "es": es} {
		t.Run(locale, func(t *testing.T) {
			env := stubbed(t, locale, results)

			rec := deliver(t, env, delivery{path: segmentPath + "/test", key: segmentKey, body: "{}"})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			reasons := liveReasons(t, env)
			assert.Subset(t, reasons, words)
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
	env := stubbed(t, "ru", results)

	rec := deliver(t, env, delivery{path: segmentPath + "/test", key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	reasons := liveReasons(t, env)
	assert.Subset(t, reasons, words)
}

// A body that is no JSON, and a message that names no messageId, are refused by the adapter in
// English and said in Live events in the Instance's language (ADR 0381).
func TestAnAdaptersRefusalReadsInTheInstancesLanguage(t *testing.T) {
	cases := map[string]struct{ path, body, reason string }{
		"not JSON":           {segmentPath, `{"type":`, "тело запроса не является корректным JSON"},
		"not JSON, a sample": {segmentPath + "/test", `{"type":`, "тело запроса не является корректным JSON"},
		"no messageId": {segmentPath, `{"type":"track","userId":"u-1","event":"Seen"}`,
			"событие отклонено: нужен messageId: передайте постоянный ID и повторяйте его при повторных отправках"},
		"no messageId, a sample": {segmentPath + "/test", `{"type":"track","userId":"u-1","event":"Seen"}`,
			"нужен messageId: передайте постоянный ID и повторяйте его при повторных отправках"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "ru"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: c.body})

			answered := rec.Body.String()
			assert.NotContains(t, answered, "не удалось", "the API answers in English")
			reasons := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.Source("segment")).Select(trackingattempt.FieldReason).StringsX(t.Context())
			assert.Contains(t, reasons, c.reason)
		})
	}
}
