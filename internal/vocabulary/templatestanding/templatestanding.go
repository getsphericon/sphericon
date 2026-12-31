// Package templatestanding names where a source held for its WhatsApp template stands (GLOSSARY: Hold,
// ADR 0079): what the frontend tells its author beside the hold reason template_unavailable.
package templatestanding

// Standing is what a source held for its template waits for.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Standing string

const (
	// Waiting: Meta may let the template be sent again (paused, in review or appeal): one message is
	// retried about hourly.
	Waiting Standing = "waiting"
	// Replace: Meta withdrew the template (disabled, rejected, deleted or no longer marketing):
	// nothing is retried until the author picks another.
	Replace Standing = "replace_template"
)
