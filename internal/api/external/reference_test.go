package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The whole list is compared, so another Workspace's field would show.
func TestExternalCustomFieldsList(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead)

	fields, err := reader.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{})

	require.NoError(t, err)
	types := lo.SliceToMap(fields.Items, func(f externalapi.CustomFieldResource) (string, externalapi.CustomFieldType) { return f.Key, f.Type })
	assert.Equal(t, map[string]externalapi.CustomFieldType{
		"plan":              externalapi.CustomFieldTypeString,
		"signup_source":     externalapi.CustomFieldTypeString,
		"courses_completed": externalapi.CustomFieldTypeNumber,
		"is_trial":          externalapi.CustomFieldTypeBool,
		"trial_ends_at":     externalapi.CustomFieldTypeDatetime,
		"renewal_on":        externalapi.CustomFieldTypeDatetime,
	}, types)
	answered := lo.SliceToMap(fields.Items, func(f externalapi.CustomFieldResource) (externalapi.EntityID, int64) { return f.ID, int64(f.Revision) })
	plan := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
	assert.Equal(t, plan.Revision, answered[entityIDString(plan.ID)], "the id and revision an update sends back")
}

func TestExternalCustomFieldsListNeedsTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := reader.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "custom_fields:read is required")
}

// An /api token with custom_fields:write renames a Custom field, and its key stays.
func TestExternalCustomFieldsUpdateRenames(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, apitokens.ScopeCustomFieldsWrite)
	form := &externalapi.UpdateCustomFieldInput{Name: externalapi.NewOptName(externalapi.Name(gofakeit.New(1).Noun()))}
	params := externalapi.CustomFieldsUpdateParams{CustomFieldID: entityIDString(fixtures.CustomFieldAcmePlanID), IfMatch: testhelper.ETag(1)}

	renamed, err := writer.CustomFieldsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.Name.Value), renamed.Response.Name)
	assert.Equal(t, "plan", renamed.Response.Key)
	stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
	assert.Equal(t, string(form.Name.Value), stored.Name)
}

func TestExternalCustomFieldsUpdateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead)
	form := &externalapi.UpdateCustomFieldInput{Name: externalapi.NewOptName(externalapi.Name(gofakeit.New(1).Noun()))}
	params := externalapi.CustomFieldsUpdateParams{CustomFieldID: entityIDString(fixtures.CustomFieldAcmePlanID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)

	_, err := reader.CustomFieldsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	after := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
	assert.Equal(t, before.Name, after.Name)
}

// The archived domain is not listed, and no domain of another Workspace is.
func TestExternalSendingDomainsList(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	domains, err := reader.SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{})

	require.NoError(t, err)
	verified := lo.SliceToMap(domains.Items, func(d externalapi.SendingDomainResource) (string, bool) { return d.Domain, d.Verified })
	assert.Equal(t, map[string]bool{"mail.acme.com": true, "news.acme.com": false, "codebasics.dev": true, "launch.acme.com": false, "lost.acme.com": false}, verified)
}

func TestExternalSendingDomainsReadsNeedTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	for name, read := range map[string]func(context.Context) error{
		"the domains": func(ctx context.Context) error {
			_, err := reader.SendingDomainsList(ctx, externalapi.SendingDomainsListParams{})
			return err
		},
		"their rates": func(ctx context.Context) error {
			_, err := reader.SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := read(t.Context())

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		})
	}
}

func ratesByDomain(t *testing.T, res *externalapi.SendingDomainRatesList) map[string]externalapi.SendingDomainRatesResource {
	t.Helper()
	out := map[string]externalapi.SendingDomainRatesResource{}
	for i := range res.Items {
		out[res.Items[i].Domain] = res.Items[i]
	}
	return out
}

