package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A send SES refused from its own suppression list was never attempted: it is a drop with SES's
// explanation as the reason (ADR 0267), in both inbound forms and whichever of the three subtypes
// names the list. It suppresses no one and is in no rate.
func TestSESRefusalFromItsSuppressionListIsADropInBothForms(t *testing.T) {
	const (
		address = "alice@example.com"
		reason  = "Amazon SES did not send the message to this address because it is on the suppression list"
	)
	forms := map[string]func(t *testing.T, env *testhelper.TestEnv, signer *snsSigner, id, event string) int{
		"sns": func(t *testing.T, env *testhelper.TestEnv, signer *snsSigner, id, event string) int {
			t.Helper()
			return postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, signer.notification(t, id, event)).Code
		},
		"event publishing": func(t *testing.T, env *testhelper.TestEnv, _ *snsSigner, _, event string) int {
			t.Helper()
			return postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", event).Code
		},
	}
	for form, post := range forms {
		for _, subType := range []string{"OnAccountSuppressionList", "OnTenantSuppressionList", "Suppressed"} {
			t.Run(form+"/"+subType, func(t *testing.T) {
				signer := newSNSSigner(t)
				clock := testhelper.NewClock(hookClock)
				env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithSNSCertificates(signer))
				event := `{"eventType":"Bounce","notificationType":"Bounce","eventId":"evt-1","mail":{"source":"News <hello@codebasics.dev>","messageId":"m-1"},` +
					`"bounce":{"bounceType":"Permanent","bounceSubType":"` + subType + `","bouncedRecipients":[{"emailAddress":"` + address + `","status":"5.1.1","diagnosticCode":"` + reason + `"}]}}`

				code := post(t, env, signer, "evt-1", event)
				require.Equal(t, http.StatusOK, code)
				clock.Advance(time.Minute)

				owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
				workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
				page, err := owner.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: workspace, Email: siteapi.NewOptString(address), Action: siteapi.NewOptString(systemevent.EmailDropped)})
				require.NoError(t, err)
				dropped := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) string { return e.Action })
				require.Equal(t, []string{systemevent.EmailDropped}, dropped)
				assert.JSONEq(t, `"`+reason+`"`, string(page.Items[0].Properties.Value["reason"]))
				suppressions, err := owner.SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceId: workspace})
				require.NoError(t, err)
				listed := lo.ContainsBy(suppressions.Items, func(s siteapi.SiteSuppressionResource) bool { return s.Destination == address })
				assert.False(t, listed)
				report, err := owner.SiteAnalyticsDeliverability(t.Context(), siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceId: workspace})
				require.NoError(t, err)
				for _, d := range report.Domains {
					assert.Zero(t, d.BounceRate.Numerator, d.Domain)
				}
				apiBounces := apiCodebasicsRates(t, env).BounceRate.Numerator
				assert.Zero(t, apiBounces)
			})
		}
	}
}
