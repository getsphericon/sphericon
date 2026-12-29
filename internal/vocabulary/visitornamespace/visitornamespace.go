// Package visitornamespace names whose id a Visitor's is (ADR 0236): the tracker's on the customer's
// site, or that of the customer data platform whose anonymousId it is. The same text in two
// namespaces is two Visitors, so every surface that shows a visitor id shows its Namespace beside it,
// in the words of the public contract (VisitorNamespace).
package visitornamespace

import (
	"cmp"
	"fmt"
	"regexp"
)

// Namespace is the word of a Visitor's namespace, the contract's VisitorNamespace: "tracker", or the
// platform of the Event source the Visitor belongs to.
type Namespace string

// Tracker is the namespace of a Visitor with no Event source: the tracker on the customer's site.
const Tracker Namespace = "tracker"

// VisitorIndex is the unique index of a Visitor per Workspace, Event source (or none) and id,
// which ent/schema declares and the Visitors module names as a fault (ADR 0106).
const VisitorIndex = "visitors_workspace_event_source_visitor_id"

var platformID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// ValidPlatformID checks that an adapter's ID can be used in intake paths and diagnostics.
func ValidPlatformID(id string) bool {
	switch id {
	case string(Tracker), "browser", "server", "backfill":
		return false
	default:
		return platformID.MatchString(id)
	}
}

// OfPlatform is the namespace of the Visitors of an Event source of platform, whose word it is.
func OfPlatform(platform string) Namespace { return Namespace(platform) }

// Of is the namespace of a Visitor, or of an Event's visitor id: that of the Event source it names,
// whose platform the reader passes, and the tracker's when it names none (eventSourceID 0, ADR
// 0236). A named source with no platform is a reader's bug (it did not load the source), and showing
// it as the tracker's would mix two Visitors, so it panics.
func Of(eventSourceID int64, platform string) Namespace {
	if eventSourceID == 0 {
		return Tracker
	}
	if platform == "" {
		panic(fmt.Sprintf("visitornamespace: Event source %d read without its platform", eventSourceID))
	}
	return OfPlatform(platform)
}

// OrTracker is the namespace a caller named, the tracker's when it named none.
func (n Namespace) OrTracker() Namespace { return cmp.Or(n, Tracker) }

// Platform is the Event source platform whose Visitors the namespace holds, false for the tracker's,
// which no Event source holds.
func (n Namespace) Platform() (platform string, ok bool) {
	return string(n), n != Tracker
}

// Visitor is a visitor id with its namespace, as a surface that keeps or shows many of them carries
// it: a Visitor of an Erasure, in the event and the Erasures stream.
type Visitor struct {
	VisitorID string    `json:"visitorId"`
	Namespace Namespace `json:"namespace"`
}