// The rates are the (numerator, denominator, rate) triple of ADR 0011: complaints over the
// deliveries to the providers that report complaints (ADR 0185), with the share of the deliveries
// they cover, and hard bounces over sent, by each Event's own timestamp. The Complaint rate's
// floor is lowered to one delivery here. The whole list is this Workspace's domains alone, the archived one included.
func TestExternalSendingDomainRates(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithComplaintRateFloor(1))
	reader := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	res, err := reader.SendingDomainRatesList(t.Context(), externalapi.SendingDomainRatesListParams{})

	require.NoError(t, err)
	rates := ratesByDomain(t, res)
	assert.ElementsMatch(t, []string{"mail.acme.com", "news.acme.com", "codebasics.dev", "launch.acme.com", "lost.acme.com", "old.acme.com"}, lo.Keys(rates))

	// Default 7-day window: mail.acme.com has 8 sent, 1 hard bounce (the soft one is
	// excluded), 6 delivered, 5 of them counted, 1 complaint; the 40-day-old events fall outside.
	mail := rates["mail.acme.com"]
	assert.Equal(t, int32(7), mail.WindowDays)
	assert.Equal(t, int32(1), mail.ComplaintRate.Numerator)
	assert.Equal(t, int32(5), mail.ComplaintRate.Denominator)
	assert.InDelta(t, 1.0/5.0, mail.ComplaintRate.Rate.Value, 1e-9)
	assert.Equal(t, int32(5), mail.ComplaintCoverage.Numerator)
	assert.Equal(t, int32(6), mail.ComplaintCoverage.Denominator)
	assert.InDelta(t, 5.0/6.0, mail.ComplaintCoverage.Rate.Value, 1e-9)
	assert.Equal(t, int32(1), mail.BounceRate.Numerator)
	assert.Equal(t, int32(8), mail.BounceRate.Denominator)
	assert.InDelta(t, 1.0/8.0, mail.BounceRate.Rate.Value, 1e-9)

	clean := rates["codebasics.dev"]
	assert.Equal(t, int32(0), clean.ComplaintRate.Numerator)
	assert.Equal(t, int32(2), clean.ComplaintRate.Denominator)
	assert.False(t, clean.ComplaintRate.Rate.Null)
	assert.Zero(t, clean.ComplaintRate.Rate.Value)

	// No traffic: the rate is undefined (null), never reported as zero.
	idle := rates["news.acme.com"]
	assert.Equal(t, int32(0), idle.ComplaintRate.Denominator)
	assert.True(t, idle.ComplaintRate.Rate.Null)
	assert.True(t, idle.ComplaintCoverage.Rate.Null)
	assert.True(t, idle.BounceRate.Rate.Null)
}

// A 90-day window pulls in the old delivery and complaint: 2/6 (counted deliveries).
func TestExternalSendingDomainRatesOverAWiderWindow(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithComplaintRateFloor(1))
	reader := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	params := externalapi.SendingDomainRatesListParams{WindowDays: externalapi.NewOptInt32(90)}

	res, err := reader.SendingDomainRatesList(t.Context(), params)

	require.NoError(t, err)
	wide := ratesByDomain(t, res)["mail.acme.com"]
	assert.Equal(t, int32(90), wide.WindowDays)
	assert.Equal(t, int32(2), wide.ComplaintRate.Numerator)
	assert.Equal(t, int32(6), wide.ComplaintRate.Denominator)
	assert.Equal(t, int32(7), wide.ComplaintCoverage.Denominator)
}

// Under its floor of 1,000 counted deliveries the Complaint rate is undefined, its counts still
// shown, while the Bounce rate over the same mail is defined: its floor is not the Complaint
// rate's (ADR 0185).
func TestExternalComplaintRateIsUndefinedUnderItsFloorWhileTheBounceRateIsDefined(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead).
		SendingDomainRatesList(t.Context(), externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	mail := ratesByDomain(t, res)["mail.acme.com"]

	assert.True(t, mail.ComplaintRate.Rate.Null, "5 counted deliveries are under the floor")
	assert.Equal(t, int32(1), mail.ComplaintRate.Numerator)
	assert.Equal(t, int32(5), mail.ComplaintRate.Denominator)
	assert.False(t, mail.ComplaintCoverage.Rate.Null)
	require.False(t, mail.BounceRate.Rate.Null)
	assert.InDelta(t, 1.0/8.0, mail.BounceRate.Rate.Value, 1e-9)
}

// Of the 880 emails mail.vandelay.test sent in the last 90 days, 26 were refused as Sender rejections
// and none hard bounced (fixtures/events.yml).
func TestExternalSendingDomainRatesCarryTheSenderRejectionRate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeSendingDomainsRead))
	params := externalapi.SendingDomainRatesListParams{WindowDays: externalapi.NewOptInt32(90)}

	res, err := c.SendingDomainRatesList(t.Context(), params)

	require.NoError(t, err)
	rates := ratesByDomain(t, res)[fixtures.SendingDomainVandelayDomain]
	assert.Equal(t, int32(26), rates.SenderRejectionRate.Numerator)
	assert.Equal(t, int32(880), rates.SenderRejectionRate.Denominator, "over all the domain sent in the window")
}
