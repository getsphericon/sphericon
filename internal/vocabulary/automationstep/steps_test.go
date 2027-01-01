package automationstep_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// A stored path is written with each Step's id and kind beside the fields of its kind only, and
// read back as it was.
func TestAStoredPathRoundTripsWithItsIDsAndKinds(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a01","steps":[
		{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"email","subject":"Hi","body":"<p>Hi</p>","integrationId":7},
		{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a03","type":"wait","seconds":60},
		{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a04","type":"apply_tag","tag":"vip"},
		{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a05","type":"http","name":"notify","url":"sealed","body":"{}",
		"headers":[{"name":"Authorization","value":"sealed-h"}],"secret":"sealed-s"}]}`
	var p automationstep.Path
	require.NoError(t, json.Unmarshal([]byte(stored), &p))

	kinds := []automationstep.Kind{}
	for _, st := range automationstep.All(p) {
		kinds = append(kinds, st.Kind())
	}
	assert.Equal(t, automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a01"), p.ID)
	assert.Equal(t, []automationstep.Kind{automationstep.KindEmail, automationstep.KindWait, automationstep.KindApplyTag, automationstep.KindHTTP}, kinds)
	assert.Equal(t, automationstep.Email{Subject: "Hi", Body: "<p>Hi</p>", IntegrationID: new(int64(7))}, p.Steps[0].Payload)
	assert.Equal(t, automationstep.HTTP{Name: "notify",
		URL: "sealed", Body: "{}", Headers: []httpspec.Header{{Name: "Authorization", Value: "sealed-h"}}, Secret: "sealed-s"}, p.Steps[3].Payload, "the call's fields sit beside the step's own")
	written, err := json.Marshal(p)
	require.NoError(t, err)
	assert.JSONEq(t, stored, string(written))
}

// A stored Step is closed: a field its kind does not hold, another kind's included, and a kind
// nobody knows are refused rather than dropped.
func TestAStoredStepRefusesAFieldOfAnotherKindAndAnUnknownKind(t *testing.T) {
	for name, c := range map[string]struct{ doc, want string }{
		"another kind's field": {`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"wait","seconds":60,"tag":"vip"}`, `step wait: json: unknown field "tag"`},
		"an unknown field":     {`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"apply_tag","tag":"vip","nope":1}`, `step apply_tag: json: unknown field "nope"`},
		"an unknown kind":      {`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"fax"}`, `step type "fax" is unknown`},
		"no kind":              {`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","seconds":60}`, "step type:"},
	} {
		t.Run(name, func(t *testing.T) {
			var st automationstep.Step
			err := json.Unmarshal([]byte(c.doc), &st)
			assert.ErrorContains(t, err, c.want)
		})
	}
}

// Each Step and the path without an id is given a new one; an id given is kept.
func TestIdentifyGivesAnIDToEachStepAndPathWithoutOne(t *testing.T) {
	kept := automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02")
	minted := []automationstep.ID{automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1aa1"), automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1aa2")}
	mint := func() automationstep.ID {
		id := minted[0]
		minted = minted[1:]
		return id
	}
	in := automationstep.Root(
		automationstep.Step{ID: kept, Payload: automationstep.Wait{Seconds: 60}},
		automationstep.New(automationstep.ApplyTag{Tag: "vip"}),
	)

	out, err := automationstep.Identify(in, mint)

	require.NoError(t, err)
	assert.Equal(t, automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1aa1"), out.ID)
	assert.Equal(t, kept, out.Steps[0].ID)
	assert.Equal(t, automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1aa2"), out.Steps[1].ID)
	assert.Empty(t, in.Steps[1].ID, "the path given is left as it was")
}

// An id two Steps or a Step and the path share is refused.
func TestIdentifyRefusesARepeatedID(t *testing.T) {
	id := automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02")
	mint := func() automationstep.ID { return automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1aa1") }
	for name, p := range map[string]automationstep.Path{
		"two Steps share it": automationstep.Root(automationstep.Step{ID: id, Payload: automationstep.Wait{}}, automationstep.Step{ID: id, Payload: automationstep.Wait{}}),
		"the path shares it": {ID: id, Steps: []automationstep.Step{{ID: id, Payload: automationstep.Wait{}}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := automationstep.Identify(p, mint)
			assert.ErrorIs(t, err, automationstep.ErrBadID)
		})
	}
}

// An End holds nothing but its id and kind (ADR 0124): it is stored as such and read back, and a
// field beside them is refused.
func TestAStoredEndHoldsNoFieldsOfItsOwn(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"end"}`
	var st automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(stored), &st))
	written, err := json.Marshal(st)
	require.NoError(t, err)
	var extra automationstep.Step
	refused := json.Unmarshal([]byte(`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a02","type":"end","seconds":60}`), &extra)

	assert.Equal(t, automationstep.KindEnd, st.Kind())
	assert.JSONEq(t, stored, string(written))
	assert.ErrorContains(t, refused, `unknown field "seconds"`)
}

// An Enroll names its target by id (ADR 0125): it is stored as such and read back, and a field
// beside them is refused.
func TestAStoredEnrollHoldsTheTargetAutomationAndNothingElse(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a05","type":"enroll","automationId":42}`
	var st automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(stored), &st))
	written, err := json.Marshal(st)
	require.NoError(t, err)
	var extra automationstep.Step
	refused := json.Unmarshal([]byte(`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a05","type":"enroll","automationId":42,"seconds":60}`), &extra)

	assert.Equal(t, automationstep.Enroll{AutomationID: 42}, st.Payload)
	assert.JSONEq(t, stored, string(written))
	assert.ErrorContains(t, refused, `unknown field "seconds"`)
}

