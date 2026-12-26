// Package fieldname names the contract's request fields (fieldnames_gen.go, written by
// tools/scopegen from every OpenAPI document of the core): a refusal of a field is reported under its json name
// (validation.RefuseField), and the app shows it under the field of that name. A module names the
// field by its constant here, so a name the contract does not have fails to compile.
package fieldname

// The fields of a write of the core that no contract of the core takes: a surface of an Edition
// does, and its generator checks that it names them so.
const (
	ActionURL  = "actionUrl"
	Message    = "message"
	Reason     = "reason"
	ReasonCode = "reasonCode"
)

// DiagnosticFirst is part of a cache measurement that is never merged.
const DiagnosticFirst = "diagnostic_first"
