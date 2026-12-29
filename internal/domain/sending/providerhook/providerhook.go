// Package providerhook sets, releases and reads a callback address at a Provider. It owns what every
// such call shares: how long the Provider has, what an answer means, and the read that settles a
// change whose answer was lost. What an outcome means for a sender is its caller's to decide.
package providerhook

import (
	"context"
	"errors"
	"fmt"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A change and the read that settles it fit together in one request of the server.
const (
	changeTimeout = 15 * time.Second
	readTimeout   = 10 * time.Second
)

// ErrUnanswered is a Provider that did not say whether it made the change, or was not asked at all.
// providerexecutor.Postponed reads from the error how long to wait before asking again.
var ErrUnanswered = errors.New("the Provider did not answer about the callback address")

// RefusedError is a Provider's refusal of a change.
type RefusedError struct{ Issue *integrationv1.Issue }

// Refused reports that err is the Provider's refusal: the account's own matter, which the log of the
// application does not hold.
func Refused(err error) bool {
	_, ok := errors.AsType[*RefusedError](err)
	return ok
}

func (e *RefusedError) Error() string {
	return fmt.Sprintf("the Provider refused the callback address: %s, code %d", e.Issue.GetKind(), e.Issue.GetErrorCode())
}

// Hook is a callback address of the app and the place it is set at a Provider.
type Hook struct {
	Provider providers.ID
	// Version is the settings version of Credentials and Values.
	Version     uint32
	Credentials map[string]string
	// Values name the sender. The address of the whole account has none.
	Values     map[string]string
	Capability integrationv1.Capability
	URL        string

	// Secret is what the Provider sends back with each callback, empty when it takes none.
	Secret string
	// PreviousURL is the one other address Set may replace, empty for none.
	PreviousURL string
	// DiscardPending makes Set drop what the Provider queued for the sender before.
	DiscardPending bool
}

// Client asks the Providers.
type Client struct{ executor providerexec.HookConfigurer }

// New builds a Client over the executor that runs the Providers' adapters.
func New(executor providerexec.HookConfigurer) *Client { return &Client{executor: executor} }

// Set points the Provider at the address and answers who holds the place now. HookOwned is the only
// success. Any other ownership without an error is the Provider's plain answer that the address is not
// set: HookUnavailable for a sender that has no callback, HookHeld for a place another route holds,
// HookManual for one the app may not set. An error is a *RefusedError or ErrUnanswered.
func (c *Client) Set(ctx context.Context, h Hook) (hookownership.HookOwnership, error) {
	reply, err := c.change(ctx, h, integrationv1.HookAction_HOOK_ACTION_REGISTER)
	switch {
	case errors.Is(err, ErrUnanswered):
		held := c.settle(ctx, h, err)
		if held == hookownership.HookOwned {
			err = nil
		}
		return held, err
	case err != nil:
		return hookownership.HookUnknown, err
	case unsupported(reply):
		return hookownership.HookUnavailable, nil
	case reply.GetHeldElsewhere():
		return hookownership.HookHeld, nil
	case reply.GetRegistered():
		return hookownership.HookOwned, nil
	}
	return hookownership.HookManual, nil
}

// Release takes the address away from the Provider, and leaves any other address alone. Without an
// error the Provider no longer posts to it. An error is a *RefusedError or ErrUnanswered.
func (c *Client) Release(ctx context.Context, h Hook) (hookownership.HookOwnership, error) {
	reply, err := c.change(ctx, h, integrationv1.HookAction_HOOK_ACTION_RELEASE)
	switch {
	case errors.Is(err, ErrUnanswered):
		held := c.settle(ctx, h, err)
		if held == hookownership.HookFree || held == hookownership.HookHeld {
			err = nil
		}
		return held, err
	case err != nil:
		return hookownership.HookUnknown, err
	case unsupported(reply):
		return hookownership.HookUnavailable, nil
	case reply.GetHeldElsewhere():
		return hookownership.HookHeld, nil
	}
	return hookownership.HookFree, nil
}

// Read answers who holds the place, HookUnknown when the Provider did not say.
func (c *Client) Read(ctx context.Context, h Hook) hookownership.HookOwnership {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	reply, err := c.executor.InspectHook(ctx, &integrationv1.InspectHookRequest{
		ProviderId: string(h.Provider), SettingsVersion: h.Version, Credentials: h.Credentials,
		Settings: h.Values, Capability: h.Capability,
	})
	switch {
	case err != nil || reply == nil:
		return hookownership.HookUnknown
	case reply.GetIssue().GetKind() == integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return hookownership.HookUnavailable
	case reply.GetIssue().GetKind() != integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return hookownership.HookUnknown
	}
	return hookownership.Inspect(reply.GetUrl(), h.URL, reply.GetHeldElsewhere())
}

// settle reads what a change that got no answer left behind. A change that was put off never reached
// the Provider, which is not to be asked before the wait is over.
func (c *Client) settle(ctx context.Context, h Hook, unanswered error) hookownership.HookOwnership {
	if _, postponed := providerexecutor.Postponed(unanswered); postponed {
		return hookownership.HookUnknown
	}
	return c.Read(ctx, h)
}

func (c *Client) change(ctx context.Context, h Hook, action integrationv1.HookAction) (*integrationv1.ConfigureHookResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, changeTimeout)
	defer cancel()
	if action == integrationv1.HookAction_HOOK_ACTION_RELEASE {
		h.Secret, h.PreviousURL, h.DiscardPending = "", "", false
	}
	reply, err := c.executor.ConfigureHook(ctx, &integrationv1.ConfigureHookRequest{
		ProviderId: string(h.Provider), SettingsVersion: h.Version, Credentials: h.Credentials, Settings: h.Values,
		Capability: h.Capability, Action: action, Url: h.URL, Secret: h.Secret,
		PreviousUrl: h.PreviousURL, DiscardPending: h.DiscardPending,
	})
	issue := reply.GetIssue()
	switch {
	case err != nil || reply == nil || providerexecutor.Busy(issue):
		return nil, errors.Join(ErrUnanswered, providerexecutor.Throttle(issue, err))
	case issue.GetKind() != integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED && !unsupported(reply):
		return nil, &RefusedError{Issue: issue}
	}
	return reply, nil
}

func unsupported(reply *integrationv1.ConfigureHookResponse) bool {
	return reply.GetIssue().GetKind() == integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED
}
