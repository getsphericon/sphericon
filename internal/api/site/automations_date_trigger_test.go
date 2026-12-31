package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A date Trigger (ADR 0126) is stored as sent and read on the draft by its kind.
func TestSiteAutomationsCreateWithADateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	birthday := `{"kind":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}`
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Trigger = testhelper.ConditionInput[siteapi.AutomationTriggerInput](t, birthday)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &created.Draft.Value.Trigger)
	assert.JSONEq(t, birthday, stored)
}
