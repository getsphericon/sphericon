package messaging

import "errors"

// ErrRefused says the provider refuses the account's sends for a reason no retry changes: the
// credentials may not send as the From identity, the identity or its domain is not verified. It is the opposite of ErrBusy and ErrQuotaExceeded, which wait for capacity: a
// refusal is the same answer every time until a person changes the account, so the send that gets
// it stops asking: Outbound send holds the Integration, and the System sender's Notice job ends. An
// adapter wraps it around the provider's own error.
var ErrRefused = errors.New("provider refuses the send")

// ErrMessageRefused says the provider refuses this message for good, for a reason that concerns it
// alone (SES's MessageRejected: invalid content, a recipient the sandbox does not allow): a retry
// gets the same answer, and the account's other messages go on. Outbound send fails the message
// alone (ADR 0079), and the System sender's Notice job ends. An adapter wraps it around the
// provider's own error.
var ErrMessageRefused = errors.New("provider refuses the message")

// ErrSenderConfiguration identifies a definite configuration failure.
var ErrSenderConfiguration = errors.New("invalid sender configuration")

// AccountRefused reports a send that every message of the account would meet until a person changes
// it: ErrRefused or ErrSenderConfiguration.
func AccountRefused(err error) bool {
	return errors.Is(err, ErrRefused) || errors.Is(err, ErrSenderConfiguration)
}

// ErrRecipientRejected identifies a definite recipient or message rejection.
var ErrRecipientRejected = errors.New("recipient or message rejected")

// ErrAmbiguous says the provider's answer to a send never came, so the message may or may not have
// been taken: a timeout or a broken connection after the request was written (ADR 0245). Nothing
// tells the two apart and no provider takes a deduplication token, so the Outbound send ends the
// message Unconfirmed and never resends it. An adapter wraps it around the transport's own error
// only when the request may have reached the provider; a refusal with an answer, or a failure
// before the request was written, is not ambiguous.
var ErrAmbiguous = errors.New("provider's answer to the send is unknown")
