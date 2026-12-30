package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type interruptedCustomerFeed struct {
	integrationstest.CustomerFeed

	interrupted atomic.Bool
}

func (f *interruptedCustomerFeed) Provider() providerexec.Provider {
	provider := f.CustomerFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *interruptedCustomerFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if len(req.GetCheckpoint()) != 0 && !f.interrupted.Swap(true) {
		return nil, errors.New("fixture outage")
	}
	reply, err := f.CustomerFeed.ReadImportPage(ctx, req)
	if err == nil && len(req.GetCheckpoint()) == 0 {
		reply.GetOperations()[0].GetCustomer().EmailSubscription = &v1.EmailSubscription{
			State:      v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED,
			RecordedAt: timestamppb.New(time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)),
		}
	}
	return reply, err
}

func TestSiteCustomerStreamResumes(t *testing.T) {
	for name, remote := range map[string]bool{"embedded": false, "remote": true} {
		t.Run(name, func(t *testing.T) {
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register((&interruptedCustomerFeed{}).Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, remote)))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			ctx := t.Context()
			window := siteapi.SiteAnalyticsNewPeopleParams{WorkspaceID: workspace, Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}
			before, err := owner.SiteAnalyticsNewPeople(ctx, window)
			require.NoError(t, err)
			// test writes: authorizes a customer-only source and imports its Contacts through saved progress.
			account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				Name: "Customer directory", ProviderID: "fixture-customer-feed",
				Authorization: map[string]string{"team": "example-team", "apiKey": "fixture-key"},
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
			require.NoError(t, err)
			settings := &siteapi.SetStreamImportInput{
				Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll), SyncMode: "undeclared",
				Parameters: siteapi.ImportStreamParameters{"group": "members"},
			}
			at := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "people"}
			configure := siteapi.SiteStreamImportsUpdateParams(at)
			_, err = owner.SiteStreamImportsUpdate(ctx, settings, configure)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			settings.SyncMode = "backfill"
			settings.Parameters["group"] = "unknown"
			_, err = owner.SiteStreamImportsUpdate(ctx, settings, configure)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			settings.Parameters["group"] = "members"
			saveStreamImport(t, owner, at, settings)
			saveStreamImport(t, owner, at, settings)
			changes := env.AuditEntries(t, testhelper.Key(workspace), "connection.configure")
			require.Equal(t, []string{string(account.ID)}, auditTargetIDs(changes))
			diff, err := json.Marshal(changes[0].Diff)
			require.NoError(t, err)
			assert.JSONEq(t, `{"import_stream":{"to":"people"},"import_settings":{"from":null,
				"to":{"mode":"all","fields":null,"sync_mode":"backfill","parameters":{"group":"members"}}}}`, string(diff))
			settings.Mode = siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual)
			saveStreamImport(t, owner, at, settings)
			rechanges := env.AuditEntries(t, testhelper.Key(workspace), "connection.configure")
			require.Equal(t, []string{string(account.ID), string(account.ID)}, auditTargetIDs(rechanges))
			rediff, err := json.Marshal(rechanges[1].Diff)
			require.NoError(t, err)
			assert.JSONEq(t, `{"import_settings":{
				"from":{"mode":"all","fields":null,"sync_mode":"backfill","parameters":{"group":"members"}},
				"to":{"mode":"manual","fields":null,"sync_mode":"backfill","parameters":{"group":"members"}}},
				"import_stream":{"to":"people"}}`, string(rediff))
			assert.Equal(t, "Customer directory", rechanges[1].TargetName)
			settings.Mode = siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll)
			saveStreamImport(t, owner, at, settings)
			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			_, err = member.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams(at))
			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			waiting := runStreamImport(t, env, owner, at)
			require.Equal(t, siteapi.StreamImportStateRunning, waiting.State)
			require.Equal(t, siteapi.StreamImportProgress{Created: 1}, waiting.Progress)
			page := retryStreamImport(t, env, owner, at)
			require.Equal(t, siteapi.StreamImportStateComplete, page.State)
			require.Equal(t, siteapi.StreamImportProgress{Created: 2}, page.Progress)
			after, err := owner.SiteAnalyticsNewPeople(ctx, window)
			require.NoError(t, err)
			assert.Equal(t, before.Total, after.Total)
			sourceCount := func(point siteapi.SiteNewPeoplePoint) int64 { return int64(point.DataSource) }
			assert.Equal(t, lo.SumBy(before.Timeseries, sourceCount)+page.Progress.Created, lo.SumBy(after.Timeseries, sourceCount))
			const subscribed = "reader-one@example.com"
			const withoutConsent = "reader-two@example.com"
			proofs := make(map[string]siteapi.NilDestinationConfirmation)
			for _, email := range []string{subscribed, withoutConsent} {
				contacts, err := owner.SiteContactsList(ctx, siteapi.SiteContactsListParams{
					WorkspaceID: workspace, Search: siteapi.NewOptString(email),
				})
				require.NoError(t, err)
				var emails []string
				for _, contact := range contacts.Items {
					emails = append(emails, contact.Email)
				}
				require.Equal(t, []string{email}, emails)
				// test writes: export the Contact created by the selected customer stream.
				exported, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
					WorkspaceID: workspace, ContactID: contacts.Items[0].ID,
				})
				require.NoError(t, err)
				doc := readSiteExport(t, exported)
				assert.Equal(t, siteapi.ContactCreatedVia("data_source"), doc.Contact.CreatedVia)
				consents, err := owner.SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{
					WorkspaceID: workspace, ContactID: contacts.Items[0].ID,
				})
				require.NoError(t, err)
				emailConsent, found := lo.Find(consents.Channels, func(channel siteapi.ChannelConsent) bool {
					return channel.Destination.Value == email
				})
				require.True(t, found)

				proofs[email] = emailConsent.Confirmation
			}
			assert.True(t, proofs[withoutConsent].Null)
			require.False(t, proofs[subscribed].Null)
			proof := proofs[subscribed].Value
			assert.Equal(t, siteapi.ConfirmationProvenanceImported, proof.Provenance)
			assert.Equal(t, siteapi.NewNilString(account.ProviderID), proof.Source)
			assert.Equal(t, time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC), time.Time(proof.ConfirmedAt).UTC())
			assert.True(t, proof.Wording.Null)
			assert.True(t, proof.Brand.Null)
		})
	}
}
