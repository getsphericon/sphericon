package onsiteformdef

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Each enum below is read from the stored document through its own order: a value outside it is
// refused when the document is read, so no mapping to the contract meets one. A rule left out of
// the document reads empty, which every enum accepts as "not narrowed".

// decodeMember reads a stored JSON string into dst as a member of order, or empty.
func decodeMember[T ~string](order closedset.Order[T], data []byte, dst *T) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*dst = ""
		return nil
	}
	member, ok := order.Parse(s)
	if !ok {
		return fmt.Errorf("onsiteformdef: %q is no %T", s, *dst)
	}
	*dst = member
	return nil
}

// Device is the kind of device a form is shown on, when its rules narrow it.
//
// The contract's SiteOnsiteFormDevice enum names its members. The Rules of a form leave it empty for
// every device.
type Device string

const (
	DeviceDesktop Device = "desktop"
	DeviceMobile  Device = "mobile"
)

var deviceOrder = closedset.Order[Device]{DeviceDesktop: 0, DeviceMobile: 1}

// UnmarshalJSON reads a stored Device, refusing one outside the set.
func (v *Device) UnmarshalJSON(data []byte) error { return decodeMember(deviceOrder, data, v) }

// Visit is whether a form is shown to a new visitor or to a returning one.
//
// The contract's FormVisitKind enum names its members. The Rules of a form leave it empty for every
// visitor.
type Visit string

const (
	VisitNew       Visit = "new"
	VisitReturning Visit = "returning"
)

var visitOrder = closedset.Order[Visit]{VisitNew: 0, VisitReturning: 1}

// UnmarshalJSON reads a stored Visit, refusing one outside the set.
func (v *Visit) UnmarshalJSON(data []byte) error { return decodeMember(visitOrder, data, v) }

// Priority is which of the forms that match a page is shown first.
//
// The contract's SiteOnsiteFormPriority enum names its members.
type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityNormal Priority = "normal"
	PriorityLow    Priority = "low"
)

var priorityOrder = closedset.Order[Priority]{PriorityHigh: 0, PriorityNormal: 1, PriorityLow: 2}

// UnmarshalJSON reads a stored Priority, refusing one outside the set.
func (v *Priority) UnmarshalJSON(data []byte) error { return decodeMember(priorityOrder, data, v) }

// CloseFrequency is when a form a visitor closed is shown again.
//
// The contract's SiteOnsiteFormCloseFrequency enum names its members.
type CloseFrequency string

const (
	CloseNever     CloseFrequency = "never"
	CloseAfterDays CloseFrequency = "afterDays"
	CloseNextVisit CloseFrequency = "nextVisit"
)

var closeFrequencyOrder = closedset.Order[CloseFrequency]{CloseNever: 0, CloseAfterDays: 1, CloseNextVisit: 2}

// UnmarshalJSON reads a stored CloseFrequency, refusing one outside the set.
func (v *CloseFrequency) UnmarshalJSON(data []byte) error {
	return decodeMember(closeFrequencyOrder, data, v)
}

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

var urlMatchOrder = closedset.Order[URLMatch]{MatchEquals: 0, MatchContains: 1, MatchStartsWith: 2, MatchWildcard: 3}

// UnmarshalJSON reads a stored URLMatch, refusing one outside the set.
func (v *URLMatch) UnmarshalJSON(data []byte) error { return decodeMember(urlMatchOrder, data, v) }
