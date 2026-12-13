package testhelper

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// WindowSMS gives the Workspace an SMS Sending window open every day from opens to closes, each a
// time of the day, in place of its windows, as its settings would (ADR 0134): the fixture windows
// are open all day, so a test of the window narrows the one it reads. Its caps stay as they are.
func (env *TestEnv) WindowSMS(tb testing.TB, workspaceID int64, opens, closes time.Duration) {
	tb.Helper()
	s := env.DB.Scoped(workspaceID)
	m := Module[*workspaces.Module](env)
	rules, err := m.SendingRules(tb.Context(), s)
	require.NoError(tb, err)
	day := workspaces.WindowDay{Open: true, Opens: localTime(opens), Closes: localTime(closes)}
	week := workspaces.WindowWeek{
		Monday: day, Tuesday: day, Wednesday: day, Thursday: day, Friday: day, Saturday: day, Sunday: day,
	}
	// test writes: the helper is the replacement of the sending rules that callers assert the window of
	_, err = m.ReplaceSendingRules(tb.Context(), s, workspaces.ReplaceSendingRulesInput{
		Revision:       &rules.Revision,
		FrequencyCaps:  rules.FrequencyCaps,
		SendingWindows: []workspaces.SendingWindowInput{{Channel: channels.SMS, Days: week}},
	})
	require.NoError(tb, err)
}

// WindowsAsRead are the Sending windows as a replacement of the rules names them: those read, kept.
func WindowsAsRead(windows []workspaces.SendingWindow) []workspaces.SendingWindowInput {
	return lo.Map(windows, func(w workspaces.SendingWindow, _ int) workspaces.SendingWindowInput {
		return workspaces.SendingWindowInput{Channel: w.Channel, Country: w.Country, Days: w.Days()}
	})
}

// localTime is the time of the day d as HH:MM; a whole day is 00:00, the day's end.
func localTime(d time.Duration) string {
	minutes := int(d.Minutes())
	return fmt.Sprintf("%02d:%02d", minutes/60%24, minutes%60)
}
