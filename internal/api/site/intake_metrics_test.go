package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// A Contact a Member creates, edits and erases in the frontend is counted under the manual origin.

func manualContactWrites(op string) map[string]string {
	return map[string]string{"op": op, "origin": "manual"}
}

func TestSiteContactsCreateIsCountedUnderTheManualOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))

	_, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	counted := metricstest.ScrapeMetrics(t).Value(t, "contacts_writes_total", manualContactWrites("created"))
	assert.InDelta(t, 1, counted, 0)
}

func TestSiteContactsUpdateIsCountedUnderTheManualOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
	form := fakeContactForm(gofakeit.New(1))

	_, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	counted := metricstest.ScrapeMetrics(t).Value(t, "contacts_writes_total", manualContactWrites("updated"))
	assert.InDelta(t, 1, counted, 0)
}

func TestSiteContactsDeleteIsCountedUnderTheManualOriginAlone(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactErasableID)}

	err := olga.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	value := metricstest.ScrapeMetrics(t).Reader(t)
	manual := value("contacts_writes_total", manualContactWrites("erased"))
	assert.InDelta(t, 1, manual, 0)
	api := value("contacts_writes_total", map[string]string{"op": "erased", "origin": "api"})
	assert.Zero(t, api)
}
