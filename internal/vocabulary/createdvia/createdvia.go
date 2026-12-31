// Package createdvia names how a Contact came to be: the producer of its creation. It is a leaf, so the ent schema types the column with it.
package createdvia

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Via is what a Contact was created through.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Via string

const (
	// Manual is a member creating the Contact in the frontend.
	Manual Via = "manual"
	// API is the external API.
	API Via = "api"
	// Tracker is the tracker script identifying a visitor.
	Tracker Via = "tracker"
	// Import is a CSV import.
	Import Via = "import"
	// Instance is the Instance's own signup of a User.
	Instance Via = "instance"
	// EventSource is an Event source's Event.
	EventSource Via = "event_source"
	// OnsiteForm is an On-site form's submission.
	OnsiteForm Via = "onsite_form"
	// DataSource is a connected service providing a Business event or a customer record.
	DataSource Via = "data_source"
)

// Vias is every Via.
var Vias = closedset.Order[Via]{Manual: 0, API: 1, Tracker: 2, Import: 3, Instance: 4, EventSource: 5, OnsiteForm: 6, DataSource: 7}

// Values is every Via as a string, for the ent enum column typed with it.
func (Via) Values() []string { return Vias.Values() }
