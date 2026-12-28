package outboundmessages_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// A send keeps what it heard of its account (ADR 0327): the breaker that pauses the calls knows an
// account by its credentials, the send knows the Connection.

func TestTheSendsOfASilentProviderTellTheOwnersAndItsAnswerTellsTheEnd(t *testing.T) {
	var mu sync.Mutex
	// Noon where the fixture phones are, inside the Sending window.
	at := time.Now().UTC().Truncate(24 * time.Hour).Add(17 * time.Hour)
	now := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return at
	}
	advance := func(d time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		at = at.Add(d)
	}
	env := testhelper.Setup(t, testhelper.WithClock(now))
	account := connectConfirmedTexter(t, env)
	sent := 0
	text := func() outboundmessages.Result {
		sent++
		return sendText(t, env, textTo(t, env, account, fmt.Sprintf("silent:%d", sent)))
	}
	env.SMS.GoSilent()

	var first, last outboundmessages.Result
	first = text()
	for range 5 {
		text()
	}
	for range 14 {
		advance(5 * time.Minute)
		text()
		last = text()
	}
	env.EnqueueJob(t, jobs.SweepSilentAccountsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepSilentAccountsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SettleSilenceArgs{})
	told := subjects(env.SystemMail.Messages())
	env.SMS.AcceptAll()
	advance(6 * time.Minute)
	answered := text()

	assert.Equal(t, deferralcause.NotAnswering, first.Cause)
	assert.Equal(t, deferralcause.NotAnswering, last.Cause)
	assert.NotEmpty(t, told)
	assert.Equal(t, outboundmessages.Sent, answered.Outcome)
	all := subjects(env.SystemMail.Messages())
	ended := lo.Map(told, func(subject string, _ int) string {
		return strings.Replace(subject, "does not answer", "answers again", 1)
	})
	assert.Equal(t, append(told, ended...), all)
	silent := env.Unscoped.ConnectionProviderState.Query().
		Where(connectionproviderstate.WorkspaceID(fixtures.DmTexterID), connectionproviderstate.SilenceStartedAtNotNil()).IDsX(t.Context())
	assert.Empty(t, silent)
}

func subjects(msgs []messaging.EmailMessage) []string {
	return lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.Subject })
}
