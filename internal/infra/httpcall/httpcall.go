// Package httpcall makes the outbound HTTP call both an Automation's HTTP step (ADR 0039) and a
// Rule's HTTP Action (ADR 0054) store, an httpspec.Call. It validates a call as written, seals its
// URL, header values and secret per field for storage, opens them for the executor and renders
// the body. It holds no client and no Workspace: the owner of the call decides when to make it
// (webhook.Post). What to do after a failed attempt is decided here, for these calls and for a
// Webhook delivery alike (Policy.Decide).
package httpcall

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"golang.org/x/net/http/httpguts"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/httpcallbounds"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// Limits of a call (ADR 0039): they keep one call from exhausting the queue.
const (
	MaxURLBytes  = 2 << 10
	MaxBodyBytes = 64 << 10
)

// ErrorKind is the closed error kind of an HTTP call's body; the zero ErrorKind is none.
type ErrorKind string

// KindInvalidBody is a body that does not render to valid JSON (a template error, invalid JSON or
// an oversized body): what a dry run answers and a failed call records.
const KindInvalidBody ErrorKind = "invalid_body"

// ErrInvalidBody means the body did not render to valid JSON within the size limit.
var ErrInvalidBody = errors.New("automations: body does not render to valid JSON")

// InvalidError is a call that does not fit the rules of a call. Its text is safe to show to the
// author. Field is the field of the call it is about, as a request names it (`url`, `body`,
// `headers[0].name`, `secret`), so a caller that knows where the call stands in its request can
// name the refused field.
type InvalidError struct {
	Field  string
	Reason i18n.Text
}

func (e InvalidError) Error() string { return e.Reason.In(i18n.English) }

// Opened is a call's secrets in the clear, for the executor.
type Opened struct {
	URL     string
	Headers map[string]string
	Secret  string
}

// reservedHeaders are set by sphericon itself and cannot be overridden by a call.
// signingSecret is the contract's form of a signing secret.
var signingSecret = regexp.MustCompile(httpcallbounds.SigningSecretPattern)

var reservedHeaders = map[string]bool{
	"content-type": true, "content-length": true, "host": true,
	standardwebhooks.HeaderWebhookID: true, standardwebhooks.HeaderWebhookTimestamp: true,
	standardwebhooks.HeaderWebhookSignature: true,
}

// RenderBody renders a Liquid JSON body against bindings and checks the result is valid JSON
// within the size limit. Every value it writes is JSON-escaped (liquid.RenderJSON), so a value
// holding quotes cannot change the structure.
func RenderBody(body string, bindings map[string]any) (string, error) {
	out, err := liquid.RenderJSON(body, bindings)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidBody, err)
	}
	if len(out) > MaxBodyBytes {
		return "", fmt.Errorf("%w: over %d bytes", ErrInvalidBody, MaxBodyBytes)
	}
	if !json.Valid([]byte(out)) {
		return "", fmt.Errorf("%w", ErrInvalidBody)
	}
	return out, nil
}

// BodyDetail is the reason of a RenderBody error, without its prefix.
func BodyDetail(err error) string {
	return strings.TrimPrefix(err.Error(), ErrInvalidBody.Error()+": ")
}

// Open decrypts a stored call's URL, header values and secret.
func Open(c *secrets.Cipher, s httpspec.Call) (Opened, error) {
	var out Opened
	u, err := open(c, s.URL)
	if err != nil {
		return out, err
	}
	out.URL = u
	out.Headers = make(map[string]string, len(s.Headers))
	for _, h := range s.Headers {
		if out.Headers[h.Name], err = open(c, h.Value); err != nil {
			return out, err
		}
	}
	out.Secret, err = open(c, s.Secret)
	return out, err
}

// Rewrap is a stored call with its sealed URL, signing secret and header values rewrapped under
// the primary key of c (secrets.Cipher.Rewrap), and whether any was under an older key. The call
// given is left as it is.
func Rewrap(c *secrets.Cipher, call httpspec.Call) (httpspec.Call, bool, error) {
	out := call
	out.Headers = slices.Clone(call.Headers)
	fields := make([]*string, 0, 2+len(out.Headers))
	fields = append(fields, &out.URL, &out.Secret)
	for j := range out.Headers {
		fields = append(fields, &out.Headers[j].Value)
	}
	var changed bool
	for _, f := range fields {
		if *f == "" {
			continue
		}
		next, did, err := c.Rewrap(*f)
		if err != nil {
			return call, false, err
		}
		if did {
			*f, changed = next, true
		}
	}
	return out, changed, nil
}

func open(c *secrets.Cipher, sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	b, err := c.Decrypt(sealed)
	return string(b), err
}

func seal(c *secrets.Cipher, plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	return c.Encrypt([]byte(plain))
}

// ValidURL reports whether raw is an absolute http(s) URL, the one a call may go to. The network's
// own defenses (no private address) are the sender's, at the call.
func ValidURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// sameOrigin reports whether two URLs of calls name one destination: the scheme, the host and the
// port, a port left out being the scheme's own.
func sameOrigin(a, b string) bool {
	return originOf(a) == originOf(b)
}

