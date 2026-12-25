package oauthclients

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
)

// The scope vocabulary is declared once, in the site contract (typespec/site/transport/scopes.tsp), and
// generated into tokenscope: GrantableScope is what an OAuth client is granted by default,
// SendScope and SetupScope what need the user's explicit opt-in, each with a box of its own
// (ADR 0016, "Send is a second lock"). Adding a scope means editing TypeSpec and regenerating.

// scopeStrings is a list of the contract's scopes as the strings OAuth carries.
func scopeStrings[S ~string](scopes []S) []string {
	return lo.Map(scopes, func(s S, _ int) string { return string(s) })
}

func grantableScopes() []string { return scopeStrings(tokenscope.GrantableScopes) }

// persistentApproval is the scope of the Persistent approval (ADR 0365). It is the User's to give on
// the consent screen: a client neither asks for it nor learns of it.
const persistentApproval = string(tokenscope.SendScopeMcpPersistentApproval)

func sendScopes() []string {
	return lo.Without(scopeStrings(tokenscope.SendScopes), persistentApproval)
}

func setupScopes() []string { return scopeStrings(tokenscope.SetupScopes) }

// SupportedScopes lists every scope a client may ask the authorization server for: the contract's
// PersonalScope, what a User may give a credential of their own (ADR 0061), a Personal token's as
// much as an Agent connection's, but the Persistent approval.
func SupportedScopes() []string {
	return lo.Without(scopeStrings(tokenscope.PersonalScopes), persistentApproval)
}

// requestedScopes splits an OAuth scope parameter into the scopes granted by default,
// the send-class scopes and the setup scopes, each of the last two awaiting its own
// opt-in. Unknown scopes are dropped; an empty request means the default set (neither
// send nor setup), and a request of unknown scopes only is refused.
func requestedScopes(scope string) (granted, send, setup []string, err error) {
	grantable, sendClass, setupClass := grantableScopes(), sendScopes(), setupScopes()
	fields := strings.Fields(scope)
	if len(fields) == 0 {
		return grantable, nil, nil, nil
	}
	for _, s := range fields {
		switch {
		case slices.Contains(grantable, s) && !slices.Contains(granted, s):
			granted = append(granted, s)
		case slices.Contains(sendClass, s) && !slices.Contains(send, s):
			send = append(send, s)
		case slices.Contains(setupClass, s) && !slices.Contains(setup, s):
			setup = append(setup, s)
		}
	}
	if len(granted)+len(send)+len(setup) == 0 {
		return nil, nil, nil, ErrInvalidRequest.With(i18n.Raw("no supported scope requested"))
	}
	// Only the send class brings mcp:send: a setup scope is not listed behind it.
	mcpSend := string(tokenscope.SendScopeMcpSend)
	if len(send) > 0 && !slices.Contains(send, mcpSend) {
		send = append(send, mcpSend)
	}
	return granted, send, setup, nil
}
