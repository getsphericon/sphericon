package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteContactsCreateRefusesATakenEmail(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Email = siteapi.NewOptString(fixtures.ContactAliceEmail)

	_, err := john.SiteContactsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refusal.Fields, "email")
}

func TestSiteContactsUpdateRefusesATakenEmail(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Email = fixtures.ContactAliceEmail

	_, err := john.SiteContactsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refusal.Fields, "email")
}
