// Package liveuse is the one shape of a removal refused because something still uses the row (ADR
// 0049, GLOSSARY "Live use" and "Definition use"): a row that live work or a definition still uses
// is not removed, and the refusal names the users. It is the refusal a Removal check returns
// (internal/domain/orchestration/removalcheck), and the one a domain module's own check returns (an
// Automation's archive); internal/api/problem renders it as the contracts' Problem (409, `usedBy`)
// on every surface. A Send is one send of the Live use that sends, the shape the orchestration
// modules read it in. It is a leaf below the modules that return it, so it names none of them.
package liveuse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Kind is what a user of a row is.
type Kind string

// The kinds of live user a removal can find; each has a value of the contract's UsedByKind.
const (
	// Broadcast is a Broadcast that has not finished sending.
	Broadcast Kind = "broadcast"
	// Automation is an Automation: one whose steps use the row, or an active one.
	Automation Kind = "automation"
	// Segment is a Segment whose rule names the row.
	Segment Kind = "segment"
	// SegmentErasure is a Segment whose running or stopping Contact erasure pinned a version that
	// names the row (ADR 0316): the erasure re-checks each Contact against that version until it ends,
	// whatever the Segment's own Condition names now.
	SegmentErasure Kind = "segmentErasure"
	// Rule is a kept Rule that uses the row in its live version or its draft: through a Condition
	// leaf or an Action.
	Rule Kind = "rule"
	// Enrollment stands for the active Enrollments of an Automation: one User naming the
	// Automation, with their Count.
	Enrollment Kind = "enrollment"
	// OnsiteForm is an On-site form whose published version pins a Segment version that names the row,
	// or a live one whose confirmation email goes out from the Sending domain (ADR 0428).
	OnsiteForm Kind = "onsiteForm"
	// AdAudience is an Ad audience whose pinned Segment version names the row (ADR 0402).
	AdAudience Kind = "adAudience"
	// BroadcastSeries is a Broadcast series (ADR 0135): an active one, or one whose published version
	// pins a Segment version that names the row.
	BroadcastSeries Kind = "broadcastSeries"
	// WorkspaceResult is a Result of the Workspace's Results list whose matcher names the row (ADR
	// 0404).
	WorkspaceResult Kind = "workspaceResult"
)

// Subject is the row a refused removal was for.
type Subject string

// The rows a removal can be refused for; the text reads "<subject> is used by ...".
const (
	SubjectTag           Subject = "tag"
	SubjectIntegration   Subject = "integration"
	SubjectSendingDomain Subject = "sending domain"
	SubjectAutomation    Subject = "automation"
	// SubjectBroadcastSeries is a Broadcast series whose archive was refused: what uses it is its issue
	// that is still sending (ADR 0135).
	SubjectBroadcastSeries Subject = "broadcast series"
	// SubjectCustomField is a Custom field whose type change was refused: what uses it is a
	// Condition leaf the new type does not take.
	SubjectCustomField Subject = "custom field"
	// SubjectPostalAddress is the Workspace's postal address, whose clearing was refused: what uses
	// it is the marketing email still to send, whose footer carries it (ADR 0156).
	SubjectPostalAddress Subject = "postal address"
	// SubjectTopic is a Topic whose archive was refused: what uses it is the active Automation, or
	// the scheduled or sending Broadcast, that belongs to it, which would go on sending under a
	// subject the Workspace has put aside (ADR 0276).
	SubjectTopic Subject = "topic"
)

// User is one row that uses the row a removal was refused for.
type User struct {
	Kind Kind
	ID   int64
	Name string
	// Count is how many rows an Enrollment User stands for; every other kind is one row and leaves
	// it zero.
	Count int
}

// Enrollments is the User that stands for count Enrollments of the Automation.
func Enrollments(automationID int64, name string, count int) User {
	return User{Kind: Enrollment, ID: automationID, Name: name, Count: count}
}

// Segments maps Segments to their Users, in the order given.
func Segments(rows []*ent.Segment) []User {
	return lo.Map(rows, func(seg *ent.Segment, _ int) User {
		return User{Kind: Segment, ID: seg.ID, Name: seg.Name}
	})
}

// SegmentErasures maps the Segments of running or stopping erasures to their Users, in the order given.
func SegmentErasures(rows []*ent.Segment) []User {
	return lo.Map(rows, func(seg *ent.Segment, _ int) User {
		return User{Kind: SegmentErasure, ID: seg.ID, Name: seg.Name}
	})
}

// AutomationUser is the User an Automation is.
func AutomationUser(a *ent.Automation) User { return User{Kind: Automation, ID: a.ID, Name: a.Name} }

