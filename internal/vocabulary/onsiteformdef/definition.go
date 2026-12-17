// Package onsiteformdef describes the data stored in an On-site form version.
package onsiteformdef

// Content is the public, immutable material rendered by the browser.
type Content struct {
	Title               string `json:"title"`
	Description         string `json:"description,omitempty"`
	Email               bool   `json:"email,omitempty"`
	FirstName           bool   `json:"firstName,omitempty"`
	PermissionStatement string `json:"permissionStatement,omitempty"`
}

// Rules hold the public conditions the browser uses to schedule display.
type Rules struct {
	Placement          string        `json:"placement,omitempty"`
	DelaySeconds       int32         `json:"delaySeconds,omitempty"`
	URLInclude         URLRule       `json:"urlInclude,omitzero"`
	URLExclude         URLRule       `json:"urlExclude,omitzero"`
	Device             string        `json:"device,omitempty"`
	Visitor            string        `json:"visitor,omitempty"`
	EntryCampaign      EntryCampaign `json:"entryCampaign,omitzero"`
	EntryReferrer      URLRule       `json:"entryReferrer,omitzero"`
	Manual             bool          `json:"manual,omitempty"`
	ShowPopupDirectly  bool          `json:"showPopupDirectly,omitempty"`
	Schedule           Schedule      `json:"schedule,omitzero"`
	ScrollPercent      int32         `json:"scrollPercent,omitempty"`
	ExitIntent         bool          `json:"exitIntent,omitempty"`
	ClickSelector      string        `json:"clickSelector,omitempty"`
	MinPages           int32         `json:"minPages,omitempty"`
	Event              string        `json:"event,omitempty"`
	Priority           string        `json:"priority,omitempty"`
	CloseFrequency     string        `json:"closeFrequency,omitempty"`
	CloseFrequencyDays int32         `json:"closeFrequencyDays,omitempty"`
}

// EntryCampaign is the optional set of visit-entry marketing values a form matches.
type EntryCampaign struct {
	Source   string `json:"source,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Campaign string `json:"campaign,omitempty"`
	Term     string `json:"term,omitempty"`
	Content  string `json:"content,omitempty"`
}

// Schedule is kept as the ISO values entered by the author. The Workspace zone can change.
type Schedule struct {
	StartsAt string `json:"startsAt"`
	EndsAt   string `json:"endsAt"`
}

// URLRule compares the current page URL using an operator in the site contract.
type URLRule struct {
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// Audience tells the browser whether the form requires a private eligibility answer.
type Audience string

const (
	Everyone     Audience = "everyone"
	Anonymous    Audience = "anonymous"
	Known        Audience = "known"
	InSegment    Audience = "inSegment"
	NotInSegment Audience = "notInSegment"
)

func (Audience) Values() []string {
	return []string{string(Everyone), string(Anonymous), string(Known), string(InSegment), string(NotInSegment)}
}

// UsesSegment reports whether the version's Audience needs a copied Segment Condition.
func (a Audience) UsesSegment() bool {
	return a == InSegment || a == NotInSegment
}
