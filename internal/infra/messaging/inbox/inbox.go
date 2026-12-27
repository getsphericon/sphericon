// Package inbox implements the Test inbox provider (ADR 0058): it delivers nothing outside
// and keeps each message it is sent as a Captured message through the Capturer the catalog
// hands its builder. It has no credentials, reports a ceiling of 200 messages per rolling 24
// hours (what it keeps) and confirms delivery when it accepts a message.
package inbox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/textproto"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// PerDay is the Test inbox's own ceiling per rolling 24 hours, equal to what it keeps per
// Workspace by default.
const PerDay = 200

// ID is the Test inbox's id in the provider catalog. It is the only place the app names it:
// everything else reads it as a Built-in provider (ADR 0319).
const ID providers.ID = "inbox"

// Descriptor registers the Test inbox's sender with the messaging catalog. A sender of it is a
// generic sender with no Connection; its one setting is the optional From address.
func Descriptor() messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: ID,
		Channel:  channels.Email,
		Build: func(config []byte, deps messaging.Deps) (any, error) {
			s := &sender{capturer: deps.Capturer, from: defaultFrom}
			var stored struct {
				Values map[string]string `json:"values"`
			}
			if len(config) > 0 {
				if err := json.Unmarshal(config, &stored); err != nil {
					return nil, fmt.Errorf("inbox: invalid config: %w", err)
				}
			}
			if from, err := emailaddress.Parse(stored.Values[fromProperty]); err == nil {
				s.from = from
			}
			return s, nil
		},
	}
}

const (
	fromProperty = "from"
	defaultFrom  = emailaddress.Address("noreply@test-inbox.invalid")
	draft        = `"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object"`
)

// Adapter is the Test inbox as an adapter of the Provider executor, registered like any other:
// its manifest says it is a Built-in provider and what its sender takes. The messages it is sent
// are kept in the app (Descriptor), not by the adapter.
func Adapter() providerexec.Provider {
	return providerexec.Provider{
		Manifest: manifest(),
		// The empty Registry answers a send that did reach the executor as unsupported.
		Email: providerexec.NewRegistry(),
	}
}

func manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: string(ID), DisplayName: "Test inbox", SettingsVersion: 1, SettingsVersionsRead: []uint32{1}, BuiltIn: true,
		Description:       "Keeps every email it is sent in the app and delivers nothing outside.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY,
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): `{` + draft + `,"x-identity":["` + fromProperty + `"],"properties":{"` + fromProperty +
				`":{"type":"string","title":"From address","description":"Shown as the sender of what the Test inbox keeps; blank keeps ` + string(defaultFrom) + `.","format":"email"}}}`,
		},
	}
}

// ErrNoCapturer means a Test inbox was asked to send without a place to keep the message.
var ErrNoCapturer = errors.New("inbox: no capturer")

type sender struct {
	capturer messaging.Capturer
	from     emailaddress.Address
}

// DefaultFrom is the From of a message that names none: the sender's own, or, as nothing sent
// under a Test inbox reaches anyone, an address of the reserved .invalid zone.
func (s *sender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.from, "Test inbox"
}

var _ messaging.DefaultFromer = (*sender)(nil)

// DeliversOutside is false: nothing a Test inbox is sent leaves sphericon.
func (*sender) DeliversOutside() bool { return false }

// SendQuota reports the Test inbox's own ceiling: 200 per rolling 24 hours and none per second.
func (*sender) SendQuota(context.Context) (messaging.Quota, error) {
	perDay := PerDay
	return messaging.Quota{PerDay: &perDay}, nil
}

// Send keeps the message and confirms its delivery on acceptance.
func (s *sender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	if s.capturer == nil {
		return messaging.Receipt{}, ErrNoCapturer
	}
	unsigned := msg
	unsigned.Unsigned = true
	wire, err := messaging.BuildSignedMessage(unsigned)
	if err != nil {
		return messaging.Receipt{}, err
	}
	captured := messaging.Captured{
		Message:   msg,
		MessageID: wire.MessageID,
		Headers:   headersOf(wire.Bytes),
		Links:     linksOf(msg.HTML),
	}
	if err := s.capturer.Capture(ctx, captured); err != nil {
		return messaging.Receipt{}, fmt.Errorf("inbox: capture message: %w", messaging.Ambiguous(err))
	}
	return messaging.Receipt{MessageID: wire.MessageID, DeliveryConfirmed: true}, nil
}

// headersOf reads the header block of a serialized message, in order and with duplicates, folded
// lines joined and encoded-words (RFC 2047, a non-ASCII Subject) decoded; a value whose charset
// the decoder does not know is kept as it is.
func headersOf(wire []byte) []messaging.Header {
	r := textproto.NewReader(bufio.NewReader(bytes.NewReader(wire)))
	var dec mime.WordDecoder
	var out []messaging.Header
	for {
		line, err := r.ReadContinuedLine()
		// The blank line ends the header block; a read error can only be the end of a message
		// that has no body, which ends it too.
		if err != nil || line == "" {
			return out
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if decoded, err := dec.DecodeHeader(value); err == nil {
			value = decoded
		}
		out = append(out, messaging.Header{Name: name, Value: value})
	}
}

// linksOf is the distinct URLs of the links of an HTML part, in order of first appearance.
func linksOf(body string) []string {
	out := []string{}
	z := html.NewTokenizer(strings.NewReader(body))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := z.Token()
			if tag.Data != "a" && tag.Data != "area" {
				continue
			}
			for _, a := range tag.Attr {
				if a.Key == "href" && a.Val != "" && !slices.Contains(out, a.Val) {
					out = append(out, a.Val)
				}
			}
		}
	}
}
