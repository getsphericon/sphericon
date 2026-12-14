package outboundmessages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
)

// The refusals of a Transactional send that cannot be sent as asked. A send the Outbound send holds
// is ErrHeld, and a Template that cannot render with these variables is
// emailrender.ErrInvalidContent, each with its reason.
var (
	// ErrTransactionalEmptyDestination: the address is empty once normalized.
	ErrTransactionalEmptyDestination = validation.Refuse("transactional: destination must not be empty", i18n.ErrorsDestinationEmpty)
	// ErrTransactionalTemplateNotFound: no such Template in the Workspace.
	ErrTransactionalTemplateNotFound = validation.NotFound("transactional: template not found", i18n.ErrorsTemplateNotFound)
	// ErrTransactionalTemplateMarketing: the Template is a marketing one, and a Transactional send
	// references only transactional Templates (ADR 0255).
	ErrTransactionalTemplateMarketing = validation.RefuseField(fieldname.TemplateID, "transactional: the template is a marketing template", i18n.ErrorsTransactionalTemplateMarketing)
	// ErrMessageNotFound: no such Message in the Workspace; a Message of another Workspace reads the same.
	ErrMessageNotFound = validation.NotFound("messages: message not found", i18n.ErrorsMessageNotFound)
	// ErrTransactionalInvalidVariables: a per-call variable is not valid JSON; it is made With the
	// variable and why.
	ErrTransactionalInvalidVariables = validation.Refuse("transactional: invalid variables", i18n.ErrorsVariablesInvalid)
	// ErrTransactionalInvariant: the Outbound send answered with something a Transactional request
	// can never get. It is a bug, reported loudly, not a refusal the caller can act on.
	ErrTransactionalInvariant = errors.New("transactional: invariant violated")
	// ErrTransactionalInUse: the first attempt of the operation still holds a live claim on its
	// message, so a retry waits (ADR 0245); it reads as a key still in use.
	ErrTransactionalInUse = validation.Conflict("transactional: a request with this key is still running", i18n.ErrorsIdempotencyKeyInUse).
				Coded(validation.CodeIdempotencyKeyInUse)
)

// TransactionalStatus is how a Transactional send that was not refused ended.
type TransactionalStatus string

const (
	// TransactionalSent: the provider accepted the message.
	TransactionalSent TransactionalStatus = "sent"
	// TransactionalSuppressed: Suppression, the global hard floor, forbids the destination.
	TransactionalSuppressed TransactionalStatus = "suppressed"
	// TransactionalUnconfirmed: handed to the provider, whose answer never came (ADR 0245).
	TransactionalUnconfirmed TransactionalStatus = "unconfirmed"
)

// TransactionalResult is the answer to a TransactionalRequest.
type TransactionalResult struct {
	Status TransactionalStatus
	// MessageID is the Outbound message of the request.
	MessageID int64
	// Destination is the normalized address.
	Destination string
	// Message is the Outbound message as it stands after the send.
	Message *ent.OutboundMessage
}

// TransactionalRequest is one Transactional send (GLOSSARY, ADR 0005). Variables are raw JSON
// values, decoded here to their natural Go types so merge tags like {{ amount }} render correctly.
type TransactionalRequest struct {
	TemplateID  int64
	Destination string
	Variables   map[string]json.RawMessage
	Track       bool
}

