package ruleaction

import "encoding/json"

// Outcome is how one Action ended.
type Outcome string

const (
	Succeeded Outcome = "succeeded"
	Failed    Outcome = "failed"
	// Skipped is an expected outcome (an Automation that is not active, a Contact already
	// enrolled), not an error.
	Skipped Outcome = "skipped"
	// Pending is an Action handed to a job of its own (an http Action, which is retried for days,
	// rules.HTTPArgs): it has no outcome yet, and that job records it (rules.HTTPExecution.ExecuteHTTP).
	Pending Outcome = "pending"
)

// Result is what one Action did, as its Firing stores it (rule_firings.results).
type Result struct {
	Type   Type    `json:"type"`
	Status Outcome `json:"status"`
	// Detail is a skip's reason code or the words of a failure, in English.
	Detail string `json:"detail,omitempty"`
	// Words is the Detail the app words itself, kept as what it says, so that each surface
	// words it for its reader (ADR 0381). It is empty for a code and for the words of another system.
	// Package rulewords writes and reads it: the events bus reaches this package and no catalogue.
	Words json.RawMessage `json:"words,omitempty"`
}
