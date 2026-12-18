package messagelinks_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
)

func TestLinksAndRewrites(t *testing.T) {
	raw, err := os.ReadFile("testdata/links.json")
	require.NoError(t, err)
	var cases []struct {
		Text      string   `json:"text"`
		Links     []string `json:"links"`
		Rewritten string   `json:"rewritten"`
	}
	require.NoError(t, json.Unmarshal(raw, &cases))
	require.NotEmpty(t, cases)
	for _, tc := range cases {
		t.Run(tc.Text, func(t *testing.T) {
			got := messagelinks.Links(tc.Text)
			assert.Equal(t, tc.Links, got)
			rewritten, err := messagelinks.Rewrite(tc.Text, func(string) (string, error) { return "[link]", nil })
			require.NoError(t, err)
			assert.Equal(t, tc.Rewritten, rewritten)
		})
	}
}

func TestRewriteLinksReplacesEveryLinkAndKeepsTheRest(t *testing.T) {
	got, err := messagelinks.Rewrite("Shop https://a.example/x, then https://b.example/y. Bye", func(url string) (string, error) {
		return "<" + url + ">", nil
	})

	require.NoError(t, err)
	assert.Equal(t, "Shop <https://a.example/x>, then <https://b.example/y>. Bye", got)
}

func TestRewriteLinksStopsAtTheFirstError(t *testing.T) {
	boom := errors.New("boom")

	_, err := messagelinks.Rewrite("https://a.example/x", func(string) (string, error) { return "", boom })

	assert.ErrorIs(t, err, boom)
}
