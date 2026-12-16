package resources

import (
	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
)

// The Inbound adapter of an Integration (ADR 0254) between the contract's unions and the typed
// settings of the integrations module (inbound.Settings): an arm of each union maps to the settings
// type of its adapter, and an arm of SES's form union to the settings of its form. A provider's
// adapter is one more arm of each union and one more case here (docs/architecture/inbound-adapters.md).
//
// The Site API's inbound.go is this file over its own generated types. The two packages' types
// are distinct and nothing in Go lets one function take both, so the mapping is written for each.

// secretNames is the secret settings a read names, as the arm's own enum of them: the arm's enum
// has the contract's names of the ones its adapter takes (inbound.SecretName).
func secretNames[T ~string](names []inbound.SecretName) []T {
	return lo.Map(names, func(n inbound.SecretName, _ int) T { return T(n) })
}

// inboundResource is the adapter an Integration reads its callbacks with as the contract's oneOf,
// null when it names none. A secret is never read.
func inboundResource(c Converter, v *integrations.InboundView) externalapi.NilInboundResource {
	if v == nil {
		return externalapi.NilInboundResource{Null: true}
	}
	var sum externalapi.InboundResourceSum
	switch s := v.Settings.(type) {
	case inbound.SESSettings:
		sum = externalapi.NewSesInboundResourceInboundResourceSum(externalapi.SesInboundResource{
			Adapter: externalapi.SesInboundResourceAdapterSes, Form: externalapi.SesFormResource{OneOf: sesFormResource(s.Form, v)},
		})
	case inbound.PostmarkSettings:
		sum = externalapi.NewPostmarkInboundResourceInboundResourceSum(externalapi.PostmarkInboundResource{
			Adapter: externalapi.PostmarkInboundResourceAdapterPostmark, User: s.User,
			SecretsSet:      secretNames[externalapi.PostmarkSecret](v.SecretsSet),
			SecretsRetiring: secretNames[externalapi.PostmarkSecret](v.SecretsRetiring),
		})
	case inbound.MailgunSettings:
		sum = externalapi.NewMailgunInboundResourceInboundResourceSum(externalapi.MailgunInboundResource{
			Adapter:         externalapi.MailgunInboundResourceAdapterMailgun,
			SecretsSet:      secretNames[externalapi.MailgunSecret](v.SecretsSet),
			SecretsRetiring: secretNames[externalapi.MailgunSecret](v.SecretsRetiring),
		})
	case inbound.TwilioSettings:
		sum = externalapi.NewTwilioInboundResourceInboundResourceSum(externalapi.TwilioInboundResource{
			Adapter:         externalapi.TwilioInboundResourceAdapterTwilio,
			SecretsSet:      secretNames[externalapi.TwilioSecret](v.SecretsSet),
			SecretsRetiring: secretNames[externalapi.TwilioSecret](v.SecretsRetiring),
		})
	case inbound.GenericSettings:
		sum = externalapi.NewGenericInboundResourceInboundResourceSum(externalapi.GenericInboundResource{
			Adapter: externalapi.GenericInboundResourceAdapterGeneric, Reports: c.GenericReportsToResource(s.Reports), ReceivesReplies: s.ReceivesReplies,
			SecretsSet:      secretNames[externalapi.GenericSecret](v.SecretsSet),
			SecretsRetiring: secretNames[externalapi.GenericSecret](v.SecretsRetiring),
		})
	case inbound.TelegramSettings:
		sum = externalapi.NewTelegramInboundResourceInboundResourceSum(externalapi.TelegramInboundResource{
			Adapter: externalapi.TelegramInboundResourceAdapterTelegram,
		})
	}
	return externalapi.NewNilInboundResource(externalapi.InboundResource{OneOf: sum})
}

// sesFormResource is the Form SES's callbacks are read in, as the contract's oneOf.
func sesFormResource(form inbound.SESForm, v *integrations.InboundView) externalapi.SesFormResourceSum {
	var sum externalapi.SesFormResourceSum
	switch f := form.(type) {
	case inbound.SESSNSForm:
		sum = externalapi.NewSesSnsFormResourceSesFormResourceSum(externalapi.SesSnsFormResource{Form: externalapi.SesSnsFormResourceFormSns, Topic: f.Topic})
	case inbound.SESEventPublishingForm:
		sum = externalapi.NewSesEventPublishingFormResourceSesFormResourceSum(externalapi.SesEventPublishingFormResource{
			Form: externalapi.SesEventPublishingFormResourceFormEventPublishing, User: f.User,
			SecretsSet:      secretNames[externalapi.SesEventPublishingSecret](v.SecretsSet),
			SecretsRetiring: secretNames[externalapi.SesEventPublishingSecret](v.SecretsRetiring),
		})
	}
	return sum
}

