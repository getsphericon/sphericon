package ruleaction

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
	Detail string  `json:"detail,omitempty"`
}
