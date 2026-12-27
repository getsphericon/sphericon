package bindings_test

import (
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
