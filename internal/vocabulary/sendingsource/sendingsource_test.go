package sendingsource_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The text form is what a sealed unsubscribe link already in a mailbox carries and what the CSV
// export writes: it reads back as the source it was written from.
func TestTheTextFormReadsBackAsItsSource(t *testing.T) {
	for text, want := range map[string]sendingsource.Source{
		"everything":    sendingsource.Everything(),
		"broadcasts":    sendingsource.Broadcasts(),
		"automation:42": sendingsource.Automation(42),
		"topic:42":      sendingsource.Topic(42),
	} {
		got, err := sendingsource.Parse(text)
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
		assert.Equal(t, text, got.String())
	}
}

func TestATextThatNamesNoSourceIsRefused(t *testing.T) {
	for _, text := range []string{"", "nonsense", "automation", "automation:", "automation:abc", "automation:1.5", "automation:0", "automation:-3", "Automation:1", " broadcasts", "topic", "topic:", "topic:abc", "topic:0", "topic:007", "Topic:1"} {
		_, err := sendingsource.Parse(text)
		assert.ErrorIs(t, err, sendingsource.ErrInvalid, "%q", text)
	}
}

func TestOnlyAnAutomationSourceNamesItsAutomation(t *testing.T) {
	id, ok := sendingsource.Automation(7).AutomationID()
	assert.True(t, ok)
	assert.Equal(t, int64(7), id)
	assert.Equal(t, sendingsource.KindAutomation, sendingsource.Automation(7).Kind())

	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts(), sendingsource.Topic(7)} {
		_, ok := s.AutomationID()
		assert.False(t, ok, s.String())
	}
}

func TestOnlyATopicSourceNamesItsTopic(t *testing.T) {
	id, ok := sendingsource.Topic(7).TopicID()
	assert.True(t, ok)
	assert.Equal(t, int64(7), id)
	assert.Equal(t, sendingsource.KindTopic, sendingsource.Topic(7).Kind())

	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts(), sendingsource.Automation(7)} {
		_, ok := s.TopicID()
		assert.False(t, ok, s.String())
		assert.Nil(t, s.TopicRef(), s.String())
	}
}

// The stored form is the kind and the Automation's id: a row reads back as the source it was
// written from, and a kind without its reference, or a reference on another kind, is refused.
func TestTheStoredFormReadsBackAsItsSource(t *testing.T) {
	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts(), sendingsource.Automation(9), sendingsource.Topic(9)} {
		got, err := sendingsource.Of(s.Kind(), s.AutomationRef(), s.TopicRef())
		require.NoError(t, err)
		assert.Equal(t, s, got)
	}
	nine := int64(9)
	for _, bad := range []struct {
		kind              sendingsource.Kind
		automation, topic *int64
	}{
		{sendingsource.KindAutomation, nil, nil}, {sendingsource.KindAutomation, &nine, &nine}, {sendingsource.KindAutomation, nil, &nine},
		{sendingsource.KindTopic, nil, nil}, {sendingsource.KindTopic, &nine, nil}, {sendingsource.KindTopic, &nine, &nine},
		{sendingsource.KindBroadcasts, &nine, nil}, {sendingsource.KindBroadcasts, nil, &nine},
		{sendingsource.KindEverything, &nine, nil}, {sendingsource.KindEverything, nil, &nine}, {"series", nil, nil},
	} {
		_, err := sendingsource.Of(bad.kind, bad.automation, bad.topic)
		assert.ErrorIs(t, err, sendingsource.ErrInvalid, "%s %v %v", bad.kind, bad.automation, bad.topic)
	}
}

func TestTheZeroSourceIsNone(t *testing.T) {
	assert.True(t, sendingsource.Source{}.IsZero())
	assert.False(t, sendingsource.Everything().IsZero())
	require.ErrorIs(t, sendingsource.Required(sendingsource.Source{}), sendingsource.ErrInvalid)
	require.NoError(t, sendingsource.Required(sendingsource.Broadcasts()))
}

// The text form comes from outside, in a signed link and a CSV file: Parse never panics, refuses a
// text with ErrInvalid and no source, and writes back every text it accepts exactly as it read it.
func FuzzATextReadsBackOrIsRefused(f *testing.F) {
	for _, seed := range []string{"everything", "broadcasts", "automation:42", "topic:42", "topic:007", "automation:007", "automation:+7", "automation:-1", "automation:", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		src, err := sendingsource.Parse(text)
		accepted := err == nil && src.String() == text
		refused := errors.Is(err, sendingsource.ErrInvalid) && src.IsZero()

		assert.True(t, accepted || refused, "%q reads as %v, %v", text, src, err)
	})
}

// A stored document that holds a source (a Rule's Record opt-out) keeps its text form, and the
// zero Source, which names none, as an empty text.
func TestADocumentKeepsTheTextFormOfASource(t *testing.T) {
	type doc struct {
		Source sendingsource.Source `json:"source"`
	}
	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts(), sendingsource.Automation(5), sendingsource.Topic(6), {}} {
		raw, err := json.Marshal(doc{Source: s})
		require.NoError(t, err)
		want, err := json.Marshal(map[string]string{"source": s.String()})
		require.NoError(t, err)
		assert.JSONEq(t, string(want), string(raw))

		var back doc
		require.NoError(t, json.Unmarshal(raw, &back))
		assert.Equal(t, s, back.Source)
	}
	assert.ErrorContains(t, json.Unmarshal([]byte(`{"source":"nonsense"}`), &doc{}), "invalid Sending source")
}
