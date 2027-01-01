package external_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segment"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// segmentConditionNope names a Custom field Acme's Contacts do not have.
const segmentConditionNope = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`

// fakeExternalNewSegmentForm is a valid form of a new Segment of every Contact, its name filled from faker.
func fakeExternalNewSegmentForm(t *testing.T, faker *gofakeit.Faker) *externalapi.CreateSegmentInput {
	t.Helper()
	return &externalapi.CreateSegmentInput{
		Name:      externalapi.Name(faker.ProductName()),
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}
}

// segmentPreviewForm asks for the preview of the Condition of the leaves.
func segmentPreviewForm(t *testing.T, leaves ...string) *externalapi.PreviewSegmentInput {
	t.Helper()
	return &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[externalapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, leaves...)))}
}

// acmeSegmentNames are the names of the Segments Acme holds.
func acmeSegmentNames(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	names, err := env.Unscoped.Segment.Query().Where(segment.WorkspaceID(fixtures.AcmeID)).Select(segment.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

// The list holds the Workspace's live Segments, none of another Workspace's.
func TestExternalSegmentsList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	list, err := c.SegmentsList(t.Context(), externalapi.SegmentsListParams{PageSize: externalapi.NewOptInt32(100)})

	require.NoError(t, err)
	live, err := env.Unscoped.Segment.Query().Where(segment.WorkspaceID(fixtures.AcmeID), segment.ArchivedAtIsNil()).All(t.Context())
	require.NoError(t, err)
	stored := lo.Map(live, func(s *ent.Segment, _ int) string { return s.Name })
	names := lo.Map(list.Items, func(s externalapi.SegmentSummary, _ int) string { return s.Name })
	assert.ElementsMatch(t, stored, names)
}

func TestExternalSegmentsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	seg, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentID: entityIDString(fixtures.SegmentActiveID)})

	require.NoError(t, err)
	assert.Equal(t, fixtures.SegmentActiveName, seg.Response.Name)
}

// Create and update go through the segments module: a definition that does not fit the Contact
// schema is a 400.
func TestExternalSegmentsCreateRefusesADefinitionThatDoesNotFitTheContacts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	form := fakeExternalNewSegmentForm(t, gofakeit.New(1))
	form.Condition = testhelper.ConditionInput[externalapi.SegmentConditionInput](t, segmentConditionNope)
	before := acmeSegmentNames(t, env)

	_, err := c.SegmentsCreate(t.Context(), form, externalapi.SegmentsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	kept := acmeSegmentNames(t, env)
	assert.ElementsMatch(t, before, kept)
}

func TestExternalSegmentsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	form := fakeExternalNewSegmentForm(t, gofakeit.New(1))

	seg, err := c.SegmentsCreate(t.Context(), form, externalapi.SegmentsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, string(form.Name), seg.Response.Name)
	assert.Equal(t, externalapi.VersionNumber(1), seg.Response.Version)
	stored, err := env.Unscoped.Segment.Get(t.Context(), testhelper.Key(seg.Response.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, string(form.Name), stored.Name)
	assert.Equal(t, testhelper.ETag(stored.Revision), seg.ETag)
	kept := testhelper.Document(t, stored.Condition)
	sent := testhelper.JSONOf(t, &form.Condition)
	assert.JSONEq(t, sent, kept)
	versions := storedSegmentVersions(t, env, stored.ID)
	assert.Equal(t, []int{1}, versions)
}

func TestExternalSegmentsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentActiveID), IfMatch: testhelper.ETag(1)}

	updated, err := c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Pros 2")}, params)

	require.NoError(t, err)
	assert.Equal(t, "Pros 2", updated.Response.Name)
	stored, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentActiveID)
	require.NoError(t, err)
	assert.Equal(t, "Pros 2", stored.Name)
	assert.Equal(t, testhelper.ETag(stored.Revision), updated.ETag)
}

func TestExternalSegmentsUpdateRefusesADefinitionThatDoesNotFitTheContacts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentActiveID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[externalapi.SegmentConditionInput](t, segmentConditionNope))}
	before, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentActiveID)
	require.NoError(t, err)

	_, err = c.SegmentsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	kept, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentActiveID)
	require.NoError(t, err)
	assert.Equal(t, before.Condition, kept.Condition)
	assert.Equal(t, int64(1), kept.Revision)
}

// With a Channel the preview also counts the Recipients a Broadcast there would take now (ADR
// 0149): of Reach's four paying Contacts one is suppressed and another unsubscribed from
// broadcasts. Without a Channel it answers the match alone.
func TestExternalSegmentsPreviewCountsTheRecipientsOfABroadcast(t *testing.T) {
	for name, tc := range map[string]struct {
		channel    externalapi.OptBroadcastChannel
		recipients externalapi.OptInt32
	}{
		"for email":       {externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail), externalapi.NewOptInt32(2)},
		"with no Channel": {externalapi.OptBroadcastChannel{}, externalapi.OptInt32{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			form := &externalapi.PreviewSegmentInput{
				Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"or","entries":[
					{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}},
					{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"team"}}]}`)),
				Channel: tc.channel,
			}

			preview, err := c.SegmentsPreview(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, int32(4), preview.Count)
			assert.Equal(t, tc.recipients, preview.Recipients)
		})
	}
}

