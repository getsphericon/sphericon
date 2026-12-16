package inbound

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/smshttpbounds"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Byte bounds of provider payload fields.
const (
	maxIDBytes     = smshttpbounds.SmsTranslatorProviderIdMaxLength
	maxAddrBytes   = 254
	maxDomainBytes = 253
)

// EmailChannel is the Channel of a Delivery notice that names none: notices were email's alone
// before the other Channels.
const EmailChannel = Channel("email")

// noticeKinds are the kinds of a Delivery notice.
var noticeKinds = []Kind{Bounce, Complaint, Delivery, Delay, Drop, Undelivered}

// IsNoticeKind reports whether k is the kind of a Delivery notice.
func IsNoticeKind(k Kind) bool { return slices.Contains(noticeKinds, k) }

// IsChannel reports whether ch is a Channel of ADR 0074.
func IsChannel(ch Channel) bool { return slices.Contains(channels, ch) }

// RFC 3463 allows one to three digits per subject and detail, without leading zeroes.
const statusCodePattern = `[245]\.(?:0|[1-9]\d{0,2})\.(?:0|[1-9]\d{0,2})`

var (
	validStatusCode = regexp.MustCompile("^" + statusCodePattern + "$")
	// Match a whole code, including when a sentence ends with it. An IPv4 address
	// or a longer dotted identifier must never classify a bounce.
	diagnosticStatusCode = regexp.MustCompile(`(?:^|[^\w.])(` + statusCodePattern + `)(?:$|[^\w.]|\.(?:$|\s))`)
)

// BounceStatusCode reads a bounce's enhanced status code, falling back to the diagnostic when the
// adapter supplies none.
func (n DeliveryNotice) BounceStatusCode() string {
	if n.StatusCode != "" {
		return n.StatusCode
	}
	if match := diagnosticStatusCode.FindStringSubmatch(n.Reason); match != nil {
		return match[1]
	}
	return ""
}

// The Normalize functions are the one place Go validates a fact, whichever adapter produced it: a
// closed kind, a bounded and trimmed string, a parsed address where the kind has one. They return
// the fact as the core reads it, or an error that is the adapter's mistake (an adapter wraps it in
// ErrUnreadable).

// NormalizeNotice validates a Delivery notice. An empty Channel is email.
func NormalizeNotice(n DeliveryNotice) (DeliveryNotice, error) {
	if err := validID(n.ID); err != nil {
		return DeliveryNotice{}, err
	}
	if n.Channel == "" {
		n.Channel = EmailChannel
	}
	if !IsChannel(n.Channel) {
		return DeliveryNotice{}, fmt.Errorf("channel %q is not a Channel", n.Channel)
	}
	if !IsNoticeKind(n.Kind) {
		return DeliveryNotice{}, fmt.Errorf("kind %q is not a Delivery notice kind", n.Kind)
	}
	if n.Kind == Undelivered && n.Channel == EmailChannel {
		return DeliveryNotice{}, errors.New("undelivered is not a kind on email: a message that did not arrive bounced")
	}
	// An SMS report identifies the text by provider id. The number in the matched Outbound
	// message is authoritative and does not have to be repeated in the report.
	if n.Channel != SMSChannel || n.Destination != "" {
		dest, err := noticeDestination(n.Channel, n.Destination)
		if err != nil {
			return DeliveryNotice{}, err
		}
		n.Destination = dest
	}
	if n.StatusCode != "" && !validStatusCode.MatchString(n.StatusCode) {
		return DeliveryNotice{}, errors.New("status_code is not an enhanced status code")
	}
	if err := checkOptionalID("status", n.Status); err != nil {
		return DeliveryNotice{}, err
	}
	if err := checkOptionalID("error_code", n.ErrorCode); err != nil {
		return DeliveryNotice{}, err
	}
	if err := checkOptionalID("message_id", n.MessageID); err != nil {
		return DeliveryNotice{}, err
	}
	if n.SendingDomain != "" {
		domain := strings.ToLower(strings.TrimSpace(n.SendingDomain))
		if len(domain) > maxDomainBytes || !validDomain(domain) {
			return DeliveryNotice{}, errors.New("sending_domain is not a domain")
		}
		n.SendingDomain = domain
	}
	if !utf8.ValidString(n.Reason) {
		return DeliveryNotice{}, errors.New("reason is not valid UTF-8")
	}
	n.Reason = lo.Substring(strings.TrimSpace(n.Reason), 0, MaxReasonChars)
	return n, nil
}

// noticeDestination checks where a notice's message went: on email a parsed, lower-cased address;
// on another Channel a Destination as an Inbound message has one.
func noticeDestination(ch Channel, d string) (string, error) {
	if ch != EmailChannel {
		return validDestination(d)
	}
	if len(d) > maxAddrBytes {
		return "", errors.New("destination is too long")
	}
	addr, err := mail.ParseAddress(d)
	if err != nil {
		return "", fmt.Errorf("destination is not an address: %w", err)
	}
	address, err := emailaddress.Parse(addr.Address)
	if err != nil {
		return "", fmt.Errorf("destination is not an address: %w", err)
	}
	return address.String(), nil
}

