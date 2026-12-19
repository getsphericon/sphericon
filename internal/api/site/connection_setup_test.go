package site_test

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	ht "github.com/ogen-go/ogen/http"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var errLostAccountSetupReply = errors.New("account setup response lost")

type lostAccountSetupReply struct{ inner ht.Client }

func (c lostAccountSetupReply) Do(req *http.Request) (*http.Response, error) {
	resp, err := c.inner.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	_ = resp.Body.Close()
	return nil, errLostAccountSetupReply
}

func TestAccountSetupRecoversTheExactConnectionAfterALostReply(t *testing.T) {
	logs := testhelper.CaptureJSONLogs(t)
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now),
		testhelper.WithProviderExecutor(newVerdictExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ctx := t.Context()
	input := siteapi.CreateConnectionInput{
		Name:          "Same name",
		ProviderId:    "vonage",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "setup-secret-sentinel"},
	}
	first := siteapi.CreateAccountSetupInput{
		SubmissionId: siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:         input.Name, ProviderId: input.ProviderId, Authorization: input.Authorization,
	}
	other := first
	other.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())

	// test writes: two independent submissions can save two same-name Connections.
	lostReply := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		return lostAccountSetupReply{inner: inner}
	})
	_, err := lostReply.SiteSendingSetupCreateAccount(ctx, &first, siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace})
	require.ErrorIs(t, err, errLostAccountSetupReply)
	second, err := owner.SiteSendingSetupCreateAccount(ctx, &other, siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace})
	require.NoError(t, err)

	reloaded := env.SiteActor(t, fixtures.OwnerJohnEmail)
	outcomePath := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, SubmissionId: first.SubmissionId,
		Operation: siteapi.SendingSetupOperationAccount,
	}
	saved, err := reloaded.SiteSendingSetupOutcome(ctx, outcomePath)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupSavedSendingSetupOutcomeSum, saved.OneOf.Type)

	require.NotEqual(t, saved.OneOf.SendingSetupSaved.ConnectionId, second.OneOf.SendingSetupSaved.ConnectionId)
	body, err := saved.MarshalJSON()
	require.NoError(t, err)
	assert.NotContains(t, string(body), "setup-secret-sentinel")

	changed := first
	changed.Authorization = siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "different-secret"}
	_, err = reloaded.SiteSendingSetupCreateAccount(ctx, &changed, siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	// test writes: deleting the Connection must leave the original submission recoverable.
	require.NoError(t, owner.SiteConnectionsDelete(ctx, siteapi.SiteConnectionsDeleteParams{
		WorkspaceId: workspace, ID: saved.OneOf.SendingSetupSaved.ConnectionId,
	}))
	replayed, err := reloaded.SiteSendingSetupCreateAccount(ctx, &first, siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, saved, replayed)
	_, err = owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{
		WorkspaceId: workspace, ID: saved.OneOf.SendingSetupSaved.ConnectionId,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	clock.Advance(24*time.Hour - time.Second)
	reloaded = env.SiteActor(t, fixtures.OwnerJohnEmail)
	beforeExpiry, err := reloaded.SiteSendingSetupOutcome(ctx, outcomePath)
	require.NoError(t, err)
	assert.Equal(t, saved, beforeExpiry)

	clock.Advance(time.Second)
	reloaded = env.SiteActor(t, fixtures.OwnerJohnEmail)
	expired, err := reloaded.SiteSendingSetupOutcome(ctx, outcomePath)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupExpiredSendingSetupOutcomeSum, expired.OneOf.Type)

	reply, err := reloaded.SiteSendingSetupCreateAccount(ctx, &first, siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, expired, reply)
	assert.NotContains(t, logs.String(), "setup-secret-sentinel")
	assert.NotContains(t, logs.String(), "different-secret")
}