// An event count leaf is evaluated. Liam did rule_url three times yesterday; with no window it
// counts every Event, all kept (ADR 0215).
func TestExternalSegmentsPreviewCountsEvents(t *testing.T) {
	for name, tc := range map[string]struct {
		leaf  string
		count int32
	}{
		"at least three in a week": {`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":3,"withinDays":7}`, 1},
		"at least four ever":       {`{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":4}`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)

			preview, err := c.SegmentsPreview(t.Context(), segmentPreviewForm(t, emailIs(t, fixtures.ContactLiamEmail), tc.leaf))

			require.NoError(t, err)
			assert.Equal(t, &externalapi.PreviewSegmentResult{Count: tc.count}, preview)
		})
	}
}

// A leaf is evaluated against the field's type, and one the Condition refuses is a 400: Acme's
// courses_completed is a number and plan a string.
func TestExternalSegmentsPreviewRefusesALeafThatDoesNotFit(t *testing.T) {
	for name, leaf := range map[string]string{
		"an event count of none":    `{"kind":"event","selection":{"kind":"customer","action":"rule_url"},"operator":"atLeast","times":0}`,
		"a number test on a string": `{"kind":"customField","key":"plan","test":{"kind":"number","operator":"gte","value":3}}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)

			_, err := c.SegmentsPreview(t.Context(), segmentPreviewForm(t, leaf))

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
	}
}

// Acme's courses_completed is a number, and a number test on it fits: Liam completed three.
func TestExternalSegmentsPreviewTakesANumberTestOnANumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)
	form := segmentPreviewForm(t, emailIs(t, fixtures.ContactLiamEmail), `{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"gte","value":3}}`)

	preview, err := c.SegmentsPreview(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
}

// A Condition is stored and answered as it was sent: an event count, one with a filter over a list,
// a number test, and a test of an open, whose caveat is the confidence of the figures and the
// description of email.opened, not a refusal (ADR 0189).
func TestExternalSegmentsCreateStoresTheConditionAsSent(t *testing.T) {
	for name, condition := range map[string]string{
		"an event count": `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atMost","times":0,"withinDays":30}]}`,
		"an event count with a list filter": `{"kind":"group","combinator":"and","entries":[
			{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":2,"withinDays":7,
			 "filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
					{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
					{"kind":"group","combinator":"or","not":true,"entries":[
						{"kind":"property","key":"quantity","test":{"kind":"number","operator":"lte","value":1}}
					]}
				]}}}
			]}}
		]}`,
		"a number test":      `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"lt","value":1.5}}]}`,
		"a test of an open":  `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":1}]}`,
		"a state of texting": `{"kind":"group","combinator":"and","entries":[{"kind":"channelState","channel":"sms","operator":"is","states":["may_receive"]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
			form := fakeExternalNewSegmentForm(t, gofakeit.New(1))
			form.Condition = testhelper.ConditionInput[externalapi.SegmentConditionInput](t, condition)

			created, err := c.SegmentsCreate(t.Context(), form, externalapi.SegmentsCreateParams{})

			require.NoError(t, err)
			answered := testhelper.JSONOf(t, &created.Response.Condition)
			assert.JSONEq(t, condition, answered)
			stored, err := env.Unscoped.Segment.Get(t.Context(), testhelper.Key(created.Response.ID))
			require.NoError(t, err)
			kept := testhelper.Document(t, stored.Condition)
			assert.JSONEq(t, condition, kept)
		})
	}
}

// Another tenant's Segment is invisible and immutable through this token.
func TestExternalSegmentsWorkspaceIsolation(t *testing.T) {
	foreign := entityIDString(fixtures.SegmentGlobexID)
	for name, call := range map[string]func(*testing.T, *externalapi.Client) error{
		"reading": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentID: foreign})
			return err
		},
		"editing": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("pwned")},
				externalapi.SegmentsUpdateParams{SegmentID: foreign, IfMatch: testhelper.ETag(1)})
			return err
		},
		"archiving": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{SegmentID: foreign})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)

			err := call(t, c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			kept, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentGlobexID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.SegmentGlobexName, kept.Name)
			assert.Nil(t, kept.ArchivedAt)
		})
	}
}

// The "can be texted" condition is accepted on /api: a preview counts a phone only once its consent
// is recorded. Acme's Texter has none recorded; of Vantage's phones one may receive and one waits for
// its confirmation.
func TestExternalSegmentsPreviewCountsWhoCanBeTexted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
	form := segmentPreviewForm(t, `{"kind":"channelState","channel":"sms","operator":"is","states":["may_receive"]}`)

	preview, err := c.SegmentsPreview(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 1}, preview)
}

func TestExternalSegmentsPreviewCountsNoPhoneWithoutItsConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)
	form := segmentPreviewForm(t, emailIs(t, fixtures.ContactTexterEmail), `{"kind":"channelState","channel":"sms","operator":"is","states":["may_receive"]}`)

	preview, err := c.SegmentsPreview(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, &externalapi.PreviewSegmentResult{Count: 0}, preview)
}

// A refusal of tracking leaves its Contact out of a count of clicks, either way, and the preview
// says so (ADR 0123). TrackOff: Alice refused tracking, Bob granted it and three recorded nothing,
// so the three who never clicked, none who did and the two left out are its five Contacts.
func TestExternalSegmentsPreviewLeavesOutAContactWhoRefusedTracking(t *testing.T) {
	for name, tc := range map[string]struct {
		not            bool
		count, unknown int32
	}{
		"the count":    {false, 3, 2},
		"its negation": {true, 0, 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TrackOffID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			condition := testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atMost","times":0,"withinDays":90}]}`)
			condition.Not = externalapi.NewOptBool(tc.not)

			preview, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(condition)})

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
			assert.Equal(t, tc.unknown, preview.UnknownEngagement)
		})
	}
}

// emailIs is the Condition leaf that the Contact's email is email.
func emailIs(t *testing.T, email string) string {
	t.Helper()
	return testhelper.JSONOf(t, &externalapi.AttributeLeafInput{
		Kind: externalapi.AttributeLeafInputKindAttribute, Attribute: externalapi.ContactAttributeEmail,
		Test: externalapi.AttributeTestInput{OneOf: externalapi.NewTextTestInputAttributeTestInputSum(externalapi.TextTestInput{
			Kind: externalapi.TextTestInputKindText, Operator: externalapi.TextOperatorEq, Value: email,
		})},
	})
}
