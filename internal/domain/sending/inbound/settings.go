package inbound

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// Settings are an Integration's settings for the Inbound adapter that reads its callbacks: one
// struct per adapter, each declaring only what its adapter takes (the contract's union has an arm of
// the same shape). A write builds one from the contract's arm, carrying a secret as it was typed;
// the stored settings are the same type, decoded strictly (a field the type does not have is an
// error; Decode). An adapter is given its own type (Adapter). A type switch over them that misses
// one fails the lint (gochecksumtype).
//
//sumtype:decl
type Settings interface {
	// Adapter is the adapter that reads with these settings.
	Adapter() inboundadapter.Adapter
	// FormName is the Form the settings are of, for the adapter that reads more than one (SES);
	// false for every other.
	FormName() (inboundadapter.Form, bool)
	// Issues are what is wrong with the settings of a write that the contract's schema cannot see,
	// once the stored secrets are carried over (Over).
	Issues() []Issue
	// mapSecrets is the settings with each of their secrets replaced by f of its name and value:
	// the one place a type names its secrets, which Over, Retired, Redacted and SecretsOf read.
	mapSecrets(f func(SecretName, Secret) Secret) Settings
}

// SecretName names a secret setting as the contract does.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type SecretName string

const (
	// SecretNameSecret is the `secret` of a basic auth, Standard Webhooks or Telegram setting.
	SecretNameSecret SecretName = "secret"
	// SecretNameSigningKey is Mailgun's `signingKey`.
	SecretNameSigningKey SecretName = "signingKey"
	// SecretNameAuthToken is Twilio's `authToken`.
	SecretNameAuthToken SecretName = "authToken"
)

// NamedSecret is a secret setting with its name.
type NamedSecret struct {
	Name   SecretName
	Secret Secret
}

// SecretsOf are the secrets of the settings, in the order they declare them.
func SecretsOf(s Settings) []NamedSecret {
	var secrets []NamedSecret
	s.mapSecrets(func(name SecretName, secret Secret) Secret {
		secrets = append(secrets, NamedSecret{Name: name, Secret: secret})
		return secret
	})
	return secrets
}

// sameShape reports whether two settings are of one adapter and, for SES, of one Form: no secret
// of one is valid for another.
func sameShape(a, b Settings) bool {
	formA, hasA := a.FormName()
	formB, hasB := b.FormName()
	return a.Adapter() == b.Adapter() && hasA == hasB && formA == formB
}

// Over carries the stored secrets over to the settings of a write: a blank secret keeps the stored
// one, a new one rotates it (Secret.Over). Settings of another adapter or Form (or none stored) carry
// nothing, since no secret of one is valid for another.
func Over(s, stored Settings) Settings {
	if stored == nil || !sameShape(s, stored) {
		return s
	}
	prev := SecretsOf(stored)
	return s.mapSecrets(func(name SecretName, secret Secret) Secret {
		i := slices.IndexFunc(prev, func(p NamedSecret) bool { return p.Name == name })
		return secret.Over(prev[i].Secret)
	})
}

// Retired is the settings with the retiring value of every rotating secret dropped.
func Retired(s Settings) Settings {
	return s.mapSecrets(func(_ SecretName, secret Secret) Secret { return secret.Retired() })
}

// Redacted is the settings without their secrets, for the readers of an Integration.
func Redacted(s Settings) Settings {
	return s.mapSecrets(func(SecretName, Secret) Secret { return Secret{} })
}

// Secret is a secret setting, which rotates: a new value is accepted beside the one it replaces, the
// retiring one, until that is retired, so the provider can be given the new value without a gap.
type Secret struct {
	Current  string `json:"current,omitempty"`
	Retiring string `json:"retiring,omitempty"`
}

// NewSecret is a secret with no retiring value.
func NewSecret(current string) Secret { return Secret{Current: current} }

// Set reports whether the secret has a value.
func (s Secret) Set() bool { return s.Current != "" }

// Rotating reports whether a retiring value is still accepted beside the current one.
func (s Secret) Rotating() bool { return s.Retiring != "" }

// Accepted are the values a request may be verified with today: the current one first, then the
// retiring one.
func (s Secret) Accepted() []string {
	return slices.DeleteFunc([]string{s.Current, s.Retiring}, func(v string) bool { return v == "" })
}

// Over is the secret a write leaves, given the stored one: blank keeps the stored secret, the stored
// value again changes nothing, and a new value is the current one with the stored current one
// retiring.
func (s Secret) Over(stored Secret) Secret {
	switch {
	case s.Current == "":
		return stored
	case stored.Current == "" || stored.Current == s.Current:
		return Secret{Current: s.Current, Retiring: stored.Retiring}
	}
	return Secret{Current: s.Current, Retiring: stored.Current}
}

