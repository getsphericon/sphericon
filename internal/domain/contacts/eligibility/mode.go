package eligibility

import (
	"errors"
	"slices"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ModeKind names a mode of Send-eligibility: which layers a message is checked against, by what it
// is and, for a confirmation email, by who asked for it (ADR 0013). It is a closed list: a switch
// over it is checked for every member (the `exhaustive` linter, ADR 0015).
type ModeKind int

const (
	// ModeMarketing is a Broadcast's or an Automation's message, under its Sending source: every
	// layer, the Confirmation the Channel asks for included.
	ModeMarketing ModeKind = iota + 1
	// ModeTransactional is a Transactional send: Suppression only (ADR 0005).
	ModeTransactional
	// ModeConfirmationByWorkspace is a confirmation email the Workspace asked for: Suppression and an
	// opt-out of everything, since soliciting a person who left everything is itself a violation.
	ModeConfirmationByWorkspace
	// ModeConfirmationByPerson is a confirmation email the person asked for: Suppression only, as a
	// return after leaving everything goes through this email.
	ModeConfirmationByPerson
	// ModePreference is a fresh Preference page link requested by the recipient.
	ModePreference
)

// Mode is what Send-eligibility checks a message for. It is made only by its constructors; the zero
// Mode names no rule, and a check of it fails closed.
type Mode struct {
	kind   ModeKind
	source sendingsource.Source
	// alsoCovering are the other sources that cover the message beside source (a Topic, ADR 0276).
	alsoCovering []sendingsource.Source
	// captured says the message is kept by its sender and never delivered (ADR 0058), so the consent
	// given through a Captured message's links counts. Unset, the message delivers outside.
	captured bool
}

// Marketing is the mode of a marketing message sent under the Sending source source. An opt-out
// of source blocks it, and of each source in alsoCovering, the other sources that cover the same
// message (ADR 0276); the message's link carries source alone.
func Marketing(source sendingsource.Source, alsoCovering ...sendingsource.Source) Mode {
	return Mode{kind: ModeMarketing, source: source, alsoCovering: alsoCovering}
}

// AutomationMarketing sends under the Automation’s Topic when it has one, with both sources
// covering the send. The unsubscribe link names the primary source (ADR 0276).
func AutomationMarketing(automationID, topicID int64) Mode {
	source := sendingsource.Automation(automationID)
	if topicID != 0 {
		return Marketing(sendingsource.Topic(topicID), source)
	}
	return Marketing(source)
}

// Transactional is the mode of a Transactional send.
func Transactional() Mode { return Mode{kind: ModeTransactional} }

// ConfirmationByWorkspace is the mode of a confirmation email the Workspace asked for.
func ConfirmationByWorkspace() Mode { return Mode{kind: ModeConfirmationByWorkspace} }

// ConfirmationByPerson is the mode of a confirmation email the person asked for.
func ConfirmationByPerson() Mode { return Mode{kind: ModeConfirmationByPerson} }

// Preference is the mode of a fresh Preference page link.
func Preference() Mode { return Mode{kind: ModePreference} }

// Captured is m for a message whose Send route keeps it (captured true): only such a send counts
// a Confirmation, or a return from an opt-out, given through the link of a Captured message.
func (m Mode) Captured(captured bool) Mode {
	m.captured = captured
	return m
}

// Kind is the mode's kind, 0 for the zero Mode.
func (m Mode) Kind() ModeKind { return m.kind }

// Source is the Sending source of a marketing mode: what its message's unsubscribe link scopes, the
// zero Source for every other mode, whose messages carry none.
func (m Mode) Source() sendingsource.Source {
	if m.kind != ModeMarketing {
		return sendingsource.Source{}
	}
	return m.source
}

// Covering is every Sending source that covers a marketing message, the one it is sent under first:
// an opt-out of any of them blocks it. Nil for every other mode.
func (m Mode) Covering() []sendingsource.Source {
	if m.kind != ModeMarketing {
		return nil
	}
	return append([]sendingsource.Source{m.source}, m.alsoCovering...)
}

// errNoMode is a check of a Mode no constructor made, or of a marketing one with no Sending source.
var errNoMode = errors.New("eligibility: no mode of send-eligibility given")

// valid reports whether m names a rule.
func (m Mode) valid() bool {
	switch m.kind {
	case ModeMarketing:
		return !slices.ContainsFunc(m.Covering(), sendingsource.Source.IsZero)
	case ModeTransactional, ModeConfirmationByWorkspace, ModeConfirmationByPerson, ModePreference:
		return true
	}
	return false
}
