package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixture segment 1 ("Active subscribers", rule) is read by id; the list is
// scoped to the token's workspace.
func TestExternalSegmentsRead(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	list, err := c.SegmentsList(ctx, externalapi.SegmentsListParams{})
	require.NoError(t, err)
	names := lo.Map(list.Items, func(s externalapi.SegmentResource, _ int) string { return s.Name })
	assert.Contains(t, names, fixtures.SegmentActiveName)
	assert.NotContains(t, names, fixtures.SegmentGlobexName)

	seg, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: entityIDString(fixtures.SegmentActiveID)})
	require.NoError(t, err)
	assert.Equal(t, "Active subscribers", seg.Response.Name)

	_, err = c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// Create and update go through the segments module: a definition that does not fit
// the Contact schema is a 400, and a valid one is stored.
func TestExternalSegmentsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)

	_, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{
		Name:      "Bad",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`),
	}, externalapi.SegmentsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	const def = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`
	seg, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{
		Name: "Pros", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def),
	}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "Pros", seg.Response.Name)

	upd, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Pros 2")},
		externalapi.SegmentsUpdateParams{SegmentId: seg.Response.ID, IfMatch: testhelper.ETag(int64(seg.Response.Revision))})
	require.NoError(t, err)
	assert.Equal(t, "Pros 2", upd.Response.Name)

	_, err = c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`))},
		externalapi.SegmentsUpdateParams{SegmentId: seg.Response.ID, IfMatch: testhelper.ETag(int64(upd.Response.Revision))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// With a Channel the preview also counts the Recipients a Broadcast there would take now (ADR
// 0149): once one paying Contact is suppressed and another unsubscribed from broadcasts, the match
// stays and the Recipients drop by those two. Without a Channel it answers the match alone.
func TestExternalSegmentsPreviewCountsTheRecipientsOfABroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, apitokens.ScopeSegmentsRead))
	paying := &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"or","entries":[`+
			`{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}},`+
			`{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"team"}}]}`)),
		Channel: externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail),
	}
	after, err := c.SegmentsPreview(ctx, paying)
	require.NoError(t, err)
	alone, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{Condition: paying.Condition})
	require.NoError(t, err)

	assert.EqualValues(t, 4, after.Count, "the Condition matches Reach's four paying Contacts")
	require.True(t, after.Recipients.Set, "a Channel asks for the recipients")
	assert.EqualValues(t, 2, after.Recipients.Value, "the suppressed and the unsubscribed Contact are no Recipients")
	assert.Equal(t, after.Count, alone.Count)
	assert.False(t, alone.Recipients.Set, "no Channel, no recipients")
}

// Preview matches the segments module's count for the same definition.
func TestExternalSegmentsPreview(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	const def = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`
	want, err := testhelper.Module[*segments.Module](env).Preview(ctx, env.DB.Scoped(fixtures.AcmeID), segments.PreviewInput{Condition: new(testhelper.SegmentCondition(t, def))})
	require.NoError(t, err)
	res, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))})
	require.NoError(t, err)
	assert.EqualValues(t, want.Count, res.Count)

	_, err = c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// An event count leaf is evaluated, and refused out of range, as on /site: a count or a window
// outside the contract is a 400, atLeast 0 a 400.
func TestExternalSegmentsPreviewCountsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
	preview := func(leaf string) (*externalapi.PreviewSegmentResult, error) {
		t.Helper()
		// Liam did rule_url three times yesterday.
		def := `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"` +
			fixtures.ContactLiamEmail + `"}},` + leaf + `]}`
		res, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
			Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def)),
		})
		if err != nil {
			return nil, err
		}
		return res, nil
	}

	three, err := preview(`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":3,"withinDays":7}`)
	require.NoError(t, err)
	four, err := preview(`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":4}`)
	require.NoError(t, err)
	_, negative := preview(`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atMost","times":-1}`)
	_, noWindow := preview(`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atMost","times":1,"withinDays":0}`)
	_, atLeastNone := preview(`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":0}`)

	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 1}, three)
	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 0}, four, "with no window it counts every Event, all kept (ADR 0215)")
	testhelper.ExternalRefusal(t, negative, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, noWindow, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, atLeastNone, http.StatusBadRequest)
}

// A Segment created with an event count reads back as it was sent.
func TestExternalSegmentsStoreAnEventCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	sent := testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atMost","times":0,"withinDays":30}]}`)

	created, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "Never priced", Condition: sent}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	stored, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: created.Response.ID})
	require.NoError(t, err)
	sentJSON, readJSON := testhelper.JSONOf(t, &sent), testhelper.JSONOf(t, &stored.Response.Condition)

	assert.JSONEq(t, sentJSON, readJSON)
}

func TestExternalSegmentsStoreAnEventCountWithAListFilter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	const def = `{"kind":"group","combinator":"and","entries":[
		{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":2,"withinDays":7,
		 "filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
				{"kind":"group","combinator":"or","not":true,"entries":[
					{"kind":"property","key":"quantity","test":{"kind":"number","operator":"lte","value":1}}
				]}
			]}}}
		]}}
	]}`
	sent := testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def)

	created, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{Name: "Repeat buyers", Condition: sent}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	stored, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentId: created.Response.ID})
	require.NoError(t, err)

	storedCondition := testhelper.JSONOf(t, &stored.Response.Condition)
	assert.JSONEq(t, def, storedCondition)
}

