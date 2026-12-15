package notifies_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
)

func TestInertBreaksWhatAMailClientWouldLink(t *testing.T) {
	got := notifies.Inert("https://evil.example <b>x</b> mail me@example.org")

	assert.NotContains(t, got, "://")
	assert.NotContains(t, got, "evil.example")
	assert.NotContains(t, got, "@")
	assert.Contains(t, got, "https[:]//evil[.]example")
}

func TestInertHasNoLineBreakOrControlCharacter(t *testing.T) {
	got := notifies.Inert("a\r\nforged: line\x00\x1b[31m\tend")

	assert.NotContains(t, got, "\n")
	assert.NotContains(t, got, "\r")
	assert.NotContains(t, got, "\x00")
	assert.NotContains(t, got, "\x1b")
	assert.NotContains(t, got, "\t")
}

func TestInertCutsAtTwoHundredCharacters(t *testing.T) {
	got := notifies.Inert(strings.Repeat("é", 500))

	assert.Equal(t, notifies.MaxValue, utf8.RuneCountInString(got))
}
