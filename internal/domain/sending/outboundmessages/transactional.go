package outboundmessages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/approval"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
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
	// ErrContactNotFound: no such Contact in the Workspace whose messages are asked for.
	ErrContactNotFound = validation.NotFound("messages: contact not found", i18n.ErrorsContactNotFound)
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
	// ErrTransactionalProviderUnavailable: the provider did not take the message and said nothing
	// that names a cause of the message's own (a relay's 4xx, a dropped connection). Nothing was
	// sent and a Transactional send never defers (ADR 0023): the caller sends again.
	ErrTransactionalProviderUnavailable = validation.Unavailable("transactional: the provider did not take the message", i18n.ErrorsTransactionalProviderUnavailable)
	// ErrTransactionalNeedsApproval is a held send (kernel/approval) that nothing else refuses: it
	// needs a person's Approval (ADR 0365). Nothing was sent.
	ErrTransactionalNeedsApproval = validation.Denied("transactional: sending the email needs a person's approval", i18n.ErrorsTransactionalNeedsApproval)
)

// TransactionalRequest is one Transactional send (GLOSSARY, ADR 0005). Variables are raw JSON
// values, decoded here to their natural Go types so merge tags like {{ amount }} render correctly.
type TransactionalRequest struct {
	TemplateID  int64
	Destination string
	Variables   map[string]json.RawMessage
	Track       bool
	ReplyTo     *string
	Cc          []string
	Bcc         []string
	Attachments []messaging.Attachment
}

// SendTransactional is the Transactional send in the Workspace of s (ADR 0005, ADR 0112): a
// single-recipient email rendered from a Template the request references, with per-call variables.
// It normalizes the destination, reads the Template in the Workspace, decodes the variables,
// resolves the Contact the address belongs to and sends the request through Send, which holds
// idempotency, the freeze check, the Sending-domain gate, eligibility, rendering, the provider call
// and the send record (ADR 0015). It returns the Outbound message as it stands after the send. The
// outcome is closed: a Transactional request is never rate limited or deferred (ADR 0023), so a
// Deferral that comes back is an ErrTransactionalInvariant.
func (m *Module) SendTransactional(ctx context.Context, s *ent.Scoped, req TransactionalRequest) (*ent.OutboundMessage, error) {
	dest := destination(req.Destination)
	if dest == "" {
		return nil, ErrTransactionalEmptyDestination
	}
	extras, err := extrasOf(req, dest)
	if err != nil {
		return nil, err
	}

	// Workspace-scoped: another Workspace's Template id is not found, never sent. The Template is
	// bound by reference (GLOSSARY "Transactional send"): its current content is what is sent.
	tmpl, err := s.EmailTemplate().Get(ctx, req.TemplateID)
	if ent.IsNotFound(err) {
		return nil, ErrTransactionalTemplateNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("transactional send: read the template: %w", err)
	}

	if tmpl.Purpose != templatepurpose.Transactional {
		return nil, ErrTransactionalTemplateMarketing
	}

	vars, err := decodeVariables(req.Variables)
	if err != nil {
		return nil, err
	}

	// The Contact this destination resolves to, when one exists (transactional mail may go to
	// an address with no Contact); the send fact attaches to it.
	contactID, err := m.contacts.ResolveID(ctx, s, contacts.AliasKeys{Email: &dest})
	if err != nil {
		return nil, err
	}

	if approval.Need(ctx) {
		// Not kept under an Idempotency-Key, so the approved call sends (ADR 0245).
		return nil, retryable.Mark(ErrTransactionalNeedsApproval)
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
		Extras:      extras,
	}))
	if errors.Is(err, ErrInProgress) {
		return nil, ErrTransactionalInUse
	}
	if refused, ok := errors.AsType[providerError](err); ok {
		// The client sees that the provider did not take it, never the provider's words: they name
		// the Instance's relay. Not kept under an Idempotency-Key, so the retry sends (ADR 0245).
		slog.WarnContext(ctx, "transactional send: the provider did not take the message", "err", refused)
		return nil, retryable.Mark(ErrTransactionalProviderUnavailable)
	}
	if err != nil {
		return nil, fmt.Errorf("transactional send: %w", err)
	}

	switch res.Outcome {
	case Sent, Unconfirmed, Skipped:
		// Final, and the message says how it ended. One Unconfirmed may or may not have gone out: the
		// client sees its state and decides whether to send again under a new key. One Skipped is
		// Suppression's (the global hard floor), the only skip of a Transactional send.
		return m.Message(ctx, s, res.MessageID)
	case Failed:
		return nil, emailrender.InvalidContent("", messagefailure.Reason(res.Failure))
	case Held:
		// A Hold is reversible: its answer is not kept under an Idempotency-Key, so a retry sends once it lifts (ADR 0245).
		return nil, retryable.Mark(ErrHeld.With(HoldDetail(res.Hold)))
	default:
		// Deferral, and Refused (a Test send's outcome): a Transactional request is neither
		// reserved against the Provider limit nor a Test send.
		return nil, fmt.Errorf("%w: outbound answered a transactional send with %q", ErrTransactionalInvariant, res.Outcome)
	}
}

