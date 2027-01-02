package jobs_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sesReply is what the stand-in SES API answers a send with: the HTTP status and the
// x-amzn-ErrorType header the SES v2 REST protocol names an error by. The zero reply is an API that cannot be
// reached.
type sesReply struct {
	status             int
	errorType, message string
}

// sesReplying is the real SES provider pointed at a stand-in API that answers every send with reply.
func sesReplying(t *testing.T, reply sesReply) messaging.EmailSender {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Amzn-Errortype", reply.errorType)
		w.WriteHeader(reply.status)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"message": reply.message}))
	}))
	t.Cleanup(srv.Close)
	if reply.status == 0 {
		srv.Close()
	}

	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(ses.NewWithHTTPClient(srv.Client())))
	return messaging.ExecutorEmailSender{
		Address:  "noreply@acme.com",
		Executor: registry,
		Authorization: messaging.AccountAuthorization{Account: &v1.Account{ProviderId: ses.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{
			"region": "us-east-2", "accessKeyId": "AKIATEST", "secretAccessKey": "shh", "endpoint": srv.URL,
		})}},
	}
}

// failedNotice works a Notice's job, the System sender failing with what the real SES provider makes of
// reply, and returns what river stored for it.
func failedNotice(t *testing.T, reply sesReply) *rivertype.JobRow {
	t.Helper()
	_, sendErr := sesReplying(t, reply).Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "a@example.com", Subject: "s", Text: "x"})
	// weak assert: each reply is another failure of the provider, and what river stores for it is the fact
	require.Error(t, sendErr)

	env := testhelper.Setup(t)
	env.SystemMail.SetErr(sendErr)
	env.EnqueueJob(t, jobs.SendNoticeArgs{EventID: "01NOTICE", To: "a@example.com", Subject: "Reset your password", Text: "link"})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})

	row := lo.FirstOrEmpty(env.JobRowsOf(t, jobs.SendNoticeArgs{}.Kind()))
	require.NotNil(t, row)
	require.NotEmpty(t, row.Errors, "the attempt fails")
	return row
}

// A Notice the provider refuses for a reason no retry changes (the sender's IAM user may not send
// as the identity, the identity is not verified) is cancelled, not retried 25 times over a day and
// then dropped: a retry of a refusal is the same refusal.
func TestNoticeCancelledWhenNoRetryCuresTheRefusal(t *testing.T) {
	for name, reply := range map[string]sesReply{
		"the sender may not send as the identity": {http.StatusForbidden, "AccessDeniedException", "User is not authorized to perform 'ses:SendRawEmail' on resource identity/bill@hexlet.io"},
		"the message is rejected":                 {http.StatusBadRequest, "MessageRejected", "Email address is not verified."},
		"the sending domain is not verified":      {http.StatusBadRequest, "MailFromDomainNotVerifiedException", "Mail-from domain not verified."},
	} {
		t.Run(name, func(t *testing.T) {
			row := failedNotice(t, reply)
			assert.Equal(t, rivertype.JobStateCancelled, row.State)
		})
	}
}

// What a retry does cure keeps its retries: a throttled send, a quota that refills, a provider
// that is not reached.
func TestNoticeRetriedWhenARetryCuresTheFailure(t *testing.T) {
	for name, reply := range map[string]sesReply{
		"throttled":                   {http.StatusTooManyRequests, "TooManyRequestsException", "Maximum sending rate exceeded."},
		"daily quota spent":           {http.StatusTooManyRequests, "TooManyRequestsException", "Daily message quota exceeded."},
		"the provider is not reached": {},
	} {
		t.Run(name, func(t *testing.T) {
			row := failedNotice(t, reply)
			assert.NotContains(t, []rivertype.JobState{rivertype.JobStateCancelled, rivertype.JobStateDiscarded}, row.State,
				"a transient failure stays queued for its next attempt")
		})
	}
}
