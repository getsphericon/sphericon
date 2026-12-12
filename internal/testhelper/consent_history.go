package testhelper

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

// ConsentHistoryLines is a Channel's Consent history as lines a reader compares, whichever API
// wrote it: each Destination, past ones marked, then each of its facts with the time it occurred
// and what the page shows of it. entry is the Channel's consent as the wire carries it.
func ConsentHistoryLines(tb testing.TB, entry json.Marshaler) []string {
	tb.Helper()
	var wire struct {
		History []struct {
			Destination *string `json:"destination"`
			Current     bool    `json:"current"`
			Entries     []struct {
				OccurredAt     string  `json:"occurredAt"`
				Kind           string  `json:"kind"`
				ChangedNothing bool    `json:"changedNothing"`
				Provenance     *string `json:"provenance"`
				Wording        *string `json:"wording"`
				Source         *string `json:"source"`
				Brand          *string `json:"brand"`
				SendingSource  *struct {
					Kind string `json:"kind"`
				} `json:"sendingSource"`
				Via               *string `json:"via"`
				SuppressionReason *string `json:"suppressionReason"`
			} `json:"entries"`
		} `json:"history"`
	}
	require.NoError(tb, json.Unmarshal([]byte(JSONOf(tb, entry)), &wire))
	var out []string
	for _, h := range wire.History {
		out = append(out, fmt.Sprintf("%s current=%t", lo.FromPtr(h.Destination), h.Current))
		for _, e := range h.Entries {
			at, err := time.Parse(time.RFC3339Nano, e.OccurredAt)
			require.NoError(tb, err)
			parts := []string{at.UTC().Format(time.DateTime), e.Kind}
			if e.ChangedNothing {
				parts = append(parts, "changed nothing")
			}
			if e.Provenance != nil {
				parts = append(parts, "provenance="+*e.Provenance)
			}
			for _, ev := range []*string{e.Wording, e.Source, e.Brand} {
				if ev != nil {
					parts = append(parts, fmt.Sprintf("%q", *ev))
				}
			}
			if e.SendingSource != nil {
				parts = append(parts, "source="+e.SendingSource.Kind)
			}
			if e.Via != nil {
				parts = append(parts, "via="+*e.Via)
			}
			if e.SuppressionReason != nil {
				parts = append(parts, "reason="+*e.SuppressionReason)
			}
			out = append(out, "  "+strings.Join(parts, " "))
		}
	}
	return out
}