// A Set field and a Notify are stored beside their Step's id and kind (ADR 0125), with the members the
// Rule Actions of the same type take, and read back; a field beside them is refused.
func TestAStoredSetFieldAndNotifyRoundTripAndRefuseAnotherKindsField(t *testing.T) {
	setField := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a06","type":"set_field","field":"plan","value":{"kind":"property","source":"trigger","key":"plan"}}`
	notify := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a07","type":"notify","membershipIds":[3,4],"text":"A lead"}`
	var set, note, extra automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(setField), &set))
	require.NoError(t, json.Unmarshal([]byte(notify), &note))
	setWritten, err := json.Marshal(set)
	require.NoError(t, err)
	noteWritten, err := json.Marshal(note)
	require.NoError(t, err)
	refused := json.Unmarshal([]byte(`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a07","type":"notify","membershipIds":[3],"text":"x","tag":"vip"}`), &extra)

	assert.Equal(t, automationstep.KindSetField, set.Kind())
	assert.Equal(t, automationstep.KindNotify, note.Kind())
	assert.Equal(t, automationstep.Notify{MembershipIDs: []int64{3, 4}, Text: "A lead"}, note.Payload)
	assert.JSONEq(t, setField, string(setWritten))
	assert.JSONEq(t, notify, string(noteWritten))
	assert.ErrorContains(t, refused, `unknown field "tag"`)
}

// A Wait until is stored with its moment as a union by form (ADR 0126): the time-of-day form keeps
// its local time and weekdays, and reads back as it was.
func TestAStoredWaitUntilRoundTripsWithItsForm(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a03","type":"wait_until",
		"until":{"form":"time_of_day","localTime":"09:00","weekdays":["monday","friday"]}}`
	var st automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(stored), &st))

	written, err := json.Marshal(st)

	require.NoError(t, err)
	assert.Equal(t, automationstep.KindWaitUntil, st.Kind())
	assert.Equal(t, automationstep.WaitUntil{Until: automationstep.TimeOfDay{
		LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Monday, localcalendar.Friday},
	}}, st.Payload)
	assert.JSONEq(t, stored, string(written))
}

// A Wait until's moment is closed as the Step is: a form nobody knows, no form, and a field its
// form does not hold are refused rather than dropped.
func TestAStoredWaitUntilRefusesAnUnknownFormOrField(t *testing.T) {
	for name, c := range map[string]struct{ until, want string }{
		"an unknown form":  {`{"form":"lunar","localTime":"09:00"}`, `until form "lunar" is unknown`},
		"no form":          {`{"localTime":"09:00"}`, "until form:"},
		"an unknown field": {`{"form":"time_of_day","localTime":"09:00","weekdays":[],"offsetDays":3}`, `unknown field "offsetDays"`},
	} {
		t.Run(name, func(t *testing.T) {
			var st automationstep.Step
			doc, err := json.Marshal(struct {
				ID    string          `json:"id"`
				Type  string          `json:"type"`
				Until json.RawMessage `json:"until"`
			}{"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a03", "wait_until", json.RawMessage(c.until)})
			require.NoError(t, err)
			err = json.Unmarshal(doc, &st)
			assert.ErrorContains(t, err, c.want)
		})
	}
}

// A Wait until's date form is stored as the date Trigger's model beside its form (ADR 0126): the
// field by its kind, the recurrence, the offset and the local time, and reads back as it was.
func TestAStoredWaitUntilOnADateRoundTripsWithItsField(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a04","type":"wait_until",
		"until":{"form":"date","field":{"kind":"customField","key":"trial_ends_at"},"recurrence":"once","offsetDays":-3,"localTime":"10:00"}}`
	var st automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(stored), &st))

	written, err := json.Marshal(st)

	require.NoError(t, err)
	assert.Equal(t, automationstep.WaitUntil{Until: automationstep.OnDate{
		Field:      datetrigger.Field{Kind: datetrigger.CustomField, Key: "trial_ends_at"},
		Recurrence: localcalendar.Once, OffsetDays: -3, LocalTime: "10:00",
	}}, st.Payload)
	assert.JSONEq(t, stored, string(written))
}

// The date form is closed as the time-of-day form is: a field it does not hold is refused.
func TestAStoredWaitUntilOnADateRefusesAnUnknownField(t *testing.T) {
	var st automationstep.Step
	err := json.Unmarshal([]byte(`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a04","type":"wait_until","until":
		{"form":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00","weekdays":[]}}`), &st)

	assert.ErrorContains(t, err, `unknown field "weekdays"`)
}

// A Record opt-out is stored beside its Step's id and kind (ADR 0277), with the member the Rule Action of
// the same type takes: the Sending source in its text form. It reads back as it was, and a field of
// another kind beside it is refused.
func TestAStoredRecordOptOutRoundTripsAndRefusesAnotherKindsField(t *testing.T) {
	stored := `{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a08","type":"record_opt_out","channel":"email","sendingSource":"automation:7"}`
	var st, extra automationstep.Step
	require.NoError(t, json.Unmarshal([]byte(stored), &st))
	written, err := json.Marshal(st)
	require.NoError(t, err)
	refused := json.Unmarshal([]byte(`{"id":"5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1a08","type":"record_opt_out","channel":"email","sendingSource":"everything","tag":"vip"}`), &extra)

	assert.Equal(t, automationstep.KindOptOut, st.Kind())
	assert.Equal(t, automationstep.OptOut{Channel: channels.Email, SendingSource: sendingsource.Automation(7)}, st.Payload)
	assert.JSONEq(t, stored, string(written))
	assert.ErrorContains(t, refused, `unknown field "tag"`)
}
