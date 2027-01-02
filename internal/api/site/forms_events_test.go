package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeNewTopicForm is a valid form of a new Topic filled from faker.
func fakeNewTopicForm(faker *gofakeit.Faker) *siteapi.SiteCreateTopicInput {
	return &siteapi.SiteCreateTopicInput{Name: siteapi.Name(faker.ProductName())}
}

// fakeTopicForm is a valid form of a Topic filled from faker.
func fakeTopicForm(faker *gofakeit.Faker) *siteapi.SiteUpdateTopicInput {
	return &siteapi.SiteUpdateTopicInput{Name: siteapi.Name(faker.ProductName())}
}

// fakeNewEventSourceForm is a valid form of a new Event source input filled from faker.
func fakeNewEventSourceForm(faker *gofakeit.Faker) *siteapi.SiteCreateEventSourceInput {
	return &siteapi.SiteCreateEventSourceInput{Name: siteapi.EventSourceInputLabel(faker.AppName())}
}

// fakeEventSourceForm is a valid form of an Event source input filled from faker: a claim.
func fakeEventSourceForm(faker *gofakeit.Faker) *siteapi.SiteUpdateEventSourceInput {
	return &siteapi.SiteUpdateEventSourceInput{Name: siteapi.EventSourceInputLabel(faker.AppName())}
}

// ruleTrigger is a Rule's Trigger event of the customer's own action.
func ruleTrigger(action string) siteapi.RuleTriggerEventInput {
	return siteapi.RuleTriggerEventInput{Selection: siteapi.RuleEventSelectionInput{
		OneOf: siteapi.NewCustomerEventSelectionInputRuleEventSelectionInputSum(siteapi.CustomerEventSelectionInput{
			Kind: siteapi.CustomerEventSelectionInputKindCustomer, Action: action,
		}),
	}}
}

// fakeNewRuleForm is a valid form of a new Rule filled from faker: one Trigger event of the customer's own,
// no Condition and one Tag to apply.
func fakeNewRuleForm(faker *gofakeit.Faker) *siteapi.SiteCreateRuleInput {
	return &siteapi.SiteCreateRuleInput{
		Name:          siteapi.NewOptName(siteapi.Name(faker.ProductName())),
		TriggerEvents: []siteapi.RuleTriggerEventInput{ruleTrigger(faker.Word())},
		Actions:       []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, faker.Word())},
	}
}

// fakeRuleForm is a valid form of a Rule filled from faker, every field as the frontend sends it: one Trigger
// event of the customer's own, no Condition and one Tag to apply.
func fakeRuleForm(faker *gofakeit.Faker) *siteapi.SiteUpdateRuleInput {
	return &siteapi.SiteUpdateRuleInput{
		Name:          siteapi.Name(faker.ProductName()),
		TriggerEvents: []siteapi.RuleTriggerEventInput{ruleTrigger(faker.Word())},
		Condition: siteapi.RuleConditionInput{
			Kind: siteapi.RuleConditionInputKindGroup, Combinator: siteapi.ConditionCombinatorAnd, Entries: []siteapi.RuleConditionNodeInput{},
		},
		Actions: []siteapi.SiteRuleActionEdit{actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, faker.Word()))},
	}
}

// fakeTopicSubscriptionForm subscribes the topic of closed tickets, which asks for a queue.
func fakeTopicSubscriptionForm(faker *gofakeit.Faker) *siteapi.SiteTopicSubscriptionChange {
	return &siteapi.SiteTopicSubscriptionChange{
		Active: true, Parameters: siteapi.TopicParameters{"queue": faker.RandomString([]string{"general", "priority"})},
	}
}

func fakeReceptionForm(faker *gofakeit.Faker) *siteapi.SiteReceptionInput {
	return &siteapi.SiteReceptionInput{
		Values: siteapi.ConnectionSettings{}, Secrets: testhelper.SiteSecrets(map[string]string{"secret": faker.LetterN(16)}),
		ConsentQuestions: siteapi.ConsentQuestionSelection{},
	}
}

func fakeTopicDeskForm(faker *gofakeit.Faker) *siteapi.SiteUpdateConnectionInput {
	return &siteapi.SiteUpdateConnectionInput{Name: siteapi.Name(faker.ProductName())}
}
