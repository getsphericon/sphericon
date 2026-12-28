// Package automationstep owns the stored Automation Step model and its interpretation.
// Authoring prepares and validates Steps before storing them; readers choose which version
// to interpret. This package neither selects versions nor executes Steps.
package automationstep

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"uuid"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Kind is the kind of a Step: the `type` it is stored and shown under.
type Kind string

// Step kinds.
const (
	KindEmail     Kind = "email"
	KindTelegram  Kind = "telegram"
	KindSMS       Kind = "sms"
	KindWhatsApp  Kind = "whatsapp"
	KindWait      Kind = "wait"
	KindWaitUntil Kind = "wait_until"
	KindApplyTag  Kind = "apply_tag"
	KindRemoveTag Kind = "remove_tag"
	KindHTTP      Kind = "http"
	KindEnd       Kind = "end"
	KindBranch    Kind = "branch"
	KindSplit     Kind = "split"
	// KindWaitForEvent holds an Enrollment until an awaited Event or its timeout (ADR 0124).
	KindWaitForEvent Kind = "wait_for_event"
	// KindEnroll enrolls the Contact in another Automation while the Enrollment goes on (ADR 0125).
	KindEnroll Kind = "enroll"
	// KindSetField gives one Custom field of the Contact a value, or clears it (ADR 0125).
	KindSetField Kind = "set_field"
	// KindNotify mails chosen Members of the Workspace a Notice about the Contact (ADR 0125).
	KindNotify Kind = "notify"
	// KindOptOut records an Unsubscribe of the Contact's Destination on a Channel from a Sending
	// source, as a Rule's Record opt-out Action does (ADR 0277).
	KindOptOut Kind = "record_opt_out"
)

// Channel is the Channel a send step of the kind sends on (ADR 0081: the step's kind fixes its
// Channel); false for a kind that sends nothing. A new Channel's send step adds its kind here, and
// Publish, the step executor and the reports take it up.
func (k Kind) Channel() (channels.Channel, bool) {
	switch k {
	case KindEmail:
		return channels.Email, true
	case KindTelegram:
		return channels.Telegram, true
	case KindSMS:
		return channels.SMS, true
	case KindWhatsApp:
		return channels.WhatsApp, true
	default:
		return "", false
	}
}

// ID is the id of a Step or a path, which every version keeps (ADR 0122): an Enrollment, a job, a
// Step record and an Automation message name a Step by it. It is a UUID, the zero one no id; a type
// of its own over uuid.UUID, because a column needs Value and Scan, which uuid.UUID has not (id.go).
type ID uuid.UUID //nolint:recvcheck // Scan and UnmarshalText fill the pointer, the rest read the value, as on uuid.UUID

// Path is a path of Steps, in the order an Enrollment walks them, with the id every version keeps
// (ADR 0122, ADR 0124). A version's Steps are its root path: the type of the document the
// automation_versions.steps column holds (ADR 0169).
type Path struct {
	ID    ID     `json:"id"`
	Steps []Step `json:"steps"`
}

// Root is a path of the Steps given, with no id yet: Identify gives it one.
func Root(steps ...Step) Path {
	if steps == nil {
		steps = []Step{}
	}
	return Path{Steps: steps}
}

// Step is one Step of a path: its id, which every version keeps, and what it does, a payload of
// its kind's own type. It is stored as one object, the id and the kind (`type`) beside the fields
// of its kind; a field of another kind is refused when it is read.
type Step struct {
	ID      ID
	Payload Payload
}

// New is a Step with no id yet: Identify gives it one.
func New(p Payload) Step { return Step{Payload: p} }

// Payload is what a Step does, one type per kind: Email, Telegram, SMS, WhatsApp, Wait, WaitUntil,
// ApplyTag, RemoveTag, HTTP, End, Branch, Split, WaitForEvent, Enroll, SetField, Notify and OptOut.
// A type switch over it that misses a kind and has no default fails the lint (gochecksumtype); one
// that is about a few kinds says so in its default.
//
//sumtype:decl
type Payload interface {
	Kind() Kind
	// stored is the payload as a version stores it: tag names, a Telegram step's image and
	// unsubscribe button trimmed, an SMS step's link tracking stored only when it is off, an email
	// step's editor version only with its document, and an HTTP step's ClearSecret dropped.
	stored() Payload
}