// Automations maps Automations to their Users, in the order given.
func Automations(rows []*ent.Automation) []User {
	return lo.Map(rows, func(a *ent.Automation, _ int) User { return AutomationUser(a) })
}

// BroadcastUser is the User a Broadcast is.
func BroadcastUser(b *ent.Broadcast) User { return User{Kind: Broadcast, ID: b.ID, Name: b.Name} }

// Broadcasts maps Broadcasts to their Users, in the order given.
func Broadcasts(rows []*ent.Broadcast) []User {
	return lo.Map(rows, func(b *ent.Broadcast, _ int) User { return BroadcastUser(b) })
}

// BroadcastSeriesUser is the User a Broadcast series is.
func BroadcastSeriesUser(b *ent.BroadcastSeries) User {
	return User{Kind: BroadcastSeries, ID: b.ID, Name: b.Name}
}

// AllBroadcastSeries maps Broadcast series to their Users, in the order given.
func AllBroadcastSeries(rows []*ent.BroadcastSeries) []User {
	return lo.Map(rows, func(b *ent.BroadcastSeries, _ int) User { return BroadcastSeriesUser(b) })
}

// OnsiteForms maps On-site forms to their Users, in the order given.
func OnsiteForms(rows []*ent.OnsiteForm) []User {
	return lo.Map(rows, func(f *ent.OnsiteForm, _ int) User { return User{Kind: OnsiteForm, ID: f.ID, Name: f.Name} })
}

// AdAudiences maps Ad audiences to their Users, in the order given, each by its name at the platform.
func AdAudiences(rows []*ent.AdAudience) []User {
	return lo.Map(rows, func(a *ent.AdAudience, _ int) User { return User{Kind: AdAudience, ID: a.ID, Name: a.Name} })
}

// WorkspaceResults maps Results of the Results list to their Users, in the order given.
func WorkspaceResults(rows []*ent.WorkspaceResult) []User {
	return lo.Map(rows, func(r *ent.WorkspaceResult, _ int) User { return User{Kind: WorkspaceResult, ID: r.ID, Name: r.Name} })
}

// Rules maps Rules to their Users, in the order given.
func Rules(rows []*ent.Rule) []User {
	return lo.Map(rows, func(r *ent.Rule, _ int) User {
		return User{Kind: Rule, ID: r.ID, Name: r.Name}
	})
}

// Error is a removal refused because Users still use the row, or a change refused because they
// use it in a way the change would break (a Custom field's type). Callers match it with As.
type Error struct {
	// What is the row removed or changed, for the message.
	What  Subject
	Users []User
}

func (e *Error) Error() string {
	names := make([]string, len(e.Users))
	for i, u := range e.Users {
		names[i] = fmt.Sprintf("%s %q", u.Kind, u.Name)
		if u.Kind == Enrollment {
			// A counted User: "2 enrollments of "name"".
			names[i] = fmt.Sprintf("%d %s of %q", u.Count, lo.Ternary(u.Count == 1, string(u.Kind), string(u.Kind)+"s"), u.Name)
		}
	}
	return fmt.Sprintf("%s is used by %s", e.What, strings.Join(names, ", "))
}

// As reports the refusal an error carries, if it is one.
func As(err error) (*Error, bool) {
	return errors.AsType[*Error](err)
}

// Send is one send of Live use (ADR 0099): who sends, on which Channel, and the route it takes.
// broadcastsuse.Module.LiveSends and automationsuse.Module.LiveSends read them, by the Send route's own
// resolution of the Integration (integrations.Routes.Through), so the Removal check and the send path agree
// on where work sends.
type Send struct {
	// User is the work that sends: a Broadcast, or an Automation for a send step of one of its
	// versions.
	User    User
	Channel channels.Channel
	// Integration is the Integration the send goes through (integrations.Routes.Through): the one it names,
	// else its Channel's default, enabled or not. Nil when it names one that is gone or of another
	// Channel, or names none while its Channel has no default.
	Integration *ent.Integration
	// From is the send's own From address on email, "" when it has none: it then goes out with the
	// From of its Integration (messaging.EffectiveFrom). An Automation step carries none.
	From emailaddress.Address
}

// Uses reports whether the send goes through the Integration with the id.
func (s Send) Uses(integrationID int64) bool {
	return s.Integration != nil && s.Integration.ID == integrationID
}

// SendUsers is the work of the sends, each named once, in the order of sends.
func SendUsers(sends []Send) []User {
	users := lo.Map(sends, func(send Send, _ int) User { return send.User })
	return lo.UniqBy(users, func(u User) User { return User{Kind: u.Kind, ID: u.ID} })
}
