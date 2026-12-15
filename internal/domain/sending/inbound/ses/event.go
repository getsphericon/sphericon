package ses

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// event is the SES event an SNS notification carries as its Message, as either naming of SES
// delivers it: notificationType for identity notifications, eventType for configuration-set event
// publishing.
type event struct {
	NotificationType string `json:"notificationType"`
	EventType        string `json:"eventType"`
	Mail             struct {
		Source      string              `json:"source"`
		MessageID   string              `json:"messageId"`
		Destination []string            `json:"destination"`
		Tags        map[string][]string `json:"tags"`
		Headers     []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"headers"`
	} `json:"mail"`
	Bounce struct {
		BounceType        string `json:"bounceType"`
		BounceSubType     string `json:"bounceSubType"`
		BouncedRecipients []struct {
			EmailAddress   string  `json:"emailAddress"`
			DiagnosticCode *string `json:"diagnosticCode"`
			Status         *string `json:"status"`
		} `json:"bouncedRecipients"`
	} `json:"bounce"`
	Complaint struct {
		ComplainedRecipients []struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"complainedRecipients"`
	} `json:"complaint"`
	Delivery struct {
		Recipients []string `json:"recipients"`
	} `json:"delivery"`
	DeliveryDelay struct {
		DelayType         string `json:"delayType"`
		DelayedRecipients []struct {
			EmailAddress   string  `json:"emailAddress"`
			DiagnosticCode *string `json:"diagnosticCode"`
		} `json:"delayedRecipients"`
	} `json:"deliveryDelay"`
	Reject struct {
		Reason *string `json:"reason"`
	} `json:"reject"`
	Failure struct {
		ErrorMessage *string `json:"errorMessage"`
	} `json:"failure"`
}

// kind is the naming of the event's type either field gives.
func (e *event) kind() string {
	if e.NotificationType != "" {
		return e.NotificationType
	}
	return e.EventType
}

// transientStatus is the enhanced status code a Transient bounce's sub-type implies when its
// recipient carries none.
var transientStatus = map[string]string{
	"MailboxFull": "4.2.2", "MessageTooLarge": "4.3.4", "ContentRejected": "4.6.0", "AttachmentRejected": "4.6.0",
}

// sourceDomain matches the domain of the address a mail was sent from, written `Name <a@b>` or
// `a@b`.
var (
	sourceNamed = regexp.MustCompile(`<[^<>@\s]+@([^<>\s]+)>\s*$`)
	sourceBare  = regexp.MustCompile(`^\s*[^<>@\s]+@([^<>\s]+)\s*$`)
)

func sourceDomain(source string) string {
	if m := sourceNamed.FindStringSubmatch(source); m != nil {
		return m[1]
	}
	if m := sourceBare.FindStringSubmatch(source); m != nil {
		return m[1]
	}
	return ""
}

// testSend reports whether the event says the mail was a Test send: its origin is carried by a tag
// or a header of the message.
func (e *event) testSend() bool {
	if slices.Contains(e.Mail.Tags["sphericon-origin"], "test") {
		return true
	}
	for _, h := range e.Mail.Headers {
		if strings.EqualFold(h.Name, "x-sphericon-origin") && h.Value == "test" {
			return true
		}
	}
	return false
}

// readEvent turns the SES event in raw into one Delivery notice per recipient, each under the
// event's id (a redelivery dedupes on it and the Destination). Bounce, Complaint, Delivery,
// DeliveryDelay, Reject and Rendering Failure carry facts; Send, Open, Click, Subscription and any
// other type are acknowledged and record nothing.
func readEvent(eventID string, raw []byte) (inbound.Result, error) {
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		return inbound.Result{}, fmt.Errorf("%w: the SES event is not valid: %w", inbound.ErrUnreadable, err)
	}
	base := inbound.DeliveryNotice{
		ID: eventID, TestSend: e.testSend(), SendingDomain: sourceDomain(e.Mail.Source), MessageID: e.Mail.MessageID,
	}
	var b inbound.Builder
	add := func(kind inbound.Kind, address, reason string) error {
		if strings.Join(strings.Fields(address), "") == "" {
			return nil // a blank recipient is skipped
		}
		n := base
		n.Kind, n.Destination, n.Reason = kind, address, reason
		return b.Notice(n)
	}
	if err := e.collect(base, add, &b); err != nil {
		return inbound.Result{}, err
	}
	return b.Result(), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// collect adds the notices of the event by its kind: one per recipient the kind names.
func (e *event) collect(base inbound.DeliveryNotice, add func(inbound.Kind, string, string) error, b *inbound.Builder) error {
	switch e.kind() {
	case "Bounce":
		return e.collectBounce(base, add, b)
	case "Complaint":
		for _, r := range e.Complaint.ComplainedRecipients {
			if err := add(inbound.Complaint, r.EmailAddress, ""); err != nil {
				return err
			}
		}
	case "Delivery":
		for _, r := range e.Delivery.Recipients {
			if err := add(inbound.Delivery, r, ""); err != nil {
				return err
			}
		}
	case "DeliveryDelay":
		for _, r := range e.DeliveryDelay.DelayedRecipients {
			reason := e.DeliveryDelay.DelayType
			if r.DiagnosticCode != nil {
				reason = *r.DiagnosticCode
			}
			if err := add(inbound.Delay, r.EmailAddress, reason); err != nil {
				return err
			}
		}
	case "Reject":
		for _, r := range e.Mail.Destination {
			if err := add(inbound.Drop, r, deref(e.Reject.Reason)); err != nil {
				return err
			}
		}
	case "Rendering Failure":
		for _, r := range e.Mail.Destination {
			if err := add(inbound.Drop, r, deref(e.Failure.ErrorMessage)); err != nil {
				return err
			}
		}
	}
	return nil
}

// suppressionListSubtypes are the sub-types of a Permanent bounce that SES reports when it refused
// a send to an address on its own suppression list without attempting it (ADR 0267).
var suppressionListSubtypes = []string{"OnAccountSuppressionList", "OnTenantSuppressionList", "Suppressed"}

// collectBounce adds a notice per recipient: a Permanent bounce from SES's own suppression list is a
// drop, any other permanent bounce is hard, and a transient bounce's status falls back to the one
// its subtype implies.
func (e *event) collectBounce(base inbound.DeliveryNotice, add func(inbound.Kind, string, string) error, b *inbound.Builder) error {
	if e.Bounce.BounceType == "Permanent" && slices.Contains(suppressionListSubtypes, e.Bounce.BounceSubType) {
		for _, r := range e.Bounce.BouncedRecipients {
			if err := add(inbound.Drop, r.EmailAddress, deref(r.DiagnosticCode)); err != nil {
				return err
			}
		}
		return nil
	}
	hard := e.Bounce.BounceType == "Permanent"
	fallback := ""
	if e.Bounce.BounceType == "Transient" {
		fallback = transientStatus[e.Bounce.BounceSubType]
	}
	for _, r := range e.Bounce.BouncedRecipients {
		if strings.Join(strings.Fields(r.EmailAddress), "") == "" {
			continue
		}
		n := base
		n.Kind, n.Destination, n.Hard = inbound.Bounce, r.EmailAddress, hard
		n.Reason = deref(r.DiagnosticCode)
		n.StatusCode = fallback
		if r.Status != nil && *r.Status != "" {
			n.StatusCode = *r.Status
		}
		if err := b.Notice(n); err != nil {
			return err
		}
	}
	return nil
}