// Sending is a send Step, Email, Telegram, SMS or WhatsApp: what they share.
type Sending interface {
	Payload
	// Integration is the Integration it sends through, nil for its Channel's default (ADR 0081).
	Integration() *int64
}

// Stored is the Step as a version stores it, its payload in its stored form.
func (s Step) Stored() Step { return Step{ID: s.ID, Payload: s.Payload.stored()} }

// Kind is the Step's kind; "" for a Step with no payload.
func (s Step) Kind() Kind {
	if s.Payload == nil {
		return ""
	}
	return s.Payload.Kind()
}

// Integration is the Integration a send step sends through, nil for its Channel's default and for
// a Step that sends nothing.
func (s Step) Integration() *int64 {
	if p, ok := s.Payload.(Sending); ok {
		return p.Integration()
	}
	return nil
}

// Email sends an email. A step is its content on email (ADR 0218): its subject, preview text, style
// and Doc, BlockNote's Block[] of Email blocks; the save renders them to the Body, the HTML sent,
// with the preview text as its preheader. A step with no Doc has nothing written, and an empty Body.
type Email struct {
	// IntegrationID is the Integration it sends through, of the email Channel; nil is that
	// Channel's default (ADR 0081).
	IntegrationID *int64 `json:"integrationId,omitempty"`
	Subject       string `json:"subject"`
	PreviewText   string `json:"previewText,omitempty"`
	// Style is the message's own style. A write without one (nil) takes the Brand kit's, which the
	// save stores: a stored step always has one.
	Style *emailblocks.Style `json:"style,omitempty"`
	Body  string             `json:"body"`
	Doc   json.RawMessage    `json:"doc,omitempty"`
}

// Telegram sends a Telegram message. Text is Telegram's HTML subset with Liquid merge tags; with
// an ImageURL it is the image's caption.
type Telegram struct {
	IntegrationID *int64 `json:"integrationId,omitempty"`
	Text          string `json:"text"`
	// UnsubscribeButton is the label of the unsubscribe button, "" for none.
	UnsubscribeButton string `json:"unsubscribeButton,omitempty"`
	// ImageURL is the https URL of the image, "" for none.
	ImageURL string `json:"imageUrl,omitempty"`
	// Buttons are the link buttons, one per row, at most telegramrenderbounds.TelegramButtonsMaxItems.
	Buttons []telegram.Button `json:"buttons,omitempty"`
	// LinkPreview is whether a link in the text unfolds a preview; nil is on.
	LinkPreview *bool `json:"linkPreview,omitempty"`
}

// SMS sends a text: plain, with Liquid merge tags.
type SMS struct {
	IntegrationID *int64 `json:"integrationId,omitempty"`
	Text          string `json:"text"`
	// LinkTracking is whether the links of the text go out as short tracked links (ADR 0083); nil
	// is on.
	LinkTracking *bool `json:"linkTracking,omitempty"`
}

// TracksLinks reports whether the links of the text go out as short tracked links: unless the
// step turned it off.
func (s SMS) TracksLinks() bool { return s.LinkTracking == nil || *s.LinkTracking }

// WhatsApp sends a template Meta keeps, its variables filled (ADR 0078).
type WhatsApp struct {
	IntegrationID *int64 `json:"integrationId,omitempty"`
	// Content is nil while no template is chosen.
	Content *whatsappmessage.Content `json:"content,omitempty"`
}

// Wait holds the Enrollment for Seconds before the next Step.
type Wait struct {
	Seconds int `json:"seconds"`
}

// ApplyTag applies the Tag named Tag to the enrolled Contact.
type ApplyTag struct {
	Tag string `json:"tag"`
}

// RemoveTag removes the Tag named Tag from the enrolled Contact.
type RemoveTag struct {
	Tag string `json:"tag"`
}

// Tagging is a Step that applies or removes a Tag, ApplyTag or RemoveTag: what the two share.
type Tagging interface {
	Payload
	// TagName is the name of the Tag the Step applies or removes.
	TagName() string
}

