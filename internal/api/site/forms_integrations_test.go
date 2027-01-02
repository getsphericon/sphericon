package site_test

import (
	"strings"

	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeSendingRulesForm is a valid replacement of the sending rules filled from faker: one cap on SMS
// and one SMS window, open on workdays.
func fakeSendingRulesForm(faker *gofakeit.Faker) *siteapi.SiteReplaceSendingRulesInput {
	day := func(open bool) siteapi.SendingWindowDayInput {
		return siteapi.SendingWindowDayInput{Open: open, Opens: "08:00", Closes: "20:00"}
	}
	return &siteapi.SiteReplaceSendingRulesInput{
		FrequencyCaps: []siteapi.FrequencyCapInput{{
			Channel: siteapi.FrequencyCapChannelSMS, Country: siteapi.NilCountryCode{Null: true},
			MaxMessages:   siteapi.NewNilFrequencyCapMaxMessages(4 + siteapi.FrequencyCapMaxMessages(faker.Uint8()%6)),
			PeriodMinutes: siteapi.NewNilFrequencyCapPeriodMinutes(60),
		}},
		SendingWindows: []siteapi.SendingWindowInput{{
			Channel: siteapi.SendingWindowChannelSMS, Country: siteapi.NilCountryCode{Null: true},
			Days: siteapi.SendingWindowWeekInput{
				Monday: day(true), Tuesday: day(true), Wednesday: day(true), Thursday: day(true), Friday: day(true),
				Saturday: day(false), Sunday: day(false),
			},
		}},
	}
}

// windowForecastForm asks how many of an SMS Broadcast to the first version of Windowed's Segment its
// Sending window holds under schedule. Every field of it decides the answer, so none is made up.
func windowForecastForm(schedule siteapi.SiteBroadcastScheduleInput) *siteapi.SiteSendingWindowForecastInput {
	return &siteapi.SiteSendingWindowForecastInput{
		SegmentID:      eid(fixtures.SegmentWindowedAllID),
		SegmentVersion: siteapi.NewOptVersionNumber(1),
		Channel:        siteapi.BroadcastChannelSMS,
		Schedule:       siteapi.NewOptSiteBroadcastScheduleInput(schedule),
	}
}

// fakeNewSendingDomainForm is a valid form of a new Sending domain filled from faker.
func fakeNewSendingDomainForm(faker *gofakeit.Faker) *siteapi.CreateSendingDomainInput {
	return &siteapi.CreateSendingDomainInput{
		Domain:         "mail." + faker.Username() + ".example.com",
		DkimSelector:   siteapi.NewOptString(faker.Username()),
		DefaultReplyTo: siteapi.NewOptNilEmailAddress(siteapi.EmailAddress(faker.Email())),
	}
}

// fakeJoinProofForm is a verification link followed in another browser than the Sign-up browser, filled
// from faker, for token.
func fakeJoinProofForm(faker *gofakeit.Faker, token string) *siteapi.SiteVerifyEmailInput {
	return &siteapi.SiteVerifyEmailInput{
		Token:       token,
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeJoinAcceptForm is an acceptance of an Invitation that sets up the account, filled from faker.
func fakeJoinAcceptForm(faker *gofakeit.Faker) *siteapi.SiteAcceptInvitationInput {
	return &siteapi.SiteAcceptInvitationInput{
		Name:        siteapi.NewOptUserName(siteapi.UserName(faker.Name())),
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeIntegrationForm is a new email sender of the Provider on Courier's Connection, filled from faker.
// Its address is on the domain Courier holds verified.
func fakeIntegrationForm(faker *gofakeit.Faker, provider string, connectionID int64) *siteapi.SiteCreateIntegrationInput {
	return &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName(siteapi.Name(faker.Company())),
		Config: emailSenderInput(provider, eid(connectionID), strings.ToLower(faker.Username())+"@mail.courier.test"),
	}
}

// fakeIntegrationConfigForm is the settings of an email sender of the Provider on Courier's Connection,
// as an edit of the sender saves them, filled from faker.
func fakeIntegrationConfigForm(faker *gofakeit.Faker, provider string, connectionID int64) *siteapi.SiteSaveIntegrationCredentialsInput {
	return &siteapi.SiteSaveIntegrationCredentialsInput{Config: siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
			genericEmailSender(provider, eid(connectionID), strings.ToLower(faker.Username())+"@mail.courier.test")),
	}}
}

// fakeIntegrationChannelForm is a new sender with values on another Channel than email.
func fakeIntegrationChannelForm(faker *gofakeit.Faker, provider string, channel siteapi.IntegrationChannel, connectionID int64, values siteapi.SiteSenderValues) *siteapi.SiteCreateIntegrationInput {
	return &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName(siteapi.Name(faker.Company())),
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteGenericConfigInput{
			Kind: siteapi.SiteGenericConfigInputKindGeneric, ProviderID: provider, Channel: channel,
			ConnectionID: siteapi.NewOptEntityID(eid(connectionID)), Values: values,
		})},
	}
}

// fakeIntegrationAccountForm is a new account of the Provider with its first sender.
func fakeIntegrationAccountForm(faker *gofakeit.Faker, provider string, authorization siteapi.ConnectionAuthorizationInput, sender siteapi.OptFirstSenderInput) *siteapi.SiteCreateConnectionInput {
	return &siteapi.SiteCreateConnectionInput{
		Name: siteapi.Name(faker.Company()), ProviderID: provider, Authorization: authorization, Sender: sender,
	}
}
