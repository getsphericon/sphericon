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

// ErrSenderConfiguration identifies a definite configuration failure for verification Notice
// recovery. It does not change the retry policy of other sends.
var ErrSenderConfiguration = errors.New("invalid sender configuration")

// ErrRecipientRejected identifies a definite recipient or message rejection for verification
// Notice recovery. It does not change the retry policy of other sends.
var ErrRecipientRejected = errors.New("recipient or message rejected")
