package orchestrationevents

// NameNotifyQueued names the event of a Notify that queued a Notice about a Contact to chosen Members (ADR 0125).
const NameNotifyQueued = "notify.queued"

// NotifyQueued is a Notify that mails the Memberships MembershipIDs of the Workspace a Notice about
// the Contact, published in the transaction of the Notify's effect. It is no Event with a row: no
// Automation, Rule or webhook reacts to it, and Notice delivery answers it (ADR 0105).
//
// It names Memberships, never addresses: Notice delivery reads the Members' addresses when it
// handles the event, so a Member who left in between gets nothing. SourceName is the name of the
// Rule (or Automation) that ran, and ContactLabel and Text hold what the Notify rendered at the
// effect: the Contact's label and the author's text, each with every value a Contact or an Event
// supplied already inert (cut, on one line, no link a mail client would follow).
type NotifyQueued struct {
	WorkspaceID int64 `json:"workspaceId"`
	// ContactID names the Contact, so an Erasure purges the queued job (namesContact).
	ContactID int64 `json:"contactId"`
	// Source is what ran.
	Source     NotifySource `json:"source"`
	SourceName string       `json:"sourceName"`
	// ContactLabel is the Contact as the Notice names it.
	ContactLabel  string  `json:"contactLabel"`
	MembershipIDs []int64 `json:"membershipIds"`
	// Text is the author's text, rendered.
	Text string `json:"text"`
}

// NotifySource is the kind of source a Notify runs from.
type NotifySource string

// The kinds of source a Notify runs from.
const (
	NotifySourceRule       NotifySource = "rule"
	NotifySourceAutomation NotifySource = "automation"
)

func (*NotifyQueued) EventName() string  { return NameNotifyQueued }
func (*NotifyQueued) EventVersion() int  { return 1 }
func (e *NotifyQueued) Workspace() int64 { return e.WorkspaceID }
func (*NotifyQueued) NamesContact()      {}