func (p ApplyTag) TagName() string  { return p.Tag }
func (p RemoveTag) TagName() string { return p.Tag }

// Enroll enrolls the Contact in the Automation AutomationID, by its live version, while the
// Enrollment goes on to its next Step (ADR 0125). It is no fork and holds no path. It is the Rule
// Action's member of the same name, the Step's id beside it.
type Enroll ruleaction.EnrollMember

// SetField gives the Custom field Field of the Contact the Value, or clears it, as the Enrollment
// goes on (ADR 0125). It is the Rule Action's member of the same name with the Step's id beside it:
// the Value is the Action's (ruleaction.Value), whose property reads the Enrollment's `event`.
type SetField ruleaction.SetFieldMember

// Notify mails the Memberships MembershipIDs a Notice about the Contact, with the author's Text,
// as the Enrollment goes on (ADR 0125). It is the Rule Action's member of the same name with the
// Step's id beside it.
type Notify ruleaction.NotifyMember

// OptOut records an Unsubscribe of the Contact's own Destination on the Channel from the Sending
// source as the Enrollment goes on (ADR 0277). It is the Rule Action's member of the same name with
// the Step's id beside it. A source that covers the Automation the Step runs in ends the Enrollment.
type OptOut ruleaction.OptOutMember

// HTTP calls a hook (ADR 0039): the call, stored beside Name. In a step being saved, the call's
// empty URL, header value or secret keeps the stored value of the step with the same id. Name is
// the key later Steps read the response it kept by, `http.<name>` (ADR 0161): it belongs to one
// Step id for the Automation's whole life, as a Wait for event's does.
type HTTP struct {
	httpspec.Call

	Name string `json:"name"`
}

// BodyDropped is why an HTTP step kept no body of a 2xx response (ADR 0161), recorded on its Step
// record: the call succeeded all the same, and `http.<name>` holds only the status.
type BodyDropped string

// The reasons an HTTP step keeps no body.
const (
	// BodyNotJSON: the body is no JSON document, or one PostgreSQL cannot store (a NUL character).
	BodyNotJSON BodyDropped = "not_json"
	// BodyNotObject: the body is JSON, but no object.
	BodyNotObject BodyDropped = "not_object"
	// BodyTooLarge: the body weighs more than an Event's properties may.
	BodyTooLarge BodyDropped = "too_large"
)

// Values is every reason, as an ent enum column takes them.
func (BodyDropped) Values() []string {
	return []string{string(BodyNotJSON), string(BodyNotObject), string(BodyTooLarge)}
}

// RecordedEffect is what a Set field or Notify Step did (ADR 0159).
type RecordedEffect struct {
	FieldValue   map[string]any `json:"fieldValue,omitempty"`
	RecipientIDs []int64        `json:"recipientIds,omitempty"`
	Notification *string        `json:"notification,omitempty"`
}

// End finishes its path and ends the Enrollment as completed at once (ADR 0124): a path stops early
// by design, which is no exit. It holds nothing but its id, and it is the last Step of its path.
type End struct{}

// Branch sends an Enrollment down the first of its Paths whose Condition holds on the Contact's
// live data when it reaches the Branch, down Otherwise when none does, and down Unknown when the
// first Condition that is not false is unknown (ADR 0124). Its paths rejoin at the Step after it.
type Branch struct {
	Paths     []BranchPath `json:"paths"`
	Otherwise Path         `json:"otherwise"`
	Unknown   *Path        `json:"unknown,omitempty"`
}

// BranchPath is a listed path of a Branch: its id, the Condition that sends an Enrollment down it
// and its Steps.
type BranchPath struct {
	ID        ID                   `json:"id"`
	Condition conditiontree.Branch `json:"condition"`
	Steps     []Step               `json:"steps"`
}

