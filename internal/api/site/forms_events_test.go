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