// A number test takes a number custom field, a moment test a datetime one, as on /site: Acme's
// courses_completed is a number and plan a string.
func TestExternalSegmentsPreviewFitsNumberAndDateLeavesToTheFieldType(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
	preview := func(leaf string) error {
		t.Helper()
		_, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
			Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+leaf+`]}`)),
		})
		return err
	}

	onNumber := preview(`{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"gte","value":3}}`)
	numberOnText := preview(`{"kind":"customField","key":"plan","test":{"kind":"number","operator":"gte","value":3}}`)
	dateOnNumber := preview(`{"kind":"customField","key":"courses_completed","test":{"kind":"withinLast","days":7}}`)

	require.NoError(t, onNumber)
	testhelper.ExternalRefusal(t, numberOnText, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, dateOnNumber, http.StatusBadRequest)
}

// A Segment created with a number test reads back as it was sent.
func TestExternalSegmentsStoreANumberLeaf(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	sent := testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"lt","value":1.5}}]}`)

	created, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "Barely started", Condition: sent}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	stored, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: created.Response.ID})
	require.NoError(t, err)
	sentJSON, readJSON := testhelper.JSONOf(t, &sent), testhelper.JSONOf(t, &stored.Response.Condition)

	assert.JSONEq(t, sentJSON, readJSON)
}

func TestExternalSegmentsScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	none := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err := none.SegmentsList(ctx, externalapi.SegmentsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = none.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// Read scope cannot write.
	ro := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
	_, err = ro.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{
		Name:      "x",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, externalapi.SegmentsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{}, externalapi.SegmentsUpdateParams{SegmentId: entityIDString(fixtures.SegmentActiveID), IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentId: entityIDString(fixtures.SegmentActiveID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// Write scope cannot read.
	wo := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	_, err = wo.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: entityIDString(fixtures.SegmentActiveID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Another tenant's segment is invisible and immutable through this token.
func TestExternalSegmentsWorkspaceIsolation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	id := entityIDString(fixtures.SegmentGlobexID)

	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)

	list, err := c.SegmentsList(ctx, externalapi.SegmentsListParams{})
	require.NoError(t, err)
	for _, s := range list.Items {
		assert.NotEqual(t, fixtures.SegmentGlobexName, s.Name, "another tenant's segment leaked")
	}
	_, err = c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentId: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("pwned")},
		externalapi.SegmentsUpdateParams{SegmentId: id, IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentId: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// The "can be texted" condition is accepted on /api: a Segment stores it, and a preview counts the
// Texter only once an API client has recorded the consent of the Texter's phone.
func TestExternalSegmentsTakeTheCanBeTextedCondition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite, apitokens.ScopeContactsWrite)
	const def = `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"` +
		fixtures.ContactTexterEmail + `"}},{"kind":"channelState","channel":"sms","operator":"is","states":["may_receive"]}]}`
	preview := func() *externalapi.PreviewSegmentResult {
		t.Helper()
		out, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))})
		require.NoError(t, err)
		return out
	}

	_, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "Texter", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def)}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	before := preview()
	_, err = c.ConfirmationsCreate(ctx, smsConsent(fixtures.ContactTexterPhone), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	after := preview()

	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 0}, before)
	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 1}, after)
}

// A refusal of tracking recorded through /api leaves its Contact out of a count of opens, either
// way, and the preview says so: the matches, the non-matches and the one left out are everyone
// (ADR 0123).
func TestExternalSegmentsPreviewLeavesOutAContactWhoRefusedTracking(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeContactsWrite)
	preview := func(not bool) *externalapi.PreviewSegmentResult {
		t.Helper()
		def := `{"kind":"group","combinator":"and","not":` + lo.Ternary(not, "true", "false") +
			`,"entries":[{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atMost","times":0,"withinDays":90}]}`
		res, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
			Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def)),
		})
		require.NoError(t, err)
		return res
	}
	all, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{})
	require.NoError(t, err)
	before, beforeNegated := preview(false), preview(true)

	_, err = c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactAliceEmail, State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	after, afterNegated := preview(false), preview(true)

	assert.Equal(t, all.Count, before.Count+beforeNegated.Count, "while everyone is tracked, every Contact is one or the other")
	assert.Zero(t, before.UnknownEngagement)
	assert.EqualValues(t, 1, after.UnknownEngagement, "Alice")
	assert.EqualValues(t, 1, afterNegated.UnknownEngagement, "Alice, under the negation too")
	assert.Equal(t, all.Count, after.Count+afterNegated.Count+after.UnknownEngagement)
}

// A test of an open is saved as it is (ADR 0189): its caveat is the confidence the figures carry
// and the description of email.opened, not a refusal.
func TestExternalSegmentsSaveATestOfAnOpen(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	const condition = `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":1}]}`

	created, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{Name: "Openers", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, condition)}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	saved := testhelper.JSONOf(t, &created.Response.Condition)

	assert.JSONEq(t, condition, saved)
}
