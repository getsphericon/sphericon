package external_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Engagement tracking consent reaches Conditions and Rules (ADR 0120): a Condition field per Channel
// reads it, and its Events trigger a Rule like any System event.

// A condition on the email tracking consent matches who refused, not one who granted or has none
// recorded; "not set" matches who has none recorded.
func TestAConditionOnTheEmailTrackingConsent(t *testing.T) {
	const refused = `{"kind":"engagementTracking","channel":"email","test":{"kind":"text","operator":"eq","value":"denied"}}`
	const notSet = `{"kind":"engagementTracking","channel":"email","test":{"kind":"presence","operator":"notSet"}}`
	for name, tc := range map[string]struct {
		email string
		leaf  string
		count int32
	}{
		"refused lists who refused":      {fixtures.ContactOptlineTrackingDeniedEmail, refused, 1},
		"refused leaves out who granted": {fixtures.ContactOptlineTrackingGrantedEmail, refused, 0},
		"refused leaves out the unset":   {fixtures.ContactOptlineServerLeftEmail, refused, 0},
		"not set lists the unset":        {fixtures.ContactOptlineServerLeftEmail, notSet, 1},
		"not set leaves out who refused": {fixtures.ContactOptlineTrackingDeniedEmail, notSet, 0},
		"not set leaves out who granted": {fixtures.ContactOptlineTrackingGrantedEmail, notSet, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			def := testhelper.GroupOf(t, conditiontree.And, emailIs(t, tc.email), tc.leaf)
			form := &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))}

			preview, err := c.SegmentsPreview(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// A Rule triggered by email.engagement_tracking_denied fires when a refusal of a Contact's email is
// recorded through /api, and its Action applies the Tag. Optline holds that Rule published.
func TestARuleOnARefusalOfTrackingFiresWhenOneIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.EngagementTrackingRefusalsCreate(t.Context(), trackingOf(fixtures.ContactOptlineServerLeftEmail, time.Time{}), externalapi.EngagementTrackingRefusalsCreateParams{})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	tags, err := scoped.New(env.DB, fixtures.OptlineID).ContactTag().Query().
		Where(contacttag.ContactID(fixtures.ContactOptlineServerLeftID)).WithTag().All(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"refused-tracking"}, lo.Map(tags, func(ct *ent.ContactTag, _ int) string { return ct.Edges.Tag.Name }))
}
