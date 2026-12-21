// Package automationstop carries an Automation source checked by the unsubscribe use case.
package automationstop

import "github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"

// Checked is a nonzero Automation source accepted by the use case.
type Checked struct {
	source sendingsource.Source
}

// AfterValidation is used by channelstopunchecked once the use case has checked the source.
func AfterValidation(source sendingsource.Source) Checked { return Checked{source: source} }

// Matches holds the recorded source to the checked Automation source.
func (c Checked) Matches(source sendingsource.Source) bool {
	_, automation := source.AutomationID()
	return automation && c.source == source
}
