// Package webhookattemptoutcome names whether a Webhook attempt got the receiver's 2xx answer
// (ADR 0345): the closed pair an owner filters the attempts by and the API reads. An attempt stores
// no outcome: it is read from the failure kind the attempt has or lacks, by Of, the one place that
// says so.
package webhookattemptoutcome

import "github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

// Outcome is whether an attempt was delivered.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a decision over it names both
// members.
type Outcome string

const (
	// Delivered: the receiver answered 2xx.
	Delivered Outcome = "delivered"
	// Failed: the attempt has a failure kind.
	Failed Outcome = "failed"
)

// Of is the outcome of an attempt that failed with kind, a nil kind being no failure.
func Of(kind *webhookerror.Kind) Outcome {
	if kind == nil {
		return Delivered
	}
	return Failed
}