// NormalizeMessage validates an Inbound message.
func NormalizeMessage(m InboundMessage) (InboundMessage, error) {
	if err := validID(m.ID); err != nil {
		return InboundMessage{}, err
	}
	if !IsChannel(m.Channel) {
		return InboundMessage{}, fmt.Errorf("channel %q is not a Channel", m.Channel)
	}
	dest, err := validDestination(m.Destination)
	if err != nil {
		return InboundMessage{}, err
	}
	m.Destination = dest
	for name, v := range map[string]string{"country": m.Country, "chat_id": m.ChatID, "message_id": m.MessageID, "callback_id": m.CallbackID} {
		if err := checkOptionalID(name, v); err != nil {
			return InboundMessage{}, err
		}
	}
	if m.Text, err = cutText("text", m.Text, MaxTextChars); err != nil {
		return InboundMessage{}, err
	}
	if m.Payload, err = cutText("payload", m.Payload, MaxPayloadChars); err != nil {
		return InboundMessage{}, err
	}
	m.OccurredAt = m.OccurredAt.UTC()
	return m, nil
}

// NormalizeReachability validates a Reachability change: a reason exactly when the Destination can
// no longer be reached.
func NormalizeReachability(c ReachabilityChange) (ReachabilityChange, error) {
	if err := validID(c.ID); err != nil {
		return ReachabilityChange{}, err
	}
	dest, err := validDestination(c.Destination)
	if err != nil {
		return ReachabilityChange{}, err
	}
	c.Destination = dest
	switch {
	case c.Reachable && c.Reason != "":
		return ReachabilityChange{}, errors.New("a reachable Destination has no reason")
	case c.Reachable, c.Reason == Blocked, c.Reason == Deactivated:
	default:
		return ReachabilityChange{}, fmt.Errorf("reason %q is not blocked or deactivated", c.Reason)
	}
	c.OccurredAt = c.OccurredAt.UTC()
	return c, nil
}

// ParseTime reads an occurred_at: an RFC 3339 time, zero when absent.
func ParseTime(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		return time.Time{}, errors.New("occurred_at is not an RFC 3339 time")
	}
	return t.UTC(), nil
}

// validID checks a fact's provider event id.
func validID(id string) error {
	if len(id) < smshttpbounds.SmsTranslatorProviderIdMinLength || len(id) > maxIDBytes || !utf8.ValidString(id) {
		return fmt.Errorf("id must be a non-empty string of at most %d bytes", maxIDBytes)
	}
	return nil
}

// checkOptionalID checks an optional provider id (a message id, a chat id): "" when absent.
func checkOptionalID(name, v string) error {
	if v == "" {
		return nil
	}
	if len(v) > maxIDBytes || !utf8.ValidString(v) {
		return fmt.Errorf("%s must be a string of at most %d bytes", name, maxIDBytes)
	}
	return nil
}

// validDestination checks the Destination of an Inbound message or a Reachability change: a
// trimmed, non-empty, bounded string. It is not parsed as an email address: on most Channels it is
// not one (a Telegram user id, a phone number).
func validDestination(d string) (string, error) {
	d = strings.TrimSpace(d)
	if d == "" || len(d) > maxAddrBytes || !utf8.ValidString(d) {
		return "", errors.New("destination must be a non-empty string of at most 254 bytes")
	}
	return d, nil
}

// cutText checks free text a person wrote: valid UTF-8, cut at limit characters.
func cutText(name, v string, limit uint) (string, error) {
	if !utf8.ValidString(v) {
		return "", fmt.Errorf("%s is not valid UTF-8", name)
	}
	return lo.Substring(v, 0, limit), nil
}

func validDomain(d string) bool {
	if d == "" {
		return false
	}
	for _, c := range d {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '.':
		default:
			return false
		}
	}
	return true
}

// Unreadable wraps a fact's validation error as the adapter's ErrUnreadable.
func Unreadable(i int, err error) error {
	return fmt.Errorf("%w: fact %d: %w", ErrUnreadable, i, err)
}

// Builder collects the validated facts of one request into a Result, refusing more than MaxFacts of
// every kind together. An adapter adds each fact through it, so no adapter emits an unvalidated one.
type Builder struct {
	res   Result
	count int
}

// Notice validates n and adds it.
func (b *Builder) Notice(n DeliveryNotice) error {
	f, err := NormalizeNotice(n)
	if err != nil {
		return Unreadable(b.count, err)
	}
	b.res.Notices = append(b.res.Notices, f)
	return b.counted()
}

// Message validates m and adds it.
func (b *Builder) Message(m InboundMessage) error {
	f, err := NormalizeMessage(m)
	if err != nil {
		return Unreadable(b.count, err)
	}
	b.res.InboundMessages = append(b.res.InboundMessages, f)
	return b.counted()
}

// Reachability validates c and adds it.
func (b *Builder) Reachability(c ReachabilityChange) error {
	f, err := NormalizeReachability(c)
	if err != nil {
		return Unreadable(b.count, err)
	}
	b.res.ReachabilityChanges = append(b.res.ReachabilityChanges, f)
	return b.counted()
}

func (b *Builder) counted() error {
	b.count++
	if b.count > MaxFacts {
		return fmt.Errorf("%w: more than %d facts", ErrUnreadable, MaxFacts)
	}
	return nil
}

// Result is the facts added so far.
func (b *Builder) Result() Result { return b.res }