// Retired is the secret without its retiring value.
func (s Secret) Retired() Secret { return Secret{Current: s.Current} }

// Issue is what is wrong with one setting of a write.
type Issue struct {
	// Field is the setting's name in the contract.
	Field string
	Kind  IssueKind
	// Detail is the setting's own words for IssueInvalid.
	Detail string
}

// IssueKind is the way a setting is wrong.
type IssueKind string

const (
	// IssueRequired: the setting is required and is missing.
	IssueRequired IssueKind = "required"
	// IssueInvalid: the setting is set, and is not a value it takes.
	IssueInvalid IssueKind = "invalid"
)

func requiredSecret(field string, s Secret) []Issue {
	if s.Set() {
		return nil
	}
	return []Issue{{Field: field, Kind: IssueRequired}}
}

// SESSettings are the settings of the Amazon SES adapter: those of the Form its events are read in.
type SESSettings struct {
	Form SESForm
}

// SESForm is the settings of one Form of SES's callbacks. A type switch over it that misses one
// fails the lint (gochecksumtype).
//
//sumtype:decl
type SESForm interface {
	// formName is the Form these are the settings of.
	formName() inboundadapter.Form
	issues() []Issue
	mapSecrets(f func(SecretName, Secret) Secret) SESForm
}

// SESSNSForm are the settings of SES's SNS form: the one topic the notifications come from. A valid
// signature proves AWS sent a notification, not whose topic it came from.
type SESSNSForm struct {
	// Topic is the ARN of the SNS topic, in the form the contract checks (SnsTopicArn).
	Topic string `json:"topic"`
}

// SESEventPublishingForm are the settings of SES's event-publishing form: the HTTP basic auth the
// sender posts with.
type SESEventPublishingForm struct {
	User   string `json:"user"`
	Secret Secret `json:"secret"`
}

func (SESSNSForm) formName() inboundadapter.Form             { return inboundadapter.SNS }
func (SESEventPublishingForm) formName() inboundadapter.Form { return inboundadapter.EventPublishing }
func (SESSNSForm) issues() []Issue                           { return nil }
func (s SESEventPublishingForm) issues() []Issue {
	return requiredSecret(validation.Nested(fieldname.Form, fieldname.Secret), s.Secret)
}
func (s SESSNSForm) mapSecrets(func(SecretName, Secret) Secret) SESForm { return s }
func (s SESEventPublishingForm) mapSecrets(f func(SecretName, Secret) Secret) SESForm {
	s.Secret = f(SecretNameSecret, s.Secret)
	return s
}

func (SESSettings) Adapter() inboundadapter.Adapter { return inboundadapter.SES }
func (s SESSettings) FormName() (inboundadapter.Form, bool) {
	return s.Form.formName(), true
}
func (s SESSettings) Issues() []Issue { return s.Form.issues() }
func (s SESSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.Form = s.Form.mapSecrets(f)
	return s
}

// MarshalJSON stores the settings of the Form alone: the Form itself is a column of the Integration.
func (s SESSettings) MarshalJSON() ([]byte, error) { return json.Marshal(s.Form) }

// PostmarkSettings are the settings of the Postmark adapter: the basic auth its webhook URL carries.
type PostmarkSettings struct {
	User   string `json:"user"`
	Secret Secret `json:"secret"`
}

func (PostmarkSettings) Adapter() inboundadapter.Adapter { return inboundadapter.Postmark }
func (PostmarkSettings) FormName() (inboundadapter.Form, bool) {
	return "", false
}
func (s PostmarkSettings) Issues() []Issue { return requiredSecret(fieldname.Secret, s.Secret) }
func (s PostmarkSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.Secret = f(SecretNameSecret, s.Secret)
	return s
}

// MailgunSettings are the settings of the Mailgun adapter: the account's webhook signing key.
type MailgunSettings struct {
	SigningKey Secret `json:"signingKey"`
}

func (MailgunSettings) Adapter() inboundadapter.Adapter { return inboundadapter.Mailgun }
func (MailgunSettings) FormName() (inboundadapter.Form, bool) {
	return "", false
}
func (s MailgunSettings) Issues() []Issue { return requiredSecret(fieldname.SigningKey, s.SigningKey) }
func (s MailgunSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.SigningKey = f(SecretNameSigningKey, s.SigningKey)
	return s
}

// TwilioSettings are the settings of the Twilio adapter: the Auth Token Twilio signs its callbacks
// with.
type TwilioSettings struct {
	AuthToken Secret `json:"authToken"`
}