// Choose returns the path decided by the first non-false Condition (ADR 0124).
// The caller supplies one truth per listed path in definition order.
func (b Branch) Choose(truths []conditiontree.Truth) ID {
	for i, truth := range truths {
		if truth == conditiontree.TruthFalse {
			continue
		}
		if truth == conditiontree.TruthTrue {
			return b.Paths[i].ID
		}
		if b.Unknown != nil {
			return b.Unknown.ID
		}
		break
	}
	return b.Otherwise.ID
}

// Conditions are the Conditions of the listed paths, in the order they are tested.
func (b Branch) Conditions() []conditiontree.Branch {
	out := make([]conditiontree.Branch, len(b.Paths))
	for i, p := range b.Paths {
		out[i] = p.Condition
	}
	return out
}

// Fork is a Step whose paths rejoin after it (ADR 0122, ADR 0124): the walker reaches the Steps of
// its paths through it, and a new fork kind implements it.
type Fork interface {
	Payload
	// Forks are the fork's paths, each with where it lies in the Step's document, in the order the
	// walker visits them: a Branch's listed paths, then otherwise, then unknown when it has one.
	Forks() []PlacedPath
	// WithForks is the fork with its paths replaced by paths, given in the order Forks gives them;
	// what else it holds (a path's Condition) is kept.
	WithForks(paths []Path) Fork
}

// PlacedPath is a path of a fork and where it lies in its Step's document (`paths[0]`,
// `otherwise`): a refusal of a Step in it is placed through it (Locations).
type PlacedPath struct {
	Place string
	Path  Path
}

// listedPlace is where the i-th listed path of a fork lies in its Step's document.
func listedPlace(i int) string { return fieldpath.Index("paths", i) }

func (b Branch) Forks() []PlacedPath {
	out := make([]PlacedPath, 0, len(b.Paths)+2)
	for i, p := range b.Paths {
		out = append(out, PlacedPath{Place: listedPlace(i), Path: Path{ID: p.ID, Steps: p.Steps}})
	}
	out = append(out, PlacedPath{Place: "otherwise", Path: b.Otherwise})
	if b.Unknown != nil {
		out = append(out, PlacedPath{Place: "unknown", Path: *b.Unknown})
	}
	return out
}

func (b Branch) WithForks(paths []Path) Fork {
	listed := make([]BranchPath, len(b.Paths))
	for i, p := range b.Paths {
		listed[i] = BranchPath{ID: paths[i].ID, Condition: p.Condition, Steps: paths[i].Steps}
	}
	out := Branch{Paths: listed, Otherwise: paths[len(listed)]}
	if b.Unknown != nil {
		unknown := paths[len(listed)+1]
		out.Unknown = &unknown
	}
	return out
}

// Split sends an Enrollment down one of its Paths by weight (ADR 0124): a draw of its Contact, its
// Step and its round (Draw) lands on a path by the running total of the weights (At). An empty path
// is a holdout, sent nothing. Its paths rejoin at the Step after it.
type Split struct {
	// ConversionWindowDays is how long after an Enrollment passes the Split its goal still counts for
	// its path (ADR 0192), 1 to 30; the save checks it.
	ConversionWindowDays int         `json:"conversionWindowDays"`
	Paths                []SplitPath `json:"paths"`
}

// SplitPath is a path of a Split: its id, its weight, a whole share of 100, and its Steps.
type SplitPath struct {
	ID     ID     `json:"id"`
	Weight int    `json:"weight"`
	Steps  []Step `json:"steps"`
}

func (s Split) Forks() []PlacedPath {
	out := make([]PlacedPath, len(s.Paths))
	for i, p := range s.Paths {
		out[i] = PlacedPath{Place: listedPlace(i), Path: Path{ID: p.ID, Steps: p.Steps}}
	}
	return out
}

func (s Split) WithForks(paths []Path) Fork {
	out := make([]SplitPath, len(s.Paths))
	for i, p := range s.Paths {
		out[i] = SplitPath{ID: paths[i].ID, Weight: p.Weight, Steps: paths[i].Steps}
	}
	return Split{ConversionWindowDays: s.ConversionWindowDays, Paths: out}
}

