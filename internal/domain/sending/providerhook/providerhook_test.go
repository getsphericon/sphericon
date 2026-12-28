package providerhook_test

import (
	"context"
	"errors"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

const ours, theirs = "https://app.example.com/hooks/1", "https://other.example.com/hooks/1"

var errLost = errors.New("the connection was reset")

// provider answers a change and a read with what a case scripts.
type provider struct {
	change    *integrationv1.ConfigureHookResponse
	changeErr error
	// holds is the address a read finds; readErr makes the read fail.
	holds   string
	readErr error
	reads   []string
}

func (p *provider) ConfigureHook(context.Context, *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	return p.change, p.changeErr
}

func (p *provider) InspectHook(_ context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	p.reads = append(p.reads, req.GetProviderId())
	return &integrationv1.InspectHookResponse{Url: p.holds}, p.readErr
}

func issue(kind integrationv1.IssueKind) *integrationv1.ConfigureHookResponse {
	return &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: kind}}
}

// outcome is what a change came to, as its caller tells the cases apart.
type outcome struct {
	holds               hookownership.HookOwnership
	unanswered, refused bool
}

func outcomeOf(holds hookownership.HookOwnership, err error) outcome {
	_, refused := errors.AsType[*providerhook.RefusedError](err)
	return outcome{holds: holds, unanswered: errors.Is(err, providerhook.ErrUnanswered), refused: refused}
}

func TestSetAnswersWhoHoldsThePlace(t *testing.T) {
	for name, tc := range map[string]struct {
		provider provider
		want     outcome
	}{
		"set":                     {provider{change: &integrationv1.ConfigureHookResponse{Registered: true}}, outcome{holds: hookownership.HookOwned}},
		"another route holds it":  {provider{change: &integrationv1.ConfigureHookResponse{HeldElsewhere: true}}, outcome{holds: hookownership.HookHeld}},
		"the app may not set it":  {provider{change: &integrationv1.ConfigureHookResponse{}}, outcome{holds: hookownership.HookManual}},
		"no callback to set":      {provider{change: issue(integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED)}, outcome{holds: hookownership.HookUnavailable}},
		"refused":                 {provider{change: issue(integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED)}, outcome{holds: hookownership.HookUnknown, refused: true}},
		"lost, and it was set":    {provider{changeErr: errLost, holds: ours}, outcome{holds: hookownership.HookOwned}},
		"lost, and it was not":    {provider{changeErr: errLost}, outcome{holds: hookownership.HookFree, unanswered: true}},
		"lost, held by another":   {provider{changeErr: errLost, holds: theirs}, outcome{holds: hookownership.HookHeld, unanswered: true}},
		"lost, the read too":      {provider{changeErr: errLost, readErr: errLost}, outcome{holds: hookownership.HookUnknown, unanswered: true}},
		"unavailable, and unread": {provider{change: issue(integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE), readErr: errLost}, outcome{holds: hookownership.HookUnknown, unanswered: true}},
	} {
		t.Run(name, func(t *testing.T) {
			got := outcomeOf(providerhook.New(&tc.provider).Set(t.Context(), providerhook.Hook{URL: ours}))
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestReleaseIsDoneOnceTheProviderPostsElsewhere(t *testing.T) {
	for name, tc := range map[string]struct {
		provider provider
		want     outcome
	}{
		"released":                    {provider{change: &integrationv1.ConfigureHookResponse{}}, outcome{holds: hookownership.HookFree}},
		"another route holds it":      {provider{change: &integrationv1.ConfigureHookResponse{HeldElsewhere: true}}, outcome{holds: hookownership.HookHeld}},
		"refused":                     {provider{change: issue(integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)}, outcome{holds: hookownership.HookUnknown, refused: true}},
		"lost, and it was released":   {provider{changeErr: errLost}, outcome{holds: hookownership.HookFree}},
		"lost, held by another":       {provider{changeErr: errLost, holds: theirs}, outcome{holds: hookownership.HookHeld}},
		"lost, and it is still there": {provider{changeErr: errLost, holds: ours}, outcome{holds: hookownership.HookOwned, unanswered: true}},
	} {
		t.Run(name, func(t *testing.T) {
			got := outcomeOf(providerhook.New(&tc.provider).Release(t.Context(), providerhook.Hook{URL: ours}))
			assert.Equal(t, tc.want, got)
		})
	}
}

// A Provider that asked for a pause is not asked again to settle the change, and the wait it named
// reaches the caller.
func TestAPostponedChangeKeepsItsWaitAndAsksNothingMore(t *testing.T) {
	throttled := issue(integrationv1.IssueKind_ISSUE_KIND_THROTTLED)
	throttled.Issue.RetryAfter = durationpb.New(time.Hour)
	for name, p := range map[string]*provider{
		"by the Provider": {change: throttled},
		"by the app":      {changeErr: &providerexecutor.PausedError{Wait: time.Hour}},
	} {
		t.Run(name, func(t *testing.T) {
			holds, err := providerhook.New(p).Set(t.Context(), providerhook.Hook{URL: ours})

			wait, postponed := providerexecutor.Postponed(err)
			assert.Equal(t, outcome{holds: hookownership.HookUnknown, unanswered: true}, outcomeOf(holds, err))
			assert.True(t, postponed)
			assert.Equal(t, time.Hour, wait)
			assert.Empty(t, p.reads)
		})
	}
}
