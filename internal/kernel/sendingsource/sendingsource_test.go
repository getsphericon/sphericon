package sendingsource_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
)

// The text form is what a signed unsubscribe link already in a mailbox carries and what the CSV
// export writes: it reads back as the source it was written from.
func TestTheTextFormReadsBackAsItsSource(t *testing.T) {
	for text, want := range map[string]sendingsource.Source{
		"everything":    sendingsource.Everything(),
		"broadcasts":    sendingsource.Broadcasts(),
		"automation:42": sendingsource.Automation(42),
	} {
		got, err := sendingsource.Parse(text)
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
		assert.Equal(t, text, got.String())
	}
}

func TestATextThatNamesNoSourceIsRefused(t *testing.T) {
	for _, text := range []string{"", "nonsense", "automation", "automation:", "automation:abc", "automation:1.5", "automation:0", "automation:-3", "Automation:1", " broadcasts"} {
		_, err := sendingsource.Parse(text)
		assert.ErrorIs(t, err, sendingsource.ErrInvalid, "%q", text)
	}
}

func TestOnlyAnAutomationSourceNamesItsAutomation(t *testing.T) {
	id, ok := sendingsource.Automation(7).AutomationID()
	assert.True(t, ok)
	assert.Equal(t, int64(7), id)
	assert.Equal(t, sendingsource.KindAutomation, sendingsource.Automation(7).Kind())

	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts()} {
		_, ok := s.AutomationID()
		assert.False(t, ok, s.String())
	}
}

// The stored form is the kind and the Automation's id: a row reads back as the source it was
// written from, and a kind without its reference, or a reference on another kind, is refused.
func TestTheStoredFormReadsBackAsItsSource(t *testing.T) {
	for _, s := range []sendingsource.Source{sendingsource.Everything(), sendingsource.Broadcasts(), sendingsource.Automation(9)} {
		got, err := sendingsource.Of(s.Kind(), s.AutomationRef())
		require.NoError(t, err)
		assert.Equal(t, s, got)
	}
	nine := int64(9)
	for _, bad := range []struct {
		kind sendingsource.Kind
		ref  *int64
	}{{sendingsource.KindAutomation, nil}, {sendingsource.KindBroadcasts, &nine}, {sendingsource.KindEverything, &nine}, {"series", nil}} {
		_, err := sendingsource.Of(bad.kind, bad.ref)
		assert.ErrorIs(t, err, sendingsource.ErrInvalid, "%s %v", bad.kind, bad.ref)
	}
}

func TestTheZeroSourceIsNone(t *testing.T) {
	assert.True(t, sendingsource.Source{}.IsZero())
	assert.False(t, sendingsource.Everything().IsZero())
	require.ErrorIs(t, sendingsource.Required(sendingsource.Source{}), sendingsource.ErrInvalid)
	require.NoError(t, sendingsource.Required(sendingsource.Broadcasts()))
}
