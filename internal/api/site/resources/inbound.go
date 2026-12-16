package resources

import (
	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
)

// The Inbound adapter of an Integration (ADR 0254) between the contract's unions and the typed
// settings of the integrations module (inbound.Settings): an arm of each union maps to the settings
// type of its adapter, and an arm of SES's form union to the settings of its form. A provider's
// adapter is one more arm of each union and one more case here (docs/architecture/inbound-adapters.md).
//
// The external API's inbound.go is this file over its own generated types. The two packages' types
// are distinct and nothing in Go lets one function take both, so the mapping is written for each.

// secretNames is the secret settings a read names, as the arm's own enum of them: the arm's enum
// has the contract's names of the ones its adapter takes (inbound.SecretName).
func secretNames[T ~string](names []inbound.SecretName) []T {
	return lo.Map(names, func(n inbound.SecretName, _ int) T { return T(n) })
}

// inboundResource is the adapter an Integration reads its callbacks with as the contract's oneOf,
// null when it names none. A secret is read blank, as the console writes one (ADR 0206).
func inboundResource(c Converter, v *integrations.InboundView) siteapi.NilSiteInbound {
	if v == nil {
		return siteapi.NilSiteInbound{Null: true}
	}
	var sum siteapi.SiteInboundSum
	switch s := v.Settings.(type) {
	case inbound.SESSettings:
		sum = siteapi.NewSiteSesInboundSiteInboundSum(siteapi.SiteSesInbound{
			Adapter: siteapi.SiteSesInboundAdapterSes, Form: siteapi.SiteSesForm{OneOf: sesFormResource(s.Form, v)},
		})
	case inbound.PostmarkSettings:
		sum = siteapi.NewSitePostmarkInboundSiteInboundSum(siteapi.SitePostmarkInbound{
			Adapter: siteapi.SitePostmarkInboundAdapterPostmark, User: s.User,
			SecretsSet:      secretNames[siteapi.PostmarkSecret](v.SecretsSet),
			SecretsRetiring: secretNames[siteapi.PostmarkSecret](v.SecretsRetiring),
		})
	case inbound.MailgunSettings:
		sum = siteapi.NewSiteMailgunInboundSiteInboundSum(siteapi.SiteMailgunInbound{
			Adapter:         siteapi.SiteMailgunInboundAdapterMailgun,
			SecretsSet:      secretNames[siteapi.MailgunSecret](v.SecretsSet),
			SecretsRetiring: secretNames[siteapi.MailgunSecret](v.SecretsRetiring),
		})
	case inbound.TwilioSettings:
		sum = siteapi.NewSiteTwilioInboundSiteInboundSum(siteapi.SiteTwilioInbound{
			Adapter:         siteapi.SiteTwilioInboundAdapterTwilio,
			SecretsSet:      secretNames[siteapi.TwilioSecret](v.SecretsSet),
			SecretsRetiring: secretNames[siteapi.TwilioSecret](v.SecretsRetiring),
		})
	case inbound.GenericSettings:
		sum = siteapi.NewSiteGenericInboundSiteInboundSum(siteapi.SiteGenericInbound{
			Adapter: siteapi.SiteGenericInboundAdapterGeneric, Reports: c.GenericReportsToResource(s.Reports), ReceivesReplies: s.ReceivesReplies,
			SecretsSet:      secretNames[siteapi.GenericSecret](v.SecretsSet),
			SecretsRetiring: secretNames[siteapi.GenericSecret](v.SecretsRetiring),
		})
	case inbound.TelegramSettings:
		sum = siteapi.NewSiteTelegramInboundSiteInboundSum(siteapi.SiteTelegramInbound{
			Adapter: siteapi.SiteTelegramInboundAdapterTelegram,
		})
	}
	return siteapi.NewNilSiteInbound(siteapi.SiteInbound{OneOf: sum})
}

// sesFormResource is the Form SES's callbacks are read in, as the contract's oneOf.
func sesFormResource(form inbound.SESForm, v *integrations.InboundView) siteapi.SiteSesFormSum {
	var sum siteapi.SiteSesFormSum
	switch f := form.(type) {
	case inbound.SESSNSForm:
		sum = siteapi.NewSiteSesSnsFormSiteSesFormSum(siteapi.SiteSesSnsForm{Form: siteapi.SiteSesSnsFormFormSns, Topic: f.Topic})
	case inbound.SESEventPublishingForm:
		sum = siteapi.NewSiteSesEventPublishingFormSiteSesFormSum(siteapi.SiteSesEventPublishingForm{
			Form: siteapi.SiteSesEventPublishingFormFormEventPublishing, User: f.User,
			SecretsSet:      secretNames[siteapi.SesEventPublishingSecret](v.SecretsSet),
			SecretsRetiring: secretNames[siteapi.SesEventPublishingSecret](v.SecretsRetiring),
		})
	}
	return sum
}

