package eventsourceintake

import (
	"context"
	"encoding/json"
	"io"
	"iter"
	"log/slog"

	"github.com/oklog/ulid/v2"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// Mode is what a request of an Event source asks for.
type Mode uint8

const (
	// Live applies the messages to the Workspace.
	Live Mode = iota
	// TestAuthentication only checks that the adapter answers: nothing of the sender is forwarded.
	TestAuthentication
	// Sample parses the messages and records what the adapter found, applying none.
	Sample
)

// Request is one authenticated request of an Event source.
type Request struct {
	Source *ent.EventSource
	Input  *ent.EventSourceInput
	KeyID  int64
	// Credential is the Key the request presented, kept out of the attempts it leaves.
	Credential string
	Mode       Mode
	Body       io.Reader
}

// Answer is the outcome of a request that was not interrupted: Refusal is the first permanent
// refusal when every message was refused, nil when at least one was accepted or ignored.
type Answer struct {
	Refusal error
}

var errNormalization = validation.Unavailable("event source normalization unavailable", i18n.ErrorsEventSourceAdapterUnavailable)

// Receive is the intake of one request: it refuses a disabled input, reads the body, has the adapter
// normalize it and applies the messages in input order (live) or records their parse (sample),
// leaving an attempt row for each. A request with at least one accepted or ignored message
// answers without refusal; a wholly invalid one refuses (Answer.Refusal or the error); a temporary
// failure interrupts processing and is returned for a retry.
func (u *Module) Receive(ctx context.Context, s *ent.Scoped, req Request) (Answer, error) {
	if err := eventsources.CheckDelivery(req.Input); err != nil {
		return Answer{}, err
	}
	platform := req.Source.Platform
	if req.Mode == TestAuthentication {
		// An empty probe exercises the same adapter connection without forwarding sender data.
		_, err := u.normalized(ctx, platform, nil)
		return Answer{}, err
	}
	attempt := trackingattempts.Request{ID: ulid.Make().String(), Source: platform, Received: u.now(),
		EventSourceID: &req.Source.ID, EventSourceInputID: &req.Input.ID,
		// A body that is no message names no call: it is recorded as an Event until it is read.
		Call: trackingcall.Event}
	attempt.OmitCredentials(req.Credential)
	recordRejection := func(reason string) {
		outcome := trackingattempts.OutcomeRejected
		if req.Mode == Sample {
			outcome = trackingattempts.OutcomeTestRejected
		}
		if _, err := attempt.Begin(ctx, s, []map[string]any{nil}, trackingattempts.Result{Outcome: outcome, Reason: reason}); err != nil {
			slog.WarnContext(ctx, "could not store tracking attempts", "request_id", attempt.ID)
		}
	}
	// A live request whose body could not be read as a message has none to receive: it counts as
	// received, and refused as invalid.
	countUnreadable := func() {
		if req.Mode == Live {
			eventintake.Unread(ctx, intakemetrics.SourceEntry, 1)
		}
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		recordRejection(i18n.T(i18n.ErrorsLiveBodyUnread, nil))
		countUnreadable()
		return Answer{}, err
	}
	results, err := u.normalized(ctx, platform, body)
	if err != nil {
		recordRejection(validation.Message(errNormalization))
		return Answer{}, errNormalization
	}
	if len(results) > providerexec.MaxEventSourceOperations {
		reason := i18n.Msg(i18n.ErrorsMessageBatchTooLarge, map[string]any{"Limit": providerexec.MaxEventSourceOperations})
		recordRejection(reason.In(i18n.Instance()))
		countUnreadable()
		return Answer{}, eventintake.Reject(reason)
	}
	// An adapter words its refusals in English. That a body is no JSON the app tells for itself, so
	// Live events say it in the Instance's language (ADR 0381).
	var unreadable i18n.Text
	invalidBody := len(results) == 1 && results[0].GetRefusal().GetInvalidBody()
	if invalidBody && !json.Valid(body) {
		unreadable = i18n.Msg(i18n.ErrorsLiveBodyNotJson, nil)
	}
	if req.Mode == Live && invalidBody {
		reason := results[0].GetRefusal().GetReason()
		attempt.Call = callOf(results[0])
		kept := reason
		if unreadable != nil {
			kept = unreadable.In(i18n.Instance())
		}
		recordRejection(kept)
		countUnreadable()
		return Answer{}, eventintake.Reject(i18n.Raw(reason))
	}
	items := iter.Seq2[Item, error](func(yield func(Item, error) bool) {
		for _, normalized := range results {
			message, err := toMessage(normalized)
			in := Item{Message: message, Call: callOf(normalized), Payload: payloadOf(message)}
			if !yield(in, err) {
				return
			}
		}
	})
	d := delivery{Input: req.Input, Platform: platform, KeyID: req.KeyID, Attempt: attempt, Items: items, Unreadable: unreadable}
	if req.Mode == Sample {
		return Answer{}, u.messages.sampleDelivery(ctx, s, d)
	}
	return u.messages.receiveDelivery(ctx, s, d)
}
