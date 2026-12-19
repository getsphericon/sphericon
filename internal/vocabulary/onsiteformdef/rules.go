package onsiteformdef

// Device is the kind of device a form is shown on, when its rules narrow it.
//
// The contract's SiteOnsiteFormDevice enum names its members. The Rules of a form leave it empty for
// every device.
type Device string

const (
	DeviceDesktop Device = "desktop"
	DeviceMobile  Device = "mobile"
)

// Visit is whether a form is shown to a new visitor or to a returning one.
//
// The contract's FormVisitKind enum names its members. The Rules of a form leave it empty for every
// visitor.
type Visit string

const (
	VisitNew       Visit = "new"
	VisitReturning Visit = "returning"
)

// Priority is which of the forms that match a page is shown first.
//
// The contract's SiteOnsiteFormPriority enum names its members.
type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityNormal Priority = "normal"
	PriorityLow    Priority = "low"
)

// CloseFrequency is when a form a visitor closed is shown again.
//
// The contract's SiteOnsiteFormCloseFrequency enum names its members.
type CloseFrequency string

const (
	CloseNever     CloseFrequency = "never"
	CloseAfterDays CloseFrequency = "afterDays"
	CloseNextVisit CloseFrequency = "nextVisit"
)

// URLMatch is how a URLRule compares the page URL with its value.
//
// The contract's SiteOnsiteFormURLMatch enum names its members.
type URLMatch string

const (
	MatchEquals     URLMatch = "equals"
	MatchContains   URLMatch = "contains"
	MatchStartsWith URLMatch = "startsWith"
	MatchWildcard   URLMatch = "wildcard"
)
