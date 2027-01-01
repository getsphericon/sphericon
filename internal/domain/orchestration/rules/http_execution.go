package rules

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/rulewords"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// HTTPArgs is the job of one http Action of one Firing, which the module queues when it records
// the Action Pending. It carries no personal data: the Firing is read from the database and goes
// with its Contact on Erasure, which leaves the job nothing to do.
type HTTPArgs struct {
	jobkind.Workspace

	FiringID int64 `json:"firing_id"`
	// Index is the Action's position in the Firing, so two http Actions of one Firing are two jobs.
	Index int `json:"index"`
}

func (HTTPArgs) Kind() string { return "rule_http_action" }

// InsertOpts puts the call on the queue of the HTTP calls with the retry horizon of a hook
// (webhook.HookMaxAttempts), as an Automation's HTTP step: an Action that calls a third party can be
// retried for days and must not hold the Actions job, or the Actions after it.
func (HTTPArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       jobkind.QueueHTTPCalls,
		MaxAttempts: webhook.HookMaxAttempts(),
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// ExecuteHTTPInput is one attempt at the call of an http Action: the Firing, the Action's position
// in it, and the queue's attempt data.
type ExecuteHTTPInput struct {
	FiringID int64
	Index    int
	Attempt  jobrun.Attempt
}

// HTTPExecution runs the pending HTTP Actions of Rule Firings.
type HTTPExecution struct {
	rules  *Module
	client webhook.Doer
	// receivers holds a call back while its receiver is paused (ADR 0416).
	receivers *httpcall.Receivers
}

func NewHTTPExecution(rules *Module, client webhook.Doer, receivers *httpcall.Receivers) *HTTPExecution {
	return &HTTPExecution{rules: rules, client: client, receivers: receivers}
}

// ExecuteHTTP selects and executes the pending HTTP Action of a Firing through the module's
// protected HTTP client, and records its result. The adapter supplies only the ordinary attempt
// information. It needs no queue job, and keeps the Firing's independent Actions and completion
// semantics. A zero jobrun.Outcome means the Action is decided or no longer exists; an Err, with
// or without a Wait, leaves it Pending, and a final failure is recorded on the Firing (it never
// Cancels).
func (h *HTTPExecution) ExecuteHTTP(ctx context.Context, s *scoped.Scoped, in ExecuteHTTPInput) jobrun.Outcome {
	m := h.rules
	index, attempt := in.Index, in.Attempt
	f, err := s.RuleFiring().Get(ctx, in.FiringID)
	if ent.IsNotFound(err) {
		return jobrun.Outcome{}
	}
	if err != nil {
		return jobrun.Outcome{Err: err}
	}
	actions, pending, err := m.pendingHTTP(ctx, s, f, index)
	if err != nil || !pending {
		return jobrun.Outcome{Err: err}
	}
	action := actions[index]
	record := func(res ruleaction.Result) jobrun.Outcome {
		res.Type = ruleaction.HTTP
		_, err := m.record(ctx, s, firingAction{firingID: f.ID, index: index, count: len(actions)}, res, nil)
		return jobrun.Outcome{Err: err}
	}
	c, err := s.Contact().Get(ctx, f.ContactID)
	if ent.IsNotFound(err) {
		return record(rulewords.Said(ruleaction.Failed, i18n.Msg(i18n.ErrorsContactNotFound, nil)))
	}
	if err != nil {
		return jobrun.Outcome{Err: err}
	}
	opened, err := m.OpenHTTP(action)
	if err != nil {
		return record(rulewords.Said(ruleaction.Failed, i18n.Msg(i18n.ErrorsRuleCallUnreadable, nil)))
	}
	bindings := outboundmessages.Bindings(c, outboundmessages.EventVariables(f.Action, f.Properties))
	body, err := httpcall.RenderBody(action.Body, bindings)
	if err != nil {
		return record(ruleaction.Result{Status: ruleaction.Failed, Detail: string(httpcall.KindInvalidBody) + ": " + httpcall.BodyDetail(err)})
	}
	sendErr := h.receivers.Call(ctx, httpcall.Receiver{WorkspaceID: s.WorkspaceID(), URL: opened.URL}, func(ctx context.Context) error {
		return webhook.Post(ctx, h.client, webhook.Call{
			URL: opened.URL, Secret: opened.Secret, Headers: opened.Headers, Body: []byte(body), At: m.now(),
			ID: fmt.Sprintf("rule_%d_%s", f.ID, action.ID),
		})
	})
	if sendErr == nil {
		return record(ruleaction.Result{Status: ruleaction.Succeeded})
	}
	if interrupted, cause := jobrun.Interrupted(ctx, sendErr); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	decision := httpcall.OneOff.Decide(sendErr, attempt, m.now())
	if decision.Outcome != httpcall.GiveUp {
		return decision.JobOutcome(sendErr)
	}
	// Whatever the reason a call is given up for, its Action is Failed and the job ends.
	return record(ruleaction.Result{Status: ruleaction.Failed, Detail: failureDetail(sendErr)})
}

// failureDetail is what the Firing records of a failed call: the closed kind, the status and the
// first 1 KiB of the receiver's answer. It never carries the URL, which is a secret.
func failureDetail(err error) string {
	d := webhook.AsDeliveryError(err)
	if d.Kind != webhookerror.HTTPStatus {
		return string(d.Kind)
	}
	detail := fmt.Sprintf("%s %d", d.Kind, d.Status)
	if d.Excerpt != "" {
		detail += ": " + d.Excerpt
	}
	return detail
}