// inboundCreateIn is the settings a create names.
func inboundCreateIn(c Inputs, in *externalapi.CreateInboundInput) inbound.Settings {
	var settings inbound.Settings
	switch o := in.OneOf; o.Type {
	case externalapi.CreateSesInboundInputCreateInboundInputSum:
		settings = inbound.SESSettings{Form: sesFormCreateIn(o.CreateSesInboundInput.Form.OneOf)}
	case externalapi.CreatePostmarkInboundInputCreateInboundInputSum:
		a := o.CreatePostmarkInboundInput
		settings = inbound.PostmarkSettings{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	case externalapi.CreateMailgunInboundInputCreateInboundInputSum:
		settings = inbound.MailgunSettings{SigningKey: inbound.NewSecret(string(o.CreateMailgunInboundInput.SigningKey))}
	case externalapi.CreateTwilioInboundInputCreateInboundInputSum:
		settings = inbound.TwilioSettings{AuthToken: inbound.NewSecret(string(o.CreateTwilioInboundInput.AuthToken))}
	case externalapi.CreateGenericInboundInputCreateInboundInputSum:
		a := o.CreateGenericInboundInput
		settings = inbound.GenericSettings{Secret: inbound.NewSecret(string(a.Secret)), Reports: c.GenericReportsIn(a.Reports), ReceivesReplies: a.ReceivesReplies.Or(false)}
	case externalapi.TelegramInboundInputCreateInboundInputSum:
		settings = inbound.TelegramSettings{}
	}
	return settings
}

func sesFormCreateIn(in externalapi.CreateSesFormInputSum) inbound.SESForm {
	var form inbound.SESForm
	switch in.Type {
	case externalapi.SesSnsFormInputCreateSesFormInputSum:
		form = inbound.SESSNSForm{Topic: string(in.SesSnsFormInput.Topic)}
	case externalapi.CreateSesEventPublishingFormInputCreateSesFormInputSum:
		a := in.CreateSesEventPublishingFormInput
		form = inbound.SESEventPublishingForm{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	}
	return form
}

// inboundUpdateIn is the settings an update names: a blank secret is carried over from the saved
// settings when they are of the same adapter and form (inbound.Over).
func inboundUpdateIn(c Inputs, in *externalapi.InboundInput) inbound.Settings {
	var settings inbound.Settings
	switch o := in.OneOf; o.Type {
	case externalapi.SesInboundInputInboundInputSum:
		settings = inbound.SESSettings{Form: sesFormUpdateIn(o.SesInboundInput.Form.OneOf)}
	case externalapi.PostmarkInboundInputInboundInputSum:
		a := o.PostmarkInboundInput
		settings = inbound.PostmarkSettings{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	case externalapi.MailgunInboundInputInboundInputSum:
		settings = inbound.MailgunSettings{SigningKey: inbound.NewSecret(string(o.MailgunInboundInput.SigningKey))}
	case externalapi.TwilioInboundInputInboundInputSum:
		settings = inbound.TwilioSettings{AuthToken: inbound.NewSecret(string(o.TwilioInboundInput.AuthToken))}
	case externalapi.GenericInboundInputInboundInputSum:
		a := o.GenericInboundInput
		settings = inbound.GenericSettings{Secret: inbound.NewSecret(string(a.Secret)), Reports: c.GenericReportsIn(a.Reports), ReceivesReplies: a.ReceivesReplies.Or(false)}
	case externalapi.TelegramInboundInputInboundInputSum:
		settings = inbound.TelegramSettings{}
	}
	return settings
}

func sesFormUpdateIn(in externalapi.SesFormInputSum) inbound.SESForm {
	var form inbound.SESForm
	switch in.Type {
	case externalapi.SesSnsFormInputSesFormInputSum:
		form = inbound.SESSNSForm{Topic: string(in.SesSnsFormInput.Topic)}
	case externalapi.SesEventPublishingFormInputSesFormInputSum:
		a := in.SesEventPublishingFormInput
		form = inbound.SESEventPublishingForm{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	}
	return form
}

// inboundPtrIn is the settings a create names, nil for none.
func inboundPtrIn(c Inputs, o externalapi.OptNilCreateInboundInput) inbound.Settings {
	v, ok := o.Get()
	if !ok {
		return nil
	}
	return inboundCreateIn(c, &v)
}

// inboundPatch is the settings an update names: kept when absent, cleared by null.
func inboundPatch(c Inputs, o externalapi.OptNilInboundInput) patch.Field[inbound.Settings] {
	if o.IsNull() {
		return patch.Clear[inbound.Settings]()
	}
	v, ok := o.Get()
	if !ok {
		return patch.Keep[inbound.Settings]()
	}
	return patch.Set(inboundUpdateIn(c, &v))
}