// inboundCreateIn is the settings a create names.
func inboundCreateIn(c Inputs, in *siteapi.SiteCreateInboundInput) inbound.Settings {
	var settings inbound.Settings
	switch o := in.OneOf; o.Type {
	case siteapi.SiteCreateSesInboundInputSiteCreateInboundInputSum:
		settings = inbound.SESSettings{Form: sesFormCreateIn(o.SiteCreateSesInboundInput.Form.OneOf)}
	case siteapi.SiteCreatePostmarkInboundInputSiteCreateInboundInputSum:
		a := o.SiteCreatePostmarkInboundInput
		settings = inbound.PostmarkSettings{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	case siteapi.SiteCreateMailgunInboundInputSiteCreateInboundInputSum:
		settings = inbound.MailgunSettings{SigningKey: inbound.NewSecret(string(o.SiteCreateMailgunInboundInput.SigningKey))}
	case siteapi.SiteCreateTwilioInboundInputSiteCreateInboundInputSum:
		settings = inbound.TwilioSettings{AuthToken: inbound.NewSecret(string(o.SiteCreateTwilioInboundInput.AuthToken))}
	case siteapi.SiteCreateGenericInboundInputSiteCreateInboundInputSum:
		a := o.SiteCreateGenericInboundInput
		settings = inbound.GenericSettings{Secret: inbound.NewSecret(string(a.Secret)), Reports: c.GenericReportsIn(a.Reports), ReceivesReplies: a.ReceivesReplies.Or(false)}
	case siteapi.SiteTelegramInboundInputSiteCreateInboundInputSum:
		settings = inbound.TelegramSettings{}
	}
	return settings
}

func sesFormCreateIn(in siteapi.SiteCreateSesFormInputSum) inbound.SESForm {
	var form inbound.SESForm
	switch in.Type {
	case siteapi.SiteSesSnsFormInputSiteCreateSesFormInputSum:
		form = inbound.SESSNSForm{Topic: string(in.SiteSesSnsFormInput.Topic)}
	case siteapi.SiteCreateSesEventPublishingFormInputSiteCreateSesFormInputSum:
		a := in.SiteCreateSesEventPublishingFormInput
		form = inbound.SESEventPublishingForm{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	}
	return form
}

// inboundUpdateIn is the settings an update names: a blank secret is carried over from the saved
// settings when they are of the same adapter and form (inbound.Over).
func inboundUpdateIn(c Inputs, in *siteapi.SiteInboundInput) inbound.Settings {
	var settings inbound.Settings
	switch o := in.OneOf; o.Type {
	case siteapi.SiteSesInboundInputSiteInboundInputSum:
		settings = inbound.SESSettings{Form: sesFormUpdateIn(o.SiteSesInboundInput.Form.OneOf)}
	case siteapi.SitePostmarkInboundInputSiteInboundInputSum:
		a := o.SitePostmarkInboundInput
		settings = inbound.PostmarkSettings{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	case siteapi.SiteMailgunInboundInputSiteInboundInputSum:
		settings = inbound.MailgunSettings{SigningKey: inbound.NewSecret(string(o.SiteMailgunInboundInput.SigningKey))}
	case siteapi.SiteTwilioInboundInputSiteInboundInputSum:
		settings = inbound.TwilioSettings{AuthToken: inbound.NewSecret(string(o.SiteTwilioInboundInput.AuthToken))}
	case siteapi.SiteGenericInboundInputSiteInboundInputSum:
		a := o.SiteGenericInboundInput
		settings = inbound.GenericSettings{Secret: inbound.NewSecret(string(a.Secret)), Reports: c.GenericReportsIn(a.Reports), ReceivesReplies: a.ReceivesReplies.Or(false)}
	case siteapi.SiteTelegramInboundInputSiteInboundInputSum:
		settings = inbound.TelegramSettings{}
	}
	return settings
}

func sesFormUpdateIn(in siteapi.SiteSesFormInputSum) inbound.SESForm {
	var form inbound.SESForm
	switch in.Type {
	case siteapi.SiteSesSnsFormInputSiteSesFormInputSum:
		form = inbound.SESSNSForm{Topic: string(in.SiteSesSnsFormInput.Topic)}
	case siteapi.SiteSesEventPublishingFormInputSiteSesFormInputSum:
		a := in.SiteSesEventPublishingFormInput
		form = inbound.SESEventPublishingForm{User: string(a.User), Secret: inbound.NewSecret(string(a.Secret))}
	}
	return form
}

// inboundPtrIn is the settings a create names, nil for none.
func inboundPtrIn(c Inputs, o siteapi.OptNilSiteCreateInboundInput) inbound.Settings { //nolint:gocritic // hugeParam: goverter hands an extend the field by value
	v, ok := o.Get()
	if !ok {
		return nil
	}
	return inboundCreateIn(c, &v)
}

// inboundPatch is the settings an update names: kept when absent, cleared by null.
func inboundPatch(c Inputs, o siteapi.OptNilSiteInboundInput) patch.Field[inbound.Settings] { //nolint:gocritic // hugeParam: goverter hands an extend the field by value
	if o.IsNull() {
		return patch.Clear[inbound.Settings]()
	}
	v, ok := o.Get()
	if !ok {
		return patch.Keep[inbound.Settings]()
	}
	return patch.Set(inboundUpdateIn(c, &v))
}
