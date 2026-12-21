package eventsourceintake

import (
	"context"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"time"

	"github.com/oklog/ulid/v2"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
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

// Module receives and normalizes Event source requests.
type Module struct {
	messages  *Messages
	normalize providerexec.EventSourceNormalizer
	now       func() time.Time
}

// New builds request intake over the adapter and the normalized message intake.
func New(messages *Messages, normalizer providerexec.EventSourceNormalizer, now func() time.Time) *Module {
	return &Module{messages: messages, normalize: normalizer, now: now}
}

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
	attempt := events.TrackingRequest{ID: ulid.Make().String(), Source: platform, Received: u.now(),
		EventSourceID: &req.Source.ID, EventSourceInputID: &req.Input.ID,
		// A body that is no message names no call: it is recorded as an Event until it is read.
		Call: trackingcall.Event}
	attempt.OmitCredentials(req.Credential)
	recordRejection := func(payload map[string]any, reason string) {
		outcome := events.TrackingRejected
		if req.Mode == Sample {
			outcome = events.TrackingTestRejected
		}
		if _, err := attempt.BeginAttempts(ctx, s, []map[string]any{payload}, events.AttemptResult{Outcome: outcome, Reason: reason}); err != nil {
			slog.WarnContext(ctx, "could not store tracking attempts", "request_id", attempt.ID)
		}
	}
	countUnreadable := func() {
		if req.Mode == Live {
			u.messages.countUnreadable(ctx, platform)
		}
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		recordRejection(nil, "Could not read the request body")
		countUnreadable()
		return Answer{}, err
	}
	results, err := u.normalized(ctx, platform, body)
	if err != nil {
		recordRejection(payloadOf(Message{}, body), validation.Message(errNormalization))
		return Answer{}, errNormalization
	}
	if len(results) > providerexec.MaxEventSourceOperations {
		reason := fmt.Sprintf("batch exceeds the limit of %d messages", providerexec.MaxEventSourceOperations)
		recordRejection(nil, reason)
		countUnreadable()
		return Answer{}, eventintake.Reject(reason)
	}
	// A batch is adapter-defined. Use each normalized result for diagnostics rather
	// than copy the envelope, and with it other items' data, into every attempt.
	if len(results) > 1 {
		body = nil
	}
	if req.Mode == Live && len(results) == 1 && results[0].GetRefusal().GetInvalidBody() {
		reason := results[0].GetRefusal().GetReason()
		attempt.Call = callOf(results[0])
		recordRejection(payloadOf(Message{}, body), reason)
		countUnreadable()
		return Answer{}, eventintake.Reject(reason)
	}
	items := iter.Seq2[Item, error](func(yield func(Item, error) bool) {
		for _, normalized := range results {
			message, err := toMessage(normalized)
			if err != nil {
				err = errNormalization
			}
			in := Item{Message: message, Call: callOf(normalized), Payload: payloadOf(message, body)}
			if !yield(in, err) {
				return
			}
		}
	})
	d := delivery{Source: req.Source, Input: req.Input, KeyID: req.KeyID, Attempt: attempt, Items: items}
	if req.Mode == Sample {
		return Answer{}, u.messages.sampleDelivery(ctx, s, d)
	}
	return u.messages.receiveDelivery(ctx, s, d)
}