// At is the path a draw of 0 to 99 lands on: the first whose running total of the weights exceeds
// it. The save holds the weights to whole numbers of at least 1 summing to 100, so every draw lands
// on a path; a draw past the total lands on the last path.
func (s Split) At(draw int) ID {
	total := 0
	for _, p := range s.Paths {
		total += p.Weight
		if draw < total {
			return p.ID
		}
	}
	if len(s.Paths) == 0 {
		return ID{}
	}
	return s.Paths[len(s.Paths)-1].ID
}

// Draw is the draw, 0 to 99, of the Contact at the Split's Step in the round (ADR 0124): the first
// eight bytes of the SHA-256 of "<contact>:<step>:<round>", big-endian, mod 100. The round is the
// Enrollment's ordinal (ADR 0127), or the anniversary year of one a yearly date Trigger made (ADR
// 0126). It holds no random state, so the same round always draws the same, and a new one draws
// again.
func Draw(contactID int64, step ID, round int) int {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s:%d", contactID, step, round))
	return int(binary.BigEndian.Uint64(sum[:8]) % 100)
}

func (p Email) Integration() *int64    { return p.IntegrationID }
func (p Telegram) Integration() *int64 { return p.IntegrationID }
func (s SMS) Integration() *int64      { return s.IntegrationID }
func (p WhatsApp) Integration() *int64 { return p.IntegrationID }

func (p Email) stored() Payload {
	if len(p.Doc) == 0 {
		p.Doc = nil
	}
	return p
}

func (p Telegram) stored() Payload {
	p.ImageURL, p.UnsubscribeButton = strings.TrimSpace(p.ImageURL), strings.TrimSpace(p.UnsubscribeButton)
	return p
}

func (s SMS) stored() Payload {
	if s.TracksLinks() {
		s.LinkTracking = nil // on is the default, stored as nothing
	}
	return s
}

func (p WhatsApp) stored() Payload  { return p }
func (p Wait) stored() Payload      { return p }
func (p ApplyTag) stored() Payload  { return ApplyTag{Tag: strings.TrimSpace(p.Tag)} }
func (p RemoveTag) stored() Payload { return RemoveTag{Tag: strings.TrimSpace(p.Tag)} }
func (p HTTP) stored() Payload {
	p.ClearSecret = false
	return p
}
func (p End) stored() Payload    { return p }
func (p Enroll) stored() Payload { return p }

// stored is the SetField with the fields of its value that do not belong to its kind dropped.
func (p SetField) stored() Payload { return SetField(ruleaction.SetFieldMember(p).Stored()) }

// stored is the Notify with its Members as given.
func (p Notify) stored() Payload {
	return Notify{MembershipIDs: slices.Clone(p.MembershipIDs), Text: p.Text}
}

// stored is the OptOut as it is.
func (p OptOut) stored() Payload { return p }

// stored is the Branch as it is: the walker stores the Steps of its paths (Rewrite).
func (b Branch) stored() Payload { return b }

// stored is the Split as it is: the walker stores the Steps of its paths (Rewrite).
func (s Split) stored() Payload { return s }

func (Email) Kind() Kind     { return KindEmail }
func (Telegram) Kind() Kind  { return KindTelegram }
func (SMS) Kind() Kind       { return KindSMS }
func (WhatsApp) Kind() Kind  { return KindWhatsApp }
func (Wait) Kind() Kind      { return KindWait }
func (ApplyTag) Kind() Kind  { return KindApplyTag }
func (RemoveTag) Kind() Kind { return KindRemoveTag }
func (HTTP) Kind() Kind      { return KindHTTP }
func (End) Kind() Kind       { return KindEnd }
func (Enroll) Kind() Kind    { return KindEnroll }
func (SetField) Kind() Kind  { return KindSetField }
func (Notify) Kind() Kind    { return KindNotify }
func (OptOut) Kind() Kind    { return KindOptOut }
func (Branch) Kind() Kind    { return KindBranch }
func (Split) Kind() Kind     { return KindSplit }