func TestAccountSetupFencesAnOwnerAfterTakeover(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	executor := newVerdictExecutor(t)
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	post := siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace}
	input := &siteapi.CreateAccountSetupInput{
		SubmissionId:  siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:          "Single committed account",
		ProviderId:    "vonage",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "setup-secret-sentinel"},
	}
	path := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, SubmissionId: input.SubmissionId, Operation: siteapi.SendingSetupOperationAccount,
	}

	// test writes: a takeover can complete the same submission exactly once.
	late := make(chan error, 1)
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	go func() {
		_, err := owner.SiteSendingSetupCreateAccount(ctx, input, post)
		late <- err
	}()
	require.NoError(t, waitForAccountSetupCheck(entered, late))

	pending, err := owner.SiteSendingSetupOutcome(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupPendingSendingSetupOutcomeSum, pending.OneOf.Type)
	_, err = owner.SiteSendingSetupCreateAccount(ctx, input, post)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	unrelated, err := admin.SiteSendingSetupOutcome(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupMissingSendingSetupOutcomeSum, unrelated.OneOf.Type)

	clock.Advance(time.Minute)
	result, err := owner.SiteSendingSetupCreateAccount(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupSavedSendingSetupOutcomeSum, result.OneOf.Type)
	unblock()
	testhelper.SiteRefusal(t, <-late, http.StatusConflict)
	all, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	matching := lo.FilterMap(all, func(account siteapi.ConnectionResource, _ int) (siteapi.EntityId, bool) {
		return account.ID, account.Name == input.Name
	})
	assert.Equal(t, []siteapi.EntityId{result.OneOf.SendingSetupSaved.ConnectionId}, matching)
}

func waitForAccountSetupCheck(entered <-chan struct{}, finished <-chan error) error {
	select {
	case <-entered:
		return nil
	case err := <-finished:
		if err == nil {
			return errors.New("the first request finished without checking credentials")
		}
		return fmt.Errorf("the first request finished before checking credentials: %w", err)
	case <-time.After(10 * time.Second):
		return errors.New("timed out waiting for the first credential check")
	}
}

func TestAccountSetupRequiresCurrentPermission(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(newVerdictExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	post := siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace}
	input := &siteapi.CreateAccountSetupInput{
		SubmissionId:  siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:          "Admin's account",
		ProviderId:    "vonage",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "setup-secret-sentinel"},
	}
	ctx := t.Context()
	// test writes: the admin creates a submission then loses their integration permission.
	saved, err := admin.SiteSendingSetupCreateAccount(ctx, input, post)
	require.NoError(t, err)
	require.Equal(t, siteapi.SendingSetupSavedSendingSetupOutcomeSum, saved.OneOf.Type)
	_, err = owner.SiteMembershipsUpdate(ctx,
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: workspace, ID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)

	_, err = admin.SiteSendingSetupOutcome(ctx, siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, Operation: siteapi.SendingSetupOperationAccount, SubmissionId: input.SubmissionId,
	})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = admin.SiteSendingSetupCreateAccount(ctx, input, post)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestAccountSetupRecordsOnlyADefiniteCredentialRefusal(t *testing.T) {
	executor := newVerdictExecutor(t)
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) {
		return nil, errors.New("provider down")
	}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	post := siteapi.SiteSendingSetupCreateAccountParams{WorkspaceId: workspace}
	input := &siteapi.CreateAccountSetupInput{
		SubmissionId:  siteapi.SendingSetupSubmissionID(uuid.New()),
		Name:          "Checked account",
		ProviderId:    "vonage",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "wrong-secret"},
	}
	path := siteapi.SiteSendingSetupOutcomeParams{
		WorkspaceId: workspace, SubmissionId: input.SubmissionId, Operation: siteapi.SendingSetupOperationAccount,
	}
	ctx := t.Context()

	// test writes: the rejected submission records a refusal and creates no Connection.
	_, err := owner.SiteSendingSetupCreateAccount(ctx, input, post)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization")
	assert.NotContains(t, problem.Detail.Value, "wrong-secret")
	refused, err := owner.SiteSendingSetupOutcome(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupRejectedSendingSetupOutcomeSum, refused.OneOf.Type)

	input.SubmissionId = siteapi.SendingSetupSubmissionID(uuid.New())
	input.Authorization["apiSecret"] = "unanswered-check-secret"
	saved, err := owner.SiteSendingSetupCreateAccount(ctx, input, post)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SendingSetupSavedSendingSetupOutcomeSum, saved.OneOf.Type)

}
