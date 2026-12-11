package liquid_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/liquid"
)

func TestSpansAgreeWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/scan.json")
	require.NoError(t, err)
	var table struct {
		Cases []struct {
			Name string   `json:"name"`
			Text string   `json:"text"`
			Tags []string `json:"tags"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			spans := liquid.Spans(c.Text)
			found := make([]string, 0, len(spans))
			for _, s := range spans {
				found = append(found, c.Text[s[0]:s[1]])
			}
			require.Equal(t, c.Tags, found)
		})
	}
}
