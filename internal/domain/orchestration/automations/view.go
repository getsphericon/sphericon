package automations

import (
	"encoding/json"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// PathView is a stored path as the API shows it: its id and a view of each of its Steps, in order.
type PathView struct {
	ID    automationstep.ID
	Steps []StepView
}

// StepView is a stored Step as the API shows it, one type per kind (EmailView, TelegramView,
// SMSView, WaitView, WaitUntilView, TagView, HTTPView, EndView, BranchView, SplitView,
// WaitForEventView, EnrollView, SetFieldView, NotifyView, OptOutView): each holds
// its kind's fields only, the defaults it was stored without filled in. An HTTP step is masked: its
// URL, header values and signing secret never leave the server, only the header names and whether
// a secret is set.
type StepView interface{ stepView() }

// EmailView is an email step: its content on email (ADR 0218), the body rendered from it, and Doc,
// its document of Email blocks, nil for a step with nothing written. IntegrationID is nil for the
// Channel's default.
type EmailView struct {
	ID                         automationstep.ID
	Type                       automationstep.Kind
	Subject, PreviewText, Body string
	Style                      emailblocks.Style
	Doc                        json.RawMessage
	IntegrationID              *int64
}

// TelegramView is a Telegram step: its message, its image and unsubscribe button (nil for none),
// its buttons and whether a link unfolds a preview.
type TelegramView struct {
	ID                automationstep.ID
	Type              automationstep.Kind
	Text              string
	ImageURL          *string
	Buttons           []telegram.Button
	LinkPreview       bool
	UnsubscribeButton *string
	IntegrationID     *int64
}

// SMSView is an SMS step: its text and whether its links go out as short tracked links.
type SMSView struct {
	ID            automationstep.ID
	Type          automationstep.Kind
	Text          string
	LinkTracking  bool
	IntegrationID *int64
}

// WhatsAppView is a WhatsApp step: its template and values, nil while none is chosen.
type WhatsAppView struct {
	ID            automationstep.ID
	Type          automationstep.Kind
	Content       *whatsappmessage.Content
	IntegrationID *int64
}

// WaitView is a wait step.
type WaitView struct {
	ID      automationstep.ID
	Type    automationstep.Kind
	Seconds int
}

// WaitUntilView is a Wait until: its moment, in its stored form.
type WaitUntilView struct {
	ID    automationstep.ID
	Type  automationstep.Kind
	Until automationstep.Until
}

// TagView is an apply tag or a remove tag step, as Type says.
type TagView struct {
	ID   automationstep.ID
	Type automationstep.Kind
	Tag  string
}

// HTTPView is an HTTP step without its secrets.
type HTTPView struct {
	ID        automationstep.ID
	Type      automationstep.Kind
	Name      string
	Body      string
	Headers   []HeaderName
	HasSecret bool
}

// EndView is an End: its id and kind, nothing else (ADR 0124).
type EndView struct {
	ID   automationstep.ID
	Type automationstep.Kind
}

// EnrollView is an Enroll step: the Automation it enrolls the Contact in (ADR 0125).
type EnrollView struct {
	ID           automationstep.ID
	Type         automationstep.Kind
	AutomationID int64
}

// SetFieldView is a Set field step: the Custom field it sets and what it writes (ADR 0125).
type SetFieldView struct {
	ID    automationstep.ID
	Type  automationstep.Kind
	Field string
	Value ruleaction.Value
}

// NotifyView is a Notify step: the Memberships it mails, as saved (one of a Member who left is still
// listed), and the author's text (ADR 0125).
type NotifyView struct {
	ID            automationstep.ID
	Type          automationstep.Kind
	MembershipIDs []int64
	Text          string
}

// OptOutView is a Record opt-out step: the Channel whose Destination opts out and the Sending source
// the Contact leaves (ADR 0277).
type OptOutView struct {
	ID            automationstep.ID
	Type          automationstep.Kind
	Channel       channels.Channel
	SendingSource sendingsource.Source
}

// BranchView is a Branch: its listed paths, each with its Condition, its otherwise and its unknown
// path, nil for none; each path's Steps are views too.
type BranchView struct {
	ID        automationstep.ID
	Type      automationstep.Kind
	Paths     []BranchPathView
	Otherwise PathView
	Unknown   *PathView
}

// BranchPathView is a listed path of a Branch: its id, its Condition and its Steps.
type BranchPathView struct {
	ID        automationstep.ID
	Condition conditiontree.Branch
	Steps     []StepView
}

// SplitView is a Split: its paths in order, each with its weight; each path's Steps are views too.
type SplitView struct {
	ID                   automationstep.ID
	Type                 automationstep.Kind
	ConversionWindowDays int
	Paths                []SplitPathView
}

// SplitPathView is a path of a Split: its id, its weight and its Steps.
type SplitPathView struct {
	ID     automationstep.ID
	Weight int
	Steps  []StepView
}

// WaitForEventView is a Wait for event: its name, its timeout, what it awaits and its paths, the
// unknown one only when it has it, each path's Steps views too.
type WaitForEventView struct {
	ID             automationstep.ID
	Type           automationstep.Kind
	Name           string
	TimeoutSeconds int
	Awaits         automationstep.Awaits
	Arrived        PathView
	TimedOut       PathView
	Unknown        *PathView
}

func (WaitForEventView) stepView() {}
func (EmailView) stepView()        {}
func (BranchView) stepView()       {}
func (SplitView) stepView()        {}
func (TelegramView) stepView()     {}
func (SMSView) stepView()          {}
func (WhatsAppView) stepView()     {}
func (WaitView) stepView()         {}
func (WaitUntilView) stepView()    {}
func (TagView) stepView()          {}
func (HTTPView) stepView()         {}
func (EndView) stepView()          {}
func (EnrollView) stepView()       {}
func (SetFieldView) stepView()     {}
func (NotifyView) stepView()       {}
func (OptOutView) stepView()       {}

// HeaderName is a header of an HTTP step without its value.
type HeaderName struct {
	Name string
}

// View is the view of a version's steps, the tree kept: a fork's view holds the views of its
// paths. A Step of a kind with no view fails it: it is never shown as an empty Step.
func View(stored automationstep.Path) (PathView, error) {
	views := make([]StepView, 0, len(stored.Steps))
	for st := range automationstep.Own(stored) {
		v, err := viewOf(st)
		if err != nil {
			return PathView{}, err
		}
		views = append(views, v)
	}
	return PathView{ID: stored.ID, Steps: views}, nil
}

// branchView is the view of a Branch, each of its paths viewed (View).
func branchView(id automationstep.ID, b automationstep.Branch) (StepView, error) {
	v := BranchView{ID: id, Type: automationstep.KindBranch, Paths: make([]BranchPathView, len(b.Paths))}
	for i, p := range b.Paths {
		steps, err := View(automationstep.Path{ID: p.ID, Steps: p.Steps})
		if err != nil {
			return nil, err
		}
		v.Paths[i] = BranchPathView{ID: p.ID, Condition: p.Condition, Steps: steps.Steps}
	}
	otherwise, err := View(b.Otherwise)
	if err != nil {
		return nil, err
	}
	v.Otherwise = otherwise
	if b.Unknown != nil {
		unknown, err := View(*b.Unknown)
		if err != nil {
			return nil, err
		}
		v.Unknown = &unknown
	}
	return v, nil
}

// splitView is the view of a Split, each of its paths viewed (View).
func splitView(id automationstep.ID, sp automationstep.Split) (StepView, error) {
	v := SplitView{ID: id, Type: automationstep.KindSplit, ConversionWindowDays: sp.ConversionWindowDays, Paths: make([]SplitPathView, len(sp.Paths))}
	for i, p := range sp.Paths {
		steps, err := View(automationstep.Path{ID: p.ID, Steps: p.Steps})
		if err != nil {
			return nil, err
		}
		v.Paths[i] = SplitPathView{ID: p.ID, Weight: p.Weight, Steps: steps.Steps}
	}
	return v, nil
}

// waitForEventView is the view of a Wait for event, each of its paths viewed (View).
func waitForEventView(id automationstep.ID, w automationstep.WaitForEvent) (StepView, error) {
	arrived, err := View(w.Arrived)
	if err != nil {
		return nil, err
	}
	timedOut, err := View(w.TimedOut)
	if err != nil {
		return nil, err
	}
	v := WaitForEventView{
		ID: id, Type: automationstep.KindWaitForEvent, Name: w.Name, TimeoutSeconds: w.TimeoutSeconds, Awaits: w.Awaits,
		Arrived: arrived, TimedOut: timedOut,
	}
	if w.Unknown != nil {
		unknown, err := View(*w.Unknown)
		if err != nil {
			return nil, err
		}
		v.Unknown = &unknown
	}
	return v, nil
}

// viewOf is the view of the Step; a kind with none is an error.
func viewOf(st *automationstep.Step) (StepView, error) {
	switch p := st.Payload.(type) {
	case automationstep.Branch:
		return branchView(st.ID, p)
	case automationstep.Split:
		return splitView(st.ID, p)
	case automationstep.WaitForEvent:
		return waitForEventView(st.ID, p)
	default:
		if v := leafView(st); v != nil {
			return v, nil
		}
	}
	return nil, fmt.Errorf("automations: step %s of kind %q has no view", st.ID, st.Kind())
}

// leafView is the view of a Step that holds no path, nil for one that holds some (viewOf).
func leafView(st *automationstep.Step) StepView {
	switch s := st.Payload.(type) {
	case automationstep.Wait:
		return WaitView{ID: st.ID, Type: st.Kind(), Seconds: s.Seconds}
	case automationstep.WaitUntil:
		return WaitUntilView{ID: st.ID, Type: st.Kind(), Until: s.Until}
	case automationstep.End:
		return EndView{ID: st.ID, Type: st.Kind()}
	case automationstep.Enroll:
		return EnrollView{ID: st.ID, Type: st.Kind(), AutomationID: s.AutomationID}
	case automationstep.SetField:
		return SetFieldView{ID: st.ID, Type: st.Kind(), Field: s.Field, Value: s.Value}
	case automationstep.Notify:
		return NotifyView{ID: st.ID, Type: st.Kind(), MembershipIDs: s.MembershipIDs, Text: s.Text}
	case automationstep.OptOut:
		return OptOutView{ID: st.ID, Type: st.Kind(), Channel: s.Channel, SendingSource: s.SendingSource}
	case automationstep.Tagging:
		return TagView{ID: st.ID, Type: st.Kind(), Tag: s.TagName()}
	case automationstep.HTTP:
		v := HTTPView{ID: st.ID, Type: st.Kind(), Name: s.Name, Body: s.Body, HasSecret: s.Secret != "", Headers: make([]HeaderName, len(s.Headers))}
		for i, h := range s.Headers {
			v.Headers[i] = HeaderName{Name: h.Name}
		}
		return v
	case automationstep.Telegram:
		v := TelegramView{
			ID: st.ID, Type: st.Kind(), IntegrationID: s.IntegrationID, Text: s.Text,
			Buttons:     append([]telegram.Button{}, s.Buttons...),
			LinkPreview: s.LinkPreview == nil || *s.LinkPreview,
		}
		if s.ImageURL != "" {
			v.ImageURL = &s.ImageURL
		}
		if s.UnsubscribeButton != "" {
			v.UnsubscribeButton = &s.UnsubscribeButton
		}
		return v
	case automationstep.SMS:
		return SMSView{ID: st.ID, Type: st.Kind(), IntegrationID: s.IntegrationID, Text: s.Text, LinkTracking: s.TracksLinks()}
	case automationstep.WhatsApp:
		return WhatsAppView{ID: st.ID, Type: st.Kind(), IntegrationID: s.IntegrationID, Content: s.Content}
	case automationstep.Email:
		return EmailView{
			ID: st.ID, Type: st.Kind(), IntegrationID: s.IntegrationID, Subject: s.Subject,
			PreviewText: s.PreviewText, Style: lo.FromPtr(s.Style), Body: s.Body, Doc: s.Doc,
		}
	case automationstep.Branch, automationstep.Split, automationstep.WaitForEvent, nil:
	}
	return nil
}