// SendTransactional is the Transactional send in the Workspace of s (ADR 0005, ADR 0112): a
// single-recipient email rendered from a Template the request references, with per-call variables.
// It normalizes the destination, reads the Template in the Workspace, decodes the variables,
// resolves the Contact the address belongs to and sends the request through Send, which holds
// idempotency, the freeze check, the Sending-domain gate, eligibility, rendering, the provider call
// and the send record (ADR 0015). Its result is closed: a Transactional request is never rate
// limited or deferred (ADR 0023), so a Deferral that comes back is an ErrTransactionalInvariant.
func (m *Module) SendTransactional(ctx context.Context, s *ent.Scoped, req TransactionalRequest) (TransactionalResult, error) {
	dest := destination(req.Destination)
	if dest == "" {
		return TransactionalResult{}, ErrTransactionalEmptyDestination
	}

	// Workspace-scoped: another Workspace's Template id is not found, never sent. The Template is
	// bound by reference (GLOSSARY "Transactional send"): its current content is what is sent.
	tmpl, err := s.EmailTemplate().Query().
		Where(emailtemplate.ID(req.TemplateID)).Only(ctx)
	if ent.IsNotFound(err) {
		return TransactionalResult{}, ErrTransactionalTemplateNotFound
	}
	if err != nil {
		return TransactionalResult{}, fmt.Errorf("transactional send: read the template: %w", err)
	}

	if tmpl.Purpose != templatepurpose.Transactional {
		return TransactionalResult{}, ErrTransactionalTemplateMarketing
	}

	vars, err := decodeVariables(req.Variables)
	if err != nil {
		return TransactionalResult{}, err
	}

	// The Contact this destination resolves to, when one exists (transactional mail may go to
	// an address with no Contact); the send fact attaches to it.
	contactID, err := m.contacts.ResolveID(ctx, s, contacts.AliasKeys{Email: &dest})
	if err != nil {
		return TransactionalResult{}, err
	}

	// A request under an Idempotency-Key is that key row's one message, found again by a retry (ADR
	// 0245); without one it is its own send. The key row's id comes in the context (operation).
	res, err := m.Send(ctx, s, Transactional(TransactionalMessage{
		OperationID: operation.FromContext(ctx),
		Destination: dest,
		ContactID:   contactID,
		TemplateID:  req.TemplateID,
		Content:     EmailContent{Subject: tmpl.Subject, Body: tmpl.Body},
		Variables:   vars,
		Track:       req.Track,
	}))
	if errors.Is(err, ErrInProgress) {
		return TransactionalResult{}, ErrTransactionalInUse
	}
	if err != nil {
		return TransactionalResult{}, fmt.Errorf("transactional send: %w", err)
	}

	out := TransactionalResult{MessageID: res.MessageID, Destination: dest}
	switch res.Outcome {
	case Sent:
		out.Status = TransactionalSent
	case Unconfirmed:
		// The message may or may not have gone out: the client sees its state and decides whether to
		// send again under a new key.
		out.Status = TransactionalUnconfirmed
	case Skipped:
		// Transactional skips only on Suppression (the global hard floor).
		out.Status = TransactionalSuppressed
	case Failed:
		return TransactionalResult{}, emailrender.InvalidContent("", res.Failure)
	case Held:
		// A Hold is reversible: its answer is not kept under an Idempotency-Key, so a retry sends once it lifts (ADR 0245).
		return TransactionalResult{}, retryable.Mark(ErrHeld.With(HoldDetail(res.Hold)))
	default:
		// Deferral, and Refused (a Test send's outcome): a Transactional request is neither
		// reserved against the Provider limit nor a Test send.
		return TransactionalResult{}, fmt.Errorf("%w: outbound answered a transactional send with %q", ErrTransactionalInvariant, res.Outcome)
	}
	out.Message, err = m.Message(ctx, s, out.MessageID)
	if err != nil {
		return TransactionalResult{}, err
	}
	return out, nil
}

// Message is the Transactional Outbound message id of the Workspace of s, as it stands now: its
// status moves as the provider reports on it. A message of another Workspace, and one that no
// Transactional send made, is ErrMessageNotFound.
func (m *Module) Message(ctx context.Context, s *ent.Scoped, id int64) (*ent.OutboundMessage, error) {
	msg, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(id), outboundmessage.KindEQ(outboundmessage.KindTransactional)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrMessageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read the message: %w", err)
	}
	return msg, nil
}

// decodeVariables turns the per-call variables into the binding map Liquid renders against.
func decodeVariables(raw map[string]json.RawMessage) (map[string]any, error) {
	out := make(map[string]any, len(raw))
	for k, v := range raw {
		var val any
		if err := json.Unmarshal(v, &val); err != nil {
			return nil, ErrTransactionalInvalidVariables.With(fmt.Sprintf("variable %q: %v", k, err))
		}
		out[k] = val
	}
	return out, nil
}
