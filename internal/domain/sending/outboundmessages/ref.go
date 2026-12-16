package outboundmessages

import (
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Ref is the surface record a message is sent for, and through it the message's kind and its mode
// of Send-eligibility: a BroadcastRef, an AutomationRef, a TransactionalRef or a ConfirmationRef.
// The kind is never given apart from the record, so a message cannot claim one surface and point at
// another's. Nor is the mode:
// a new kind of message names its own, or it does not compile (ADR 0013).
type Ref interface {
	Kind() outboundmessage.Kind
	// mode is what Send-eligibility checks the message for; its Sending source, a marketing one's, is
	// the one its unsubscribe link scopes.
	mode() eligibility.Mode
	// policy is whether the message counts and waits under the limits of its recipient, and
	// whether the limits of its sender defer it.
	policy() kindPolicy
	// stampIDs writes the record's ids on a new Outbound message; stampRef is its one caller.
	stampIDs(c *ent.OutboundMessageScopedCreate)
	// owners is the Broadcast and the Automation the message is stamped with on its Events, 0
	// for none.
	owners() (broadcastID, automationID int64)
	// check refuses a record that names a child without its owner: the owner keys of the database
	// hold a pair of ids together, and cannot say one implies the other (ADR 0250, review rule 8).
	check() error
}

// stampRef writes on a new Outbound message what its Ref says of it: its kind, the kind of its
// Sending source (none for a message whose mode carries none: transactional, confirmation), and the
// record's ids, among them the Automation an `automation` source names. Every write of a new message
// goes through it, a claim and a failure recorded before any claim alike, so the two cannot stamp
// one send differently.
func stampRef(c *ent.OutboundMessageScopedCreate, ref Ref) {
	c.SetKind(ref.Kind())
	if src := ref.mode().Source(); !src.IsZero() {
		c.SetSendingSource(src.Kind())
	}
	ref.stampIDs(c)
}

// BroadcastRef is a Broadcast recipient's message.
type BroadcastRef struct {
	BroadcastID int64
	RecipientID int64
	// TopicID is the Topic the Broadcast belongs to (ADR 0276), 0 for none, and only an email's: the
	// message is then sent under the Topic, whose opt-out stops it with `broadcasts`: the Topic is its
	// Sending source, stamped on it and signed into its unsubscribe link, and it goes on naming the
	// Broadcast, whose report counts the unsubscribe.
	TopicID int64
}

func (BroadcastRef) Kind() outboundmessage.Kind { return outboundmessage.KindBroadcast }

func (r BroadcastRef) stampIDs(c *ent.OutboundMessageScopedCreate) {
	c.SetBroadcastID(r.BroadcastID)
	if r.TopicID != 0 {
		c.SetTopicID(r.TopicID)
	}
	if r.RecipientID != 0 {
		c.SetBroadcastRecipientID(r.RecipientID)
	}
}

func (r BroadcastRef) owners() (broadcastID, automationID int64) { return r.BroadcastID, 0 }

func (r BroadcastRef) check() error {
	if r.RecipientID != 0 && r.BroadcastID == 0 {
		return errors.New("outbound: a recipient needs its broadcast")
	}
	return nil
}

// mode: all Broadcasts share one Sending source, and an email of one with a Topic is sent under the
// Topic (ADR 0276), which the audience of its plan reads through the same mode (eligibility.BroadcastMode).
func (r BroadcastRef) mode() eligibility.Mode {
	return eligibility.BroadcastMode(r.TopicID)
}

// policy: marketing, so it counts and waits under the limits of its recipient (ADR 0178), and the
// Provider limit, the Send cap and the provider defer it (ADR 0023).
func (BroadcastRef) policy() kindPolicy {
	return kindPolicy{counts: true, waits: true, defers: true}
}

// AutomationRef is the message of an Automation's send Step: the version, by its row and by its
// number, and the Step id that sent it (ADR 0122), and the run, 0 for none.
type AutomationRef struct {
	AutomationID int64
	// TopicID is the Topic the Automation belongs to at the time of the send (ADR 0276), 0 for none.
	// The message is then sent under the Topic, whose opt-out stops it with the Automation's: the
	// Topic is its Sending source, stamped on it and signed into its unsubscribe link, and it goes
	// on naming the Automation.
	TopicID int64
	Step    automationstep.Sent
	RunID   int64
}

func (AutomationRef) Kind() outboundmessage.Kind { return outboundmessage.KindAutomation }

func (r AutomationRef) stampIDs(c *ent.OutboundMessageScopedCreate) {
	c.SetAutomationID(r.AutomationID).SetAutomationVersionID(r.Step.VersionID).
		SetAutomationVersionNumber(r.Step.Version).SetAutomationStepID(r.Step.StepID)
	if r.TopicID != 0 {
		c.SetTopicID(r.TopicID)
	}
	if r.RunID != 0 {
		c.SetAutomationRunID(r.RunID)
	}
}

func (r AutomationRef) owners() (broadcastID, automationID int64) { return 0, r.AutomationID }

func (r AutomationRef) check() error {
	if r.RunID != 0 && r.AutomationID == 0 {
		return errors.New("outbound: an enrollment needs its automation")
	}
	return nil
}

// mode: each Automation is its own Sending source, and under its Topic when it has one (ADR 0276):
// the Topic is then the message's own source, which its link scopes, and the Automation covers it
// too, so an opt-out of either stops it.
func (r AutomationRef) mode() eligibility.Mode {
	if r.TopicID != 0 {
		return eligibility.Marketing(sendingsource.Topic(r.TopicID), sendingsource.Automation(r.AutomationID))
	}
	return eligibility.Marketing(sendingsource.Automation(r.AutomationID))
}

// policy: marketing, so it counts and waits under the limits of its recipient (ADR 0178), and the
// Provider limit, the Send cap and the provider defer it (ADR 0023).
func (AutomationRef) policy() kindPolicy {
	return kindPolicy{counts: true, waits: true, defers: true}
}

// SentStep is the version and the Step that sent an Automation's message, as AutomationRef stamped
// them, and nil for any other message: AutomationRef stamps all of them on an Automation message
// and none on another.
func SentStep(msg *ent.OutboundMessage) *automationstep.Sent {
	if msg.Kind != outboundmessage.KindAutomation || msg.AutomationVersionID == nil ||
		msg.AutomationVersionNumber == nil || msg.AutomationStepID == nil {
		return nil
	}
	return &automationstep.Sent{
		VersionID: *msg.AutomationVersionID,
		StepID:    *msg.AutomationStepID,
		Version:   *msg.AutomationVersionNumber,
	}
}

// TransactionalRef is a Transactional message, of the Template it referenced (0 for none).
type TransactionalRef struct {
	TemplateID int64
}

func (TransactionalRef) Kind() outboundmessage.Kind { return outboundmessage.KindTransactional }

func (r TransactionalRef) stampIDs(c *ent.OutboundMessageScopedCreate) {
	if r.TemplateID != 0 {
		c.SetTemplateID(r.TemplateID)
	}
}

func (TransactionalRef) owners() (broadcastID, automationID int64) { return 0, 0 }

func (TransactionalRef) check() error { return nil }

func (TransactionalRef) mode() eligibility.Mode { return eligibility.Transactional() }

// policy: a message about the person's own business (email-only, ADR 0077) neither counts nor
// waits under the limits of its recipient (ADR 0178), and is never deferred (ADR 0023: it stays
// synchronous). It still spends the Provider limit and the Send cap, which may go negative, so later
// marketing sends wait longer; a provider's "too fast" is a retryable error for the caller.
func (TransactionalRef) policy() kindPolicy { return kindPolicy{} }
