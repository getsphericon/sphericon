package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalCustomFieldsList(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).CustomFieldsList(ctx, externalapi.CustomFieldsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "custom_fields:read is required")

	c := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead)
	res, err := c.CustomFieldsList(ctx, externalapi.CustomFieldsListParams{})
	require.NoError(t, err)

	types := map[string]externalapi.CustomFieldType{}
	for _, f := range res.Items {
		types[f.Key] = f.Type
	}
	assert.Equal(t, externalapi.CustomFieldTypeString, types["plan"])
	assert.Equal(t, externalapi.CustomFieldTypeNumber, types["courses_completed"])
	assert.Equal(t, externalapi.CustomFieldTypeBool, types["is_trial"])
}

func TestExternalReferenceDataIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The Globex tenant has its own field and domain; the acme token must not see them.
	c := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead, apitokens.ScopeSendingDomainsRead)

	fields, err := c.CustomFieldsList(ctx, externalapi.CustomFieldsListParams{})
	require.NoError(t, err)
	for _, f := range fields.Items {
		assert.NotEqual(t, fixtures.CustomFieldGlobexKey, f.Key)
	}

	domains, err := c.SendingDomainsList(ctx, externalapi.SendingDomainsListParams{})
	require.NoError(t, err)
	for _, d := range domains.Items {
		assert.NotEqual(t, fixtures.SendingDomainGlobexDomain, d.Domain)
	}

	rates, err := c.SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	for _, r := range rates.Items {
		assert.NotEqual(t, fixtures.SendingDomainGlobexDomain, r.Domain)
	}
}

// An /api token with custom_fields:write renames a Custom field; without the scope it is refused.
func TestExternalCustomFieldsUpdateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	list, err := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead).CustomFieldsList(ctx, externalapi.CustomFieldsListParams{})
	require.NoError(t, err)
	plan, found := lo.Find(list.Items, func(f externalapi.CustomFieldResource) bool { return f.Key == "plan" })
	require.True(t, found)
	rename := &externalapi.UpdateCustomFieldInput{Name: externalapi.NewOptName("Subscription plan")}
	params := externalapi.CustomFieldsUpdateParams{CustomFieldID: plan.ID, IfMatch: testhelper.ETag(int64(plan.Revision))}

	_, err = env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead).CustomFieldsUpdate(ctx, rename, params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	renamed, err := env.ExternalScoped(t, apitokens.ScopeCustomFieldsWrite).CustomFieldsUpdate(ctx, rename, params)
	require.NoError(t, err)

	assert.Equal(t, "Subscription plan", renamed.Response.Name)
	assert.Equal(t, "plan", renamed.Response.Key)
}

func TestExternalSendingDomainsList(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).
		SendingDomainsList(ctx, externalapi.SendingDomainsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	res, err := c.SendingDomainsList(ctx, externalapi.SendingDomainsListParams{})
	require.NoError(t, err)

	verified := map[string]bool{}
	for _, d := range res.Items {
		verified[d.Domain] = d.Verified
	}
	assert.Equal(t, map[string]bool{"mail.acme.com": true, "news.acme.com": false, "codebasics.dev": true, "launch.acme.com": false, "lost.acme.com": false}, verified)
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
// floor is lowered to one delivery here.
func TestExternalSendingDomainRates(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithComplaintRateFloor(1))
	ctx := t.Context()

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).
		SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	// Default 7-day window: mail.acme.com has 8 sent, 1 hard bounce (the soft one is
	// excluded), 6 delivered, 5 of them counted, 1 complaint; the 40-day-old events fall outside.
	res, err := c.SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	rates := ratesByDomain(t, res)

	mail := rates["mail.acme.com"]
	assert.EqualValues(t, 7, mail.WindowDays)
	assert.EqualValues(t, 1, mail.ComplaintRate.Numerator)
	assert.EqualValues(t, 5, mail.ComplaintRate.Denominator)
	assert.InDelta(t, 1.0/5.0, mail.ComplaintRate.Rate.Value, 1e-9)
	assert.EqualValues(t, 5, mail.ComplaintCoverage.Numerator)
	assert.EqualValues(t, 6, mail.ComplaintCoverage.Denominator)
	assert.InDelta(t, 5.0/6.0, mail.ComplaintCoverage.Rate.Value, 1e-9)
	assert.EqualValues(t, 1, mail.BounceRate.Numerator)
	assert.EqualValues(t, 8, mail.BounceRate.Denominator)
	assert.InDelta(t, 1.0/8.0, mail.BounceRate.Rate.Value, 1e-9)

	clean := rates["codebasics.dev"]
	assert.EqualValues(t, 0, clean.ComplaintRate.Numerator)
	assert.EqualValues(t, 2, clean.ComplaintRate.Denominator)
	assert.False(t, clean.ComplaintRate.Rate.Null)
	assert.Zero(t, clean.ComplaintRate.Rate.Value)

	// No traffic: the rate is undefined (null), never reported as zero.
	idle := rates["news.acme.com"]
	assert.EqualValues(t, 0, idle.ComplaintRate.Denominator)
	assert.True(t, idle.ComplaintRate.Rate.Null)
	assert.True(t, idle.ComplaintCoverage.Rate.Null)
	assert.True(t, idle.BounceRate.Rate.Null)

	// A 90-day window pulls in the old delivery and complaint: 2/6 (counted deliveries).
	res, err = c.SendingDomainRatesList(ctx, externalapi.SendingDomainRatesListParams{
		WindowDays: externalapi.NewOptInt32(90),
	})
	require.NoError(t, err)
	wide := ratesByDomain(t, res)["mail.acme.com"]
	assert.EqualValues(t, 90, wide.WindowDays)
	assert.EqualValues(t, 2, wide.ComplaintRate.Numerator)
	assert.EqualValues(t, 6, wide.ComplaintRate.Denominator)
	assert.EqualValues(t, 7, wide.ComplaintCoverage.Denominator)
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
	assert.EqualValues(t, 1, mail.ComplaintRate.Numerator)
	assert.EqualValues(t, 5, mail.ComplaintRate.Denominator)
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
