package validation

import "time"

// OverlapError is the refusal of a Key rotation begun while the overlap of the previous one runs
// (ADR 0344, ADR 0345): a conflict that also says when that rotation started and until when its
// previous credential (a hook key, a signing secret) is accepted, which the answer carries. It wraps the module's own refusal, so it is answered like
// it wherever the answer does not carry the times.
type OverlapError struct {
	// Refusal is the module's conflict.
	Refusal error
	// StartedAt is when the rotation that is still in its overlap started.
	StartedAt time.Time
	// PreviousExpiresAt is when its previous credential stops being accepted.
	PreviousExpiresAt time.Time
}

func (e *OverlapError) Error() string { return e.Refusal.Error() }

func (e *OverlapError) Unwrap() error { return e.Refusal }
