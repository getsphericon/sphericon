// Package automationstop carries an Automation source checked by the unsubscribe use case.
package automationstop

import "github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"

// Checked is a nonzero Automation source accepted by the use case.
type Checked struct {
	source sendingsource.Source
}

// AfterValidation is used by channelstopunchecked once the use case has checked the source.
func AfterValidation(source sendingsource.Source) Checked { return Checked{source: source} }

// SourceFor returns the checked Automation source if it matches the requested source.
func (c Checked) SourceFor(requested sendingsource.Source) sendingsource.Source {
	_, automation := requested.AutomationID()
	if automation && c.source == requested {
		return c.source
	}
	return sendingsource.Source{}
}
