package site_test

import (
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// adDay is a calendar day, held as midnight UTC of it.
func adDay(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// fakeAdSpendEntryForm is a valid form of an entry of ad spend by hand, filled from faker: three days of March
// 2026 in US dollars, of a campaign without an id.
func fakeAdSpendEntryForm(faker *gofakeit.Faker) *siteapi.SiteAdSpendEntryInput {
	return &siteapi.SiteAdSpendEntryInput{
		CampaignName: siteapi.AdCampaignName(faker.ProductName()),
		FirstDay:     adDay(2026, time.March, 1),
		LastDay:      adDay(2026, time.March, 3),
		Currency:     "USD",
		Spend:        "100",
	}
}

// fakeAdAudienceForm is a valid form of an Ad audience of the Segment version in the Connection.
func fakeAdAudienceForm(connection siteapi.EntityID, version siteapi.VersionNumber) *siteapi.SiteTurnOnAdAudienceInput {
	return &siteapi.SiteTurnOnAdAudienceInput{ConnectionID: connection, SegmentVersion: version, StatementAccepted: true}
}

// adSpendFile is a file of ad spend with its header first.
func adSpendFile(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

// adSpendPreviewParams reads a file of the plain formats: 2026-03-01 and 1234.56.
func adSpendPreviewParams(workspace siteapi.EntityID) siteapi.SiteAdSpendPreviewFileParams {
	return siteapi.SiteAdSpendPreviewFileParams{
		WorkspaceID: workspace, DateFormat: siteapi.ContactImportDateFormatYyyyMinusMmMinusDd,
		DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint,
	}
}

// adSpendLoadParams keeps a file of the plain formats: 2026-03-01 and 1234.56.
func adSpendLoadParams(workspace siteapi.EntityID) siteapi.SiteAdSpendLoadFileParams {
	return siteapi.SiteAdSpendLoadFileParams(adSpendPreviewParams(workspace))
}

// fakeUndoAdSpendLoadForm confirms how many rows the undo of a load deletes.
func fakeUndoAdSpendLoadForm(confirmed int32) *siteapi.SiteUndoAdSpendLoadInput {
	return &siteapi.SiteUndoAdSpendLoadInput{ConfirmedRows: confirmed}
}

func fakeTurnOnWarehouseFeedForm() *siteapi.SiteTurnOnWarehouseFeedInput {
	return &siteapi.SiteTurnOnWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval3h}
}

func fakeUpdateWarehouseFeedForm() *siteapi.SiteUpdateWarehouseFeedInput {
	return &siteapi.SiteUpdateWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval30m}
}

// feedCredentialsForm saves the credentials of a Connection of a database again, as a Member does who corrected them.
func feedCredentialsForm() *siteapi.SiteUpdateConnectionInput {
	return &siteapi.SiteUpdateConnectionInput{
		Name:          "Reports",
		Authorization: siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"password": "fixture-warehouse-password"})),
	}
}
