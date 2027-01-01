package contactimports_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A CSV import's WhatsApp consent column records an imported Confirmation with its evidence, and its
// refusal column the old platform's opt-out (ADR 0138).
func TestAnImportRecordsWhatsAppConsentAndRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	file := "phone,consent,stopped\n+14155550850,yes,\n+14155550851,,yes\n"
	runningImportMapped(t, env, file, fixtures.AcmeOwnerMembershipID, []csvimport.Column{
		{Kind: csvimport.KindKey, Key: fieldname.Phone},
		{Kind: csvimport.KindConsent, Fact: &csvimport.Fact{Channel: channels.WhatsApp, Values: []string{"yes"}, Evidence: &csvimport.Evidence{
			Wording: csvimport.EvidencePart{Text: "Send me offers on WhatsApp"}, Source: csvimport.EvidencePart{Text: "old platform"}, Brand: csvimport.EvidencePart{Text: "Acme"},
		}}},
		{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: channels.WhatsApp, Refusals: []csvimport.RefusalValue{{Value: "yes", Refusal: csvimport.RefusalEverything}}}},
	})

	env.PerformEnqueuedJobs(t, contactimports.RunArgs{})
	decision := func(number string) eligibility.Decision {
		t.Helper()
		d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.WhatsApp, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
		require.NoError(t, err)
		return d
	}

	eligible, stopped := decision("+14155550850"), decision("+14155550851")
	confirmed := lo.Map(acmeEvents(t, env, systemevent.WhatsappConfirmed), func(e *ent.Event, _ int) map[string]any {
		return lo.Assign(map[string]any{"phone": lo.FromPtr(e.Phone)}, lo.PickByKeys(e.Properties, []string{"provenance", "wording", "source", "brand"}))
	})

	assert.Equal(t, []map[string]any{{
		"phone": "+14155550850", "provenance": "imported", "wording": "Send me offers on WhatsApp", "source": "old platform", "brand": "Acme",
	}}, confirmed)
	assert.True(t, eligible.Eligible)
	assert.Equal(t, skipreason.UnsubscribedEverything, stopped.Reason)
}

// acmeEvents are the stored Events of the actions in Acme: other Workspaces hold some of their own.
func acmeEvents(t *testing.T, env *testhelper.TestEnv, actions ...string) []*ent.Event {
	t.Helper()
	return lo.Filter(env.StoredEvents(t, actions...), func(e *ent.Event, _ int) bool { return e.WorkspaceID == fixtures.AcmeID })
}
