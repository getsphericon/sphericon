// Package botcheck is the bot check that guards the requests anyone can trigger (ADR 0237): the
// Sign-up, the verification resend and the password recovery request. A request carries a token
// the page's widget made; the Guard has the Verifier (the port, one Turnstile adapter) check it
// with the vendor before the request does anything. Without the operator's keys the Guard is off
// and no call leaves the Instance.
//
// A check is bound to its request's purpose (the action) and to the Instance's host name, so a
// token solved for another form or another site is refused. A refusal and a failure to ask are
// different answers: ErrFailed asks the person for a new token, ErrUnavailable asks them to try
// again, and the request is never let through (fail closed). A bot check leaves no Event and no
// audit entry, only the counter bot_check_total{request, outcome}.
package botcheck

import (
	"context"
	"errors"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Action is the purpose a token is made for: the widget is rendered with it and the vendor's
// answer must carry it back. It is also the `request` label of the counter.
type Action string

// The guarded requests.
const (
	ActionSignUp             Action = "sign_up"
	ActionVerificationResend Action = "verification_resend"
	ActionPasswordRecovery   Action = "password_recovery"
)

// The two refusals of a guarded request.
var (
	// ErrFailed is a token that is missing, refused, spent, or made for another action or host.
	ErrFailed = validation.Refuse("botcheck: the bot check failed", i18n.ErrorsBotCheckFailed).Coded(validation.CodeBotCheckFailed)
	// ErrUnavailable is a check that could not be made: the vendor did not answer, or failed. The
	// request waits for the vendor rather than going through.
	ErrUnavailable = validation.Unavailable("botcheck: the bot check could not be made", i18n.ErrorsBotCheckUnavailable).Coded(validation.CodeBotCheckUnavailable)
)

// Challenge is what a Verifier checks.
type Challenge struct {
	// Token is what the widget handed the page.
	Token string
	// Action is the purpose the token must have been made for.
	Action Action
	// RemoteIP is the caller's address.
	RemoteIP string
}

// Verifier is the port to a bot-check vendor: nil when the vendor accepts the Challenge,
// ErrFailed when it refuses it, ErrUnavailable when it could not say.
type Verifier interface {
	Verify(ctx context.Context, c Challenge) error
}

// Guard checks the tokens of the guarded requests. The zero Guard, and a nil one, is off.
type Guard struct {
	verifier Verifier
	siteKey  string
}

// New is the Guard over verifier, whose widget the page renders with siteKey. A nil verifier is off.
func New(verifier Verifier, siteKey string) *Guard {
	return &Guard{verifier: verifier, siteKey: siteKey}
}

// SiteKey is the key the page renders the widget with; empty while the check is off.
func (g *Guard) SiteKey() string {
	if g == nil || g.verifier == nil {
		return ""
	}
	return g.siteKey
}

// Check is nil when the request may go on: the check is off, or token passes for action. Otherwise
// it is ErrFailed or ErrUnavailable. It counts every outcome of a check that is on, and reads the
// caller's address from the request's context.
func (g *Guard) Check(ctx context.Context, action Action, token string) error {
	if g == nil || g.verifier == nil {
		return nil
	}
	var err error
	if token == "" {
		err = ErrFailed
	} else {
		err = g.verifier.Verify(ctx, Challenge{Token: token, Action: action, RemoteIP: clientip.FromContext(ctx)})
	}
	record(ctx, action, outcome(err))
	if err != nil && !errors.Is(err, ErrFailed) && !errors.Is(err, ErrUnavailable) {
		// A verifier that breaks its contract is a failure to ask, never a pass.
		slog.ErrorContext(ctx, "botcheck: the verifier broke its contract", "action", action, "error", err)
		return ErrUnavailable
	}
	return err
}

func outcome(err error) string {
	switch {
	case err == nil:
		return "passed"
	case errors.Is(err, ErrFailed):
		return "refused"
	default:
		return "unavailable"
	}
}

func record(ctx context.Context, action Action, outcome string) {
	counter, err := otel.Meter("sphericon/botcheck").Int64Counter("bot_check",
		metric.WithDescription("Bot checks of guarded requests, by request and outcome (passed, refused, unavailable)."))
	if err != nil {
		otel.Handle(err)
		return
	}
	counter.Add(ctx, 1, metric.WithAttributes(attribute.String("request", string(action)), attribute.String("outcome", outcome)))
}
