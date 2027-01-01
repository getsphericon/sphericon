package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// fakeCustomerImportForm is a valid form of an import of every customer of a store, with a sync mode from faker.
func fakeCustomerImportForm(faker *gofakeit.Faker) *siteapi.SetStreamImportInput {
	return &siteapi.SetStreamImportInput{
		SyncMode:   faker.RandomString([]string{"all", "manual"}),
		Mode:       siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll),
		Parameters: siteapi.ImportStreamParameters{},
	}
}

// fakeDirectoryImportForm is a valid form of an import of everyone of a directory, whose group is from faker.
func fakeDirectoryImportForm(faker *gofakeit.Faker) *siteapi.SetStreamImportInput {
	return &siteapi.SetStreamImportInput{
		SyncMode:   "backfill",
		Mode:       siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll),
		Parameters: siteapi.ImportStreamParameters{"group": faker.RandomString([]string{"members", "guests"})},
	}
}

// fakeCustomerPageForm is a valid form of the preview of a store's customers.
func fakeCustomerPageForm() *siteapi.CustomerImportPageInput {
	return &siteapi.CustomerImportPageInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}}
}
