// Package postmark is the Inbound adapter of Postmark (ADR 0254): the deliveries, bounces and spam
// complaints of one message stream's webhook, as the facts the core reads. Postmark does not sign
// webhooks; its documented protection is HTTP basic auth in the webhook URL (and an IP allowlist,
// which is the network's to do), so the request is verified by the user and the password the
// Integration holds.
//
// One webhook per message stream, enabled for the triggers Delivery, Bounce and Spam complaint;
// the RecordType names the trigger and a Bounce's Type names the kind of bounce. The mapping is a
// decision of ours (Postmark documents only HardBounce as hard and SoftBounce and Transient as
// soft):
//
//	delivery     RecordType Delivery.
//	hard bounce  HardBounce, BadEmailAddress (the address is not an address).
//	delay        Transient: Postmark's own words are a temporary issue it keeps retrying.
//	soft bounce  SoftBounce, DnsError (temporary by Postmark's own words), Blocked and DMARCPolicy
//	             (the sender is refused, not the address) and Unknown (it cannot be classified, so
//	             it never suppresses an address).
//	ignored      everything else: not a Delivery notice of the address (Unsubscribe, Subscribe,
//	             AutoResponder, Open, Click, ...) or not a provider outcome (ManuallyDeactivated,
//	             SMTPApiError, ...).
//
// Postmark has no webhook for a message it never attempted (a rejected send fails the API call), so
// the adapter reports no drop.
package postmark

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// Adapter reads Postmark's webhooks.
type Adapter struct{}

// New builds the adapter.
func New() *Adapter { return &Adapter{} }

// Reporting says Postmark reports deliveries and complaints beside bounces and delays.
func (*Adapter) Reporting(inbound.PostmarkSettings) inbound.Reporting {
	return inbound.Reporting{Deliveries: true, Complaints: true}
}

// record is the part of a Postmark webhook body the adapter reads. A Delivery names its address
// Recipient, a Bounce or a Spam complaint Email.
type record struct {
	RecordType  string         `json:"RecordType"`
	Type        string         `json:"Type"`
	ID          json.Number    `json:"ID"`
	MessageID   string         `json:"MessageID"`
	Email       string         `json:"Email"`
	Recipient   string         `json:"Recipient"`
	From        string         `json:"From"`
	Details     string         `json:"Details"`
	Description string         `json:"Description"`
	Metadata    map[string]any `json:"Metadata"`
}

// Handle verifies the basic auth, then reads the body, so nothing is read from an unverified
// request.
func (*Adapter) Handle(_ context.Context, in inbound.Input, s inbound.PostmarkSettings) (inbound.Result, error) {
	if err := inbound.VerifyBasicAuth(in.Request, s.User, s.Secret.Accepted()); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: %w", inbound.ErrUnauthentic, err)
	}
	if len(in.Request.Body) > inbound.MaxBodyBytes {
		return inbound.Result{}, fmt.Errorf("%w: body is over %d bytes", inbound.ErrMalformed, inbound.MaxBodyBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(in.Request.Body))
	var r record
	if err := dec.Decode(&r); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: body is not a JSON object: %w", inbound.ErrMalformed, err)
	}
	n, ok := r.notice()
	if !ok {
		return inbound.Result{}, nil
	}
	var b inbound.Builder
	if err := b.Notice(n); err != nil {
		return inbound.Result{}, err
	}
	return b.Result(), nil
}

// softStatus is the enhanced status code a soft bounce's Type implies.
var softStatus = map[string]string{"SoftBounce": "4.2.0", "DnsError": "4.4.0", "Blocked": "4.7.0", "DMARCPolicy": "4.7.0"}

// fromDomain matches the domain at the end of a From written `Name <a@b>` or `a@b`.
var fromDomain = regexp.MustCompile(`@([a-z0-9.-]+)>?\s*$`)

// notice is the Delivery notice the record is, false for a record that is not one.
func (r record) notice() (inbound.DeliveryNotice, bool) {
	n := inbound.DeliveryNotice{
		ID:          r.ID.String(),
		Destination: r.Email,
		MessageID:   r.MessageID,
		Reason:      r.Details,
		TestSend:    r.testSend(),
	}
	if n.ID == "" {
		n.ID = r.MessageID
	}
	if n.Destination == "" {
		n.Destination = r.Recipient
	}
	if n.Reason == "" {
		n.Reason = r.Description
	}
	if m := fromDomain.FindStringSubmatch(strings.ToLower(r.From)); m != nil {
		n.SendingDomain = m[1]
	}
	switch r.RecordType {
	case "SpamComplaint":
		n.Kind = inbound.Complaint
	case "Delivery":
		n.Kind = inbound.Delivery
	case "Bounce":
		switch r.Type {
		case "HardBounce", "BadEmailAddress":
			n.Kind, n.Hard = inbound.Bounce, true
		case "Transient":
			n.Kind = inbound.Delay
		case "SoftBounce", "DnsError", "Blocked", "DMARCPolicy", "Unknown":
			n.Kind, n.StatusCode = inbound.Bounce, softStatus[r.Type]
		default:
			return inbound.DeliveryNotice{}, false
		}
	default:
		return inbound.DeliveryNotice{}, false
	}
	return n, true
}

// testSend reports whether the metadata Postmark echoes says the mail was a Test send.
func (r record) testSend() bool {
	for k, v := range r.Metadata {
		if s, ok := v.(string); ok && strings.EqualFold(k, "sphericon-origin") && s == "test" {
			return true
		}
	}
	return false
}
