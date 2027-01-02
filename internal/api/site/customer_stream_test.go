package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// consentingFeed is the directory whose first person, and no other, agreed to the emails of its service.
type consentingFeed struct{ integrationstest.CustomerFeed }

var agreedAt = time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)

func (f consentingFeed) Provider() providerexec.Provider {
	provider := f.CustomerFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f consentingFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	reply, err := f.CustomerFeed.ReadImportPage(ctx, req)
	if err == nil && len(req.GetCheckpoint()) == 0 {
		reply.GetOperations()[0].GetCustomer().EmailSubscription = &v1.EmailSubscription{
			State: v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED, RecordedAt: timestamppb.New(agreedAt),
		}
	}
	return reply, err
}

func directoryAt(connectionID int64) siteapi.SiteStreamImportsUpdateParams {
	return siteapi.SiteStreamImportsUpdateParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(connectionID), StreamID: "people"}
}

// The people of a directory become Contacts of the Data source, and a consent the service recorded is their proof.
func TestACustomerImportCreatesTheContactsWithTheirConsent(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := newTideEnv(t, adapterExecution(t, consentingFeed{}.Provider(), mode))

			outcome := env.work(t.Context(), fixtures.ConnectionTidewaterReadingDirectoryID, "people")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			row := env.streamRow(t, fixtures.ConnectionTidewaterReadingDirectoryID, "people")
			assert.Equal(t, importstream.Complete, row.ImportState)
			assert.Equal(t, int64(2), row.Progress.Created)
			people, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.TidewaterID), contact.EmailHasPrefix("reader-")).All(t.Context())
			require.NoError(t, err)
			vias := lo.SliceToMap(people, func(person *ent.Contact) (string, createdvia.Via) {
				return string(lo.FromPtr(person.Email)), person.CreatedVia
			})
			assert.Equal(t, map[string]createdvia.Via{"reader-one@example.com": createdvia.DataSource, "reader-two@example.com": createdvia.DataSource}, vias)
			proofs, err := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.TidewaterID)).All(t.Context())
			require.NoError(t, err)
			destinations := lo.Map(proofs, func(proof *ent.Confirmation, _ int) string { return proof.Destination })
			require.Equal(t, []string{"reader-one@example.com"}, destinations)
			assert.Equal(t, provenance.ImportedConfirmation, proofs[0].Provenance)
			assert.Equal(t, new("fixture-customer-feed"), proofs[0].Source)
			assert.Nil(t, proofs[0].Wording)
			assert.Nil(t, proofs[0].Brand)
			stamp, err := env.Unscoped.ConsentStamp.Query().Where(consentstamp.WorkspaceID(fixtures.TidewaterID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "reader-one@example.com", stamp.Destination)
			assert.Equal(t, agreedAt, stamp.ConfirmationOccurredAt.UTC(), "the time the service recorded, not the time of the import")
		})
	}
}

// What is configured is what the stream declares.
func TestSiteStreamImportsUpdateRefusesWhatTheStreamDoesNotDeclare(t *testing.T) {
	for name, change := range map[string]func(*siteapi.SetStreamImportInput){
		"a sync mode": func(form *siteapi.SetStreamImportInput) { form.SyncMode = "undeclared" },
		"a group":     func(form *siteapi.SetStreamImportInput) { form.Parameters["group"] = "unknown" },
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := newTideEnv(t, adapterExecution(t, integrationstest.CustomerFeed{}.Provider(), mode))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
				form := fakeDirectoryImportForm(gofakeit.New(1))
				change(form)

				_, err := owner.SiteStreamImportsUpdate(t.Context(), form, directoryAt(fixtures.ConnectionTidewaterNewDirectoryID))

				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				saved := env.streamsOf(t, fixtures.ConnectionTidewaterNewDirectoryID)
				assert.Empty(t, saved)
			})
		}
	}
}

func TestSiteStreamImportsUpdateIsAuditedWithItsSettings(t *testing.T) {
	backfill := func(mode string) map[string]any {
		return map[string]any{"mode": mode, "fields": nil, "sync_mode": "backfill", "parameters": map[string]any{"group": "members"}}
	}
	for name, tc := range map[string]struct {
		connectionID int64
		mode         siteapi.CustomerImportMode
		targets      []string
		diffs        []map[string]any
	}{
		"the first settings": {fixtures.ConnectionTidewaterNewDirectoryID, siteapi.CustomerImportModeAll, []string{testhelper.ID(fixtures.ConnectionTidewaterNewDirectoryID)},
			[]map[string]any{{connections.DiffImportStream: events.Became("people"), connections.DiffImportSettings: events.Change(nil, backfill("all"))}}},
		"another mode": {fixtures.ConnectionTidewaterDirectoryID, siteapi.CustomerImportModeManual, []string{testhelper.ID(fixtures.ConnectionTidewaterDirectoryID)},
			[]map[string]any{{connections.DiffImportStream: events.Became("people"), connections.DiffImportSettings: events.Change(backfill("all"), backfill("manual"))}}},
		"the same settings": {fixtures.ConnectionTidewaterDirectoryID, siteapi.CustomerImportModeAll, []string{}, []map[string]any{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newTideEnv(t, testhelper.WithEmbeddedProvider(integrationstest.CustomerFeed{}.Provider()))
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
			form := fakeDirectoryImportForm(gofakeit.New(1))
			form.Mode, form.Parameters["group"] = siteapi.NewOptCustomerImportMode(tc.mode), "members"

			_, err := owner.SiteStreamImportsUpdate(t.Context(), form, directoryAt(tc.connectionID))

			require.NoError(t, err)
			entries := env.AuditEntries(t, fixtures.TidewaterID, "connection.configure")
			targets := auditTargetIDs(entries)
			assert.Equal(t, tc.targets, targets)
			diffs := lo.Map(entries, func(entry *events.AuditEntry, _ int) map[string]any { return entry.Diff })
			assert.Equal(t, tc.diffs, diffs)
		})
	}
}