// originOf is the scheme, host and port of a URL ValidURL takes.
func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return u.Scheme + "://" + net.JoinHostPort(strings.ToLower(strings.TrimSuffix(u.Hostname(), ".")), port)
}

// movedFrom reports whether the URL next has another origin than the stored, sealed URL of the call it
// replaces; a new call replaces none.
func movedFrom(c *secrets.Cipher, stored, next string) (bool, error) {
	if stored == "" {
		return false, nil
	}
	was, err := open(c, stored)
	if err != nil {
		return false, err
	}
	return !sameOrigin(was, next), nil
}

// Seal validates a call being saved and returns its stored form: URL, header values and secret
// encrypted per field. What the author did not resend (an empty URL, header value or secret) is
// copied, as stored ciphertext, from prev, the stored call it replaces (the zero Call for a new
// one). Header values and a secret are kept only for the destination they were entered for: a URL
// with another scheme, host or port than prev's asks for them again. what names the call in the errors ("http step", "http action"); a refusal is an InvalidError.
func Seal(c *secrets.Cipher, in, prev httpspec.Call, what i18n.ID) (httpspec.Call, error) {
	invalid := func(field string, id i18n.ID, args map[string]any) error {
		return InvalidError{Field: field, Reason: i18n.Msg(id, lo.Assign(args, map[string]any{"What": i18n.Msg(what, nil)}))}
	}
	out := httpspec.Call{Body: in.Body, URL: prev.URL, Secret: prev.Secret}
	// A URL and a header name are taken as typed: trimmed here, and a blank URL is one not resent.
	in.URL = strings.TrimSpace(in.URL)
	var err error
	// moved is a URL that sends the call somewhere else than prev did.
	moved := false
	if in.URL != "" {
		if len(in.URL) > MaxURLBytes {
			return out, invalid("url", i18n.ReasonsHttpUrlTooLong, map[string]any{"Count": MaxURLBytes})
		}
		if !ValidURL(in.URL) {
			return out, invalid("url", i18n.ReasonsHttpUrlScheme, nil)
		}
		if out.URL, err = seal(c, in.URL); err != nil {
			return out, err
		}
		if moved, err = movedFrom(c, prev.URL, in.URL); err != nil {
			return out, err
		}
	}
	if out.URL == "" {
		return out, invalid("url", i18n.ReasonsHttpNeedsUrl, nil)
	}
	if len(in.Body) > MaxBodyBytes {
		return out, invalid("body", i18n.ReasonsHttpBodyTooLong, map[string]any{"Count": MaxBodyBytes})
	}
	if _, err := RenderBody(in.Body, nil); err != nil {
		return out, invalid("body", i18n.ReasonsHttpBodyInvalid, map[string]any{"Detail": BodyDetail(err)})
	}
	if len(in.Headers) > httpcallbounds.HeadersMaxItems {
		return out, invalid("headers", i18n.ReasonsHttpMaxHeaders, map[string]any{"Count": httpcallbounds.HeadersMaxItems})
	}
	kept := map[string]string{}
	for _, h := range prev.Headers {
		kept[strings.ToLower(h.Name)] = h.Value
	}
	if moved {
		out.Secret = ""
	}
	names := map[string]bool{}
	for i, h := range in.Headers {
		h.Name = strings.TrimSpace(h.Name)
		key := strings.ToLower(h.Name)
		if !httpguts.ValidHeaderFieldName(h.Name) || reservedHeaders[key] || names[key] {
			return out, invalid(fmt.Sprintf("headers[%d].name", i), i18n.ReasonsHttpHeaderNotAllowed, map[string]any{"Name": h.Name})
		}
		names[key] = true
		value := kept[key]
		if moved && h.Value == "" && value != "" {
			return out, invalid(fmt.Sprintf("headers[%d].value", i), i18n.ReasonsHttpHeaderValueAgain, map[string]any{"Name": h.Name})
		}
		if h.Value != "" {
			if value, err = seal(c, h.Value); err != nil {
				return out, err
			}
		}
		if value == "" {
			return out, invalid(fmt.Sprintf("headers[%d].value", i), i18n.ReasonsHttpHeaderNeedsValue, map[string]any{"Name": h.Name})
		}
		out.Headers = append(out.Headers, httpspec.Header{Name: h.Name, Value: value})
	}
	switch {
	case moved && prev.Secret != "" && in.Secret == "" && !in.ClearSecret:
		return out, invalid("secret", i18n.ReasonsHttpSecretAgain, nil)
	case in.ClearSecret:
		out.Secret = ""
	case in.Secret != "":
		// The secret signs every call (internal/infra/webhook): one the library cannot sign with is
		// refused here rather than at each send.
		if !signingSecret.MatchString(in.Secret) {
			return out, invalid("secret", i18n.ReasonsHttpSecretFormat, nil)
		}
		if out.Secret, err = seal(c, in.Secret); err != nil {
			return out, err
		}
	}
	return out, nil
}