// Message is the Outbound message id of the Workspace of s, whatever asked for it, as it stands now:
// its status moves as the provider reports on it. A message of another Workspace is ErrMessageNotFound.
func (m *Module) Message(ctx context.Context, s *ent.Scoped, id int64) (*ent.OutboundMessage, error) {
	msg, err := s.OutboundMessage().Get(ctx, id)
	return msg, db.NotFoundAs(err, ErrMessageNotFound)
}

// ForContact returns one page of the Outbound messages of a Contact, most recent first, whatever
// asked for them and however they ended. ErrContactNotFound when the Workspace has no such Contact.
func (m *Module) ForContact(ctx context.Context, s *ent.Scoped, contactID int64, p pagination.Params) (pagination.Page[*ent.OutboundMessage], error) {
	if _, err := s.Contact().Get(ctx, contactID); err != nil {
		return pagination.Page[*ent.OutboundMessage]{}, db.NotFoundAs(err, ErrContactNotFound)
	}
	return pagination.List(ctx, p, s.OutboundMessage().Query().
		Where(outboundmessage.ContactID(contactID)).
		Order(ent.Desc(outboundmessage.FieldID)))
}

// ListFilter narrows the list of the Workspace's messages; the zero value keeps them all.
type ListFilter struct {
	// Search keeps the messages whose destination contains it, ignoring case.
	Search string
	// BroadcastID and AutomationID keep the messages of the one Broadcast or Automation.
	BroadcastID, AutomationID *int64
	// Kinds keeps the messages of these kinds, Channels the ones on these Channels and
	// DeliveryStates the ones in one of these states now (DeliveryStateOf). An empty one keeps
	// every message.
	Kinds          []messagekind.Kind
	Channels       []channels.Channel
	DeliveryStates []DeliveryState
	// CreatedAfter and CreatedBefore keep the messages first claimed (claimed_at, a Message's public
	// createdAt) from the one moment up to, and not including, the other: a zero one is unbounded.
	CreatedAfter, CreatedBefore time.Time
}

// where is the filter as the predicates a message query takes.
func (f ListFilter) where() []predicate.OutboundMessage {
	var out []predicate.OutboundMessage
	if f.Search != "" {
		out = append(out, outboundmessage.DestinationContainsFold(f.Search))
	}
	if f.BroadcastID != nil {
		out = append(out, outboundmessage.BroadcastID(*f.BroadcastID))
	}
	if f.AutomationID != nil {
		out = append(out, outboundmessage.AutomationID(*f.AutomationID))
	}
	if len(f.Kinds) > 0 {
		out = append(out, outboundmessage.KindIn(f.Kinds...))
	}
	if len(f.Channels) > 0 {
		out = append(out, outboundmessage.ChannelIn(f.Channels...))
	}
	if len(f.DeliveryStates) > 0 {
		out = append(out, outboundmessage.Or(lo.Map(f.DeliveryStates, func(state DeliveryState, _ int) predicate.OutboundMessage {
			return inDeliveryState(state)
		})...))
	}
	if !f.CreatedAfter.IsZero() {
		out = append(out, outboundmessage.ClaimedAtGTE(f.CreatedAfter))
	}
	if !f.CreatedBefore.IsZero() {
		out = append(out, outboundmessage.ClaimedAtLT(f.CreatedBefore))
	}
	return out
}

// List returns one page of the Workspace's Outbound messages, most recent first, whatever asked for
// them and however they ended, narrowed by f.
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params, f ListFilter) (pagination.Page[*ent.OutboundMessage], error) {
	return pagination.List(ctx, p, s.OutboundMessage().Query().Where(f.where()...).Order(ent.Desc(outboundmessage.FieldID)))
}

// decodeVariables turns the per-call variables into the binding map Liquid renders against.
func decodeVariables(raw map[string]json.RawMessage) (map[string]any, error) {
	out := make(map[string]any, len(raw))
	for k, v := range raw {
		var val any
		if err := json.Unmarshal(v, &val); err != nil {
			return nil, ErrTransactionalInvalidVariables.With(i18n.Raw(fmt.Sprintf("variable %q: %v", k, err)))
		}
		out[k] = val
	}
	return out, nil
}
