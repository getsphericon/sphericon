package site_test

import (
	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeNewAutomationForm is a valid form of a new Automation filled from faker: an email, then an hour's
// wait, started by a plain Event.
func fakeNewAutomationForm(faker *gofakeit.Faker) *siteapi.CreateAutomationInput {
	return &siteapi.CreateAutomationInput{
		Name:       siteapi.Name(faker.ProductName()),
		PublicName: siteapi.NewOptName(siteapi.Name(faker.ProductName())),
		Trigger:    testhelper.SiteTrigger("signup"),
		Steps:      testhelper.SitePathEdit(fakeAutomationEmailStep(faker), siteapi.WaitStepInput{Seconds: 3600}),
	}
}

// fakeAutomationForm is a valid form of an edited Automation filled from faker: another Trigger and one
// wait. What a form leaves out, the Automation keeps.
func fakeAutomationForm(faker *gofakeit.Faker) *siteapi.SiteUpdateAutomationInput {
	return &siteapi.SiteUpdateAutomationInput{
		Name:       siteapi.NewOptName(siteapi.Name(faker.ProductName())),
		PublicName: siteapi.NewOptNilName(siteapi.Name(faker.ProductName())),
		Trigger:    siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("trial_started")),
		Steps:      testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}),
	}
}

// fakeAutomationEmailStep is a new email step of one paragraph filled from faker, with no style and no
// Integration of its own.
func fakeAutomationEmailStep(faker *gofakeit.Faker) siteapi.EmailStepInput {
	return siteapi.EmailStepInput{
		Subject: faker.ProductName(),
		Doc:     siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock](faker.ProductName())),
	}
}

// fakeAutomationHTTPStep is a new HTTP step filled from faker.
func fakeAutomationHTTPStep(faker *gofakeit.Faker) siteapi.HTTPStepInput {
	return siteapi.HTTPStepInput{
		Name: siteapi.StepName(faker.Word()),
		Body: `{"text":"{{ first_name }}"}`,
		URL:  siteapi.NewOptString("https://hooks.example.com/" + faker.Word()),
	}
}

// automationIDs are the ids of listed Automations, in their order.
func automationIDs(items []siteapi.SiteAutomationResource) []siteapi.EntityID {
	return lo.Map(items, func(a siteapi.SiteAutomationResource, _ int) siteapi.EntityID { return a.ID })
}

// fakeAutomationBrandKitForm is a valid form of a Brand kit with no logo, website or footer of its own.
func fakeAutomationBrandKitForm() *siteapi.SiteSaveBrandKitInput {
	return &siteapi.SiteSaveBrandKitInput{
		AccentColor: "#1a73e8", TextColor: "#202124", BackgroundColor: "#ffffff", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
		Footer: []siteapi.EmailBlock{},
	}
}

// automationSetFieldStep is a new Set field step that writes value to the Custom field key.
func automationSetFieldStep(key string, value siteapi.SetFieldStepValueInputSum) siteapi.SetFieldStepInput {
	return siteapi.SetFieldStepInput{
		Type: siteapi.SetFieldStepInputTypeSetField, Field: key,
		Value: siteapi.SetFieldStepValueInput{OneOf: value},
	}
}

// automationPropertyOf is the value a Set field step copies from the property key of subject.
func automationPropertyOf(subject siteapi.StepPropertySourceInputSum, key string) siteapi.SetFieldStepValueInputSum {
	return siteapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(siteapi.SetFieldStepPropertyInput{
		Kind: siteapi.SetFieldStepPropertyInputKindProperty, Key: key, Subject: siteapi.StepPropertySourceInput{OneOf: subject},
	})
}
