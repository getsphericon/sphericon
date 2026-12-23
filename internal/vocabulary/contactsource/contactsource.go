// Package contactsource names how a Contact came to be: the producer of its creation. It is a leaf, so the ent schema types the column with it.
package contactsource

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Source is how a Contact came to be.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Source string

const (
	// Manual is a member creating the Contact in the console.
	Manual Source = "manual"
	// API is the external API.
	API Source = "api"
	// Tracker is the tracker script identifying a visitor.
	Tracker Source = "tracker"
	// Import is a CSV import.
	Import Source = "import"
	// Instance is the Instance's own signup of a User.
	Instance Source = "instance"
	// EventSource is an Event source's Event.
	EventSource Source = "event_source"
	// OnsiteForm is an On-site form's submission.
	OnsiteForm Source = "onsite_form"
	// DataSource is a connected service providing a Business event or a customer record.
	DataSource Source = "data_source"
)

// Sources is every Source.
var Sources = closedset.Order[Source]{Manual: 0, API: 1, Tracker: 2, Import: 3, Instance: 4, EventSource: 5, OnsiteForm: 6, DataSource: 7}

// Values is every Source as a string, for the ent enum column typed with it.
func (Source) Values() []string { return Sources.Values() }