// decoders read the fields of each kind's payload, refusing any field the kind does not hold.
var decoders = map[Kind]func([]byte) (Payload, error){
	KindEmail:        decodeAs[Email],
	KindTelegram:     decodeAs[Telegram],
	KindSMS:          decodeAs[SMS],
	KindWhatsApp:     decodeAs[WhatsApp],
	KindWait:         decodeAs[Wait],
	KindWaitUntil:    decodeAs[WaitUntil],
	KindApplyTag:     decodeAs[ApplyTag],
	KindRemoveTag:    decodeAs[RemoveTag],
	KindHTTP:         decodeAs[HTTP],
	KindEnd:          decodeAs[End],
	KindBranch:       decodeAs[Branch],
	KindSplit:        decodeAs[Split],
	KindWaitForEvent: decodeAs[WaitForEvent],
	KindEnroll:       decodeAs[Enroll],
	KindSetField:     decodeAs[SetField],
	KindNotify:       decodeAs[Notify],
	KindOptOut:       decodeAs[OptOut],
}

func decodeAs[P Payload](b []byte) (Payload, error) {
	var p P
	if err := decodeClosed(b, &p); err != nil {
		return nil, err
	}
	return p, nil
}

// MarshalJSON writes the Step as one object: its id and kind beside its payload's fields.
func (s Step) MarshalJSON() ([]byte, error) {
	if s.Payload == nil {
		return nil, errors.New("automationstep: a step without a payload")
	}
	return tagged(s.Payload, map[string]any{"id": s.ID, "type": s.Payload.Kind()})
}

// UnmarshalJSON reads a Step written by MarshalJSON. A kind nobody knows, and a field the Step's
// kind does not hold, are errors: the stored payload is closed.
func (s *Step) UnmarshalJSON(b []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	var id ID
	if raw, ok := fields["id"]; ok {
		if err := json.Unmarshal(raw, &id); err != nil {
			return fmt.Errorf("step id: %w", err)
		}
	}
	delete(fields, "id")
	p, err := untagged(fields, "step", "type", decoders)
	if err != nil {
		return err
	}
	*s = Step{ID: id, Payload: p}
	return nil
}

// ErrBadID is a Step's or a path's id that another Step or path of the version holds too. Identify returns it as a *BadIDError.
var ErrBadID = errors.New("automationstep: bad id")

// BadIDError is a refused id: Detail names the Step by its id and kind, or the path, and says
// why. It is ErrBadID (errors.Is).
type BadIDError struct {
	Detail string
}

func (e *BadIDError) Error() string { return ErrBadID.Error() + ": " + e.Detail }

func (e *BadIDError) Unwrap() error { return ErrBadID }

// NewID mints the id of a Step or a path.
func NewID() ID { return ID(uuid.New()) }

// Identify gives the root path, each Step of the tree and each path of its forks that has no id
// one from mint, and keeps an id it holds. An id two of them share is a *BadIDError naming the Step
// by its id and kind, or the path. The path given is left as it was.
func Identify(p Path, mint func() ID) (Path, error) {
	seen := map[ID]bool{}
	// claim keeps or mints the id of the Step st, or of the path for nil.
	claim := func(id ID, st *Step) (ID, error) {
		if id.IsZero() {
			id = mint()
		}
		name := func(id string) string {
			if st == nil {
				return "the path " + id
			}
			return fmt.Sprintf("step %s (%s)", id, st.Kind())
		}
		if seen[id] {
			return ID{}, &BadIDError{Detail: name(id.String()) + ": the id is used twice in the version"}
		}
		seen[id] = true
		return id, nil
	}
	root, err := claim(p.ID, nil)
	if err != nil {
		return Path{}, err
	}
	out, err := Map(p, func(_ int, st *Step) (Step, error) {
		id, err := claim(st.ID, st)
		if err != nil {
			return Step{}, err
		}
		f, ok := st.Payload.(Fork)
		if !ok {
			return Step{ID: id, Payload: st.Payload}, nil
		}
		// A fork's paths are claimed after the fork and before their Steps, which Map reaches next.
		paths := forkPaths(f)
		for i := range paths {
			if paths[i].ID, err = claim(paths[i].ID, nil); err != nil {
				return Step{}, err
			}
		}
		return Step{ID: id, Payload: f.WithForks(paths)}, nil
	})
	if err != nil {
		return Path{}, err
	}
	out.ID = root
	return out, nil
}