func (TwilioSettings) Adapter() inboundadapter.Adapter { return inboundadapter.Twilio }
func (TwilioSettings) FormName() (inboundadapter.Form, bool) {
	return "", false
}
func (s TwilioSettings) Issues() []Issue { return requiredSecret(fieldname.AuthToken, s.AuthToken) }
func (s TwilioSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.AuthToken = f(SecretNameAuthToken, s.AuthToken)
	return s
}

// TelegramSettings are the settings of the Telegram adapter: the webhook's secret token, which the
// app generates and registers with the bot, so no write names it (a write that names the adapter
// leaves it blank, which Over keeps as stored).
type TelegramSettings struct {
	Secret Secret `json:"secret"`
}

func (TelegramSettings) Adapter() inboundadapter.Adapter { return inboundadapter.Telegram }
func (TelegramSettings) FormName() (inboundadapter.Form, bool) {
	return "", false
}
func (TelegramSettings) Issues() []Issue { return nil }
func (s TelegramSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.Secret = f(SecretNameSecret, s.Secret)
	return s
}

// Report is a kind of Delivery notice a sender declares it sends, besides the ones every sender
// sends (bounces, delays and drops).
type Report string

const (
	ReportComplaint Report = "complaint"
	ReportDelivery  Report = "delivery"
)

// GenericSettings are the settings of the generic adapter: the Standard Webhooks secret the sender
// signs with, the kinds of notice it declares it reports (ADR 0232), and whether it forwards SMS replies.
type GenericSettings struct {
	Secret          Secret   `json:"secret"`
	Reports         []Report `json:"reports"`
	ReceivesReplies bool     `json:"receives_replies,omitempty"`
}

func (GenericSettings) Adapter() inboundadapter.Adapter { return inboundadapter.Generic }
func (GenericSettings) FormName() (inboundadapter.Form, bool) {
	return "", false
}

// Issues are what the contract's schema cannot read: the secret is required once the stored one is
// carried over and every value accepted is one the Standard Webhooks library takes, and a kind of
// notice is declared once (the schema's enum refuses an unknown kind).
func (s GenericSettings) Issues() []Issue {
	issues := requiredSecret(fieldname.Secret, s.Secret)
	for _, secret := range s.Secret.Accepted() {
		if _, err := standardwebhooks.NewWebhook(secret); err != nil {
			issues = append(issues, Issue{Field: fieldname.Secret, Kind: IssueInvalid, Detail: "is not a whsec_ signing secret"})
			break
		}
	}
	if len(slices.Compact(slices.Sorted(slices.Values(s.Reports)))) != len(s.Reports) {
		issues = append(issues, Issue{Field: fieldname.Reports, Kind: IssueInvalid, Detail: "names a kind of notice twice"})
	}
	return issues
}

func (s GenericSettings) mapSecrets(f func(SecretName, Secret) Secret) Settings {
	s.Secret = f(SecretNameSecret, s.Secret)
	return s
}

// decodeStrict reads stored settings, refusing a field the type does not have.
func decodeStrict[S Settings](raw []byte) (Settings, error) {
	var s S
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, err
	}
	return s, nil
}

// Decode reads the stored settings of an adapter (and, for SES, its Form), strictly: a field its
// settings do not have is an error.
func Decode(adapter inboundadapter.Adapter, form *inboundadapter.Form, raw []byte) (Settings, error) {
	switch adapter {
	case inboundadapter.SES:
		return decodeSES(form, raw)
	case inboundadapter.Postmark:
		return decodeStrict[PostmarkSettings](raw)
	case inboundadapter.Mailgun:
		return decodeStrict[MailgunSettings](raw)
	case inboundadapter.Telegram:
		return decodeStrict[TelegramSettings](raw)
	case inboundadapter.Twilio:
		return decodeStrict[TwilioSettings](raw)
	case inboundadapter.Generic:
		return decodeStrict[GenericSettings](raw)
	}
	return nil, fmt.Errorf("inbound: the adapter %q is not built", adapter)
}

func decodeSES(form *inboundadapter.Form, raw []byte) (Settings, error) {
	if form == nil {
		return nil, errors.New("inbound: an SES Integration stores no Form")
	}
	switch *form {
	case inboundadapter.SNS:
		return decodeSESForm[SESSNSForm](raw)
	case inboundadapter.EventPublishing:
		return decodeSESForm[SESEventPublishingForm](raw)
	}
	return nil, fmt.Errorf("inbound: the SES form %q is not built", *form)
}

func decodeSESForm[F SESForm](raw []byte) (Settings, error) {
	var f F
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	return SESSettings{Form: f}, nil
}
