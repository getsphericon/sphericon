package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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
