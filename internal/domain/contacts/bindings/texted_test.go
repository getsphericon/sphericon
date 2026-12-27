package bindings_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
)

func TestTextedStartTokenIsStartAndOneToken(t *testing.T) {
	for text, want := range map[string]string{
		"START Zk3p9QxL2mTt":       "Zk3p9QxL2mTt",
		"  start   a_b-C \n":       "a_b-C",
		"START":                    "",
		"START the sale tomorrow":  "",
		"STOP Zk3p9QxL2mTt":        "",
		"START not/a-token":        "",
		"/start Zk3p9QxL2mTt":      "",
		"Please START Zk3p9QxL2mT": "",
	} {
		t.Run(text, func(t *testing.T) {
			token, ok := bindings.TextedStartToken(text)

			assert.Equal(t, want, token)
			assert.Equal(t, want != "", ok)
		})
	}
}

// FuzzTextedStartToken reads any text a person sends: a token is a word of the text after `start`.
func FuzzTextedStartToken(f *testing.F) {
	for _, seed := range []string{"START abc123", "  start\tAbC_-9  ", "start", "/start abc", "stop abc", "start two words"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		token, ok := bindings.TextedStartToken(text)

		assert.True(t, ok || token == "", "%q: no token is read from a text that carries none", text)
		assert.True(t, !ok || startsWithToken(text, token), "%q carries no START %q", text, token)
	})
}

// startsWithToken reports whether text is the two words START and token.
func startsWithToken(text, token string) bool {
	words := strings.Fields(text)
	return len(words) == 2 && strings.EqualFold(words[0], "start") && words[1] == token
}
