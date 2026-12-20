package site_test

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	ht "github.com/ogen-go/ogen/http"
	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func TestSiteSegmentsPreviewCountsMatchingActiveContacts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	ctx := t.Context()

	// Dunder holds one contact (DunderPreviewTarget) with the distinctive custom field.

	def := `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"preview-pro"}}]}`
	res, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID)})
	require.NoError(t, err)
	assert.Equal(t, int32(1), res.Count)
}

// previewOne previews, in Dunder, a Condition of one leaf.
func previewOne(t *testing.T, c *siteapi.Client, leaf string) *siteapi.SitePreviewSegmentResult {
	t.Helper()
	out, err := tryPreviewOne(t, c, leaf)
	require.NoError(t, err)
	return out
}

// tryPreviewOne previews, in Dunder, a Condition of one leaf, for a test that expects the refusal.
func tryPreviewOne(t *testing.T, c *siteapi.Client, leaf string) (*siteapi.SitePreviewSegmentResult, error) {
	t.Helper()
	def := `{"kind":"group","combinator":"and","entries":[` + leaf + `]}`
	// test writes: the Segment preview is the operation under test: every caller asserts the count it reads or the refusal of a test that does not fit
	return c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID)})
}

func TestSiteSegmentsPreviewEventCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	// DunderEventPreview signed up a day ago; no other Dunder contact did.
	once := previewOne(t, c, `{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":1,"withinDays":30}`)
	twice := previewOne(t, c, `{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":2,"withinDays":30}`)

	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 1}, once)
	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 0}, twice, "one signup is not two")
}

func TestSiteSegmentsPreviewRefusesReservedCustomerAction(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, err := tryPreviewOne(t, c, `{"kind":"group","combinator":"or","not":true,"entries":[{"kind":"event","selection":{"kind":"customer","action":" Contact.Consent_Superseded "},"operator":"atMost","times":0}]}`)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/condition/entries/0/entries/0/selection")
}

func TestSiteSegmentsPreviewRefusesWrongTypeInNegatedSystemEventFilter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, err := tryPreviewOne(t, c, `{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"group","combinator":"or","not":true,"entries":[{"kind":"property","key":"tag","test":{"kind":"number","operator":"gt","value":2}}]}]}}`)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/condition/entries/0/filter/entries/0/entries/0/test")
}

func TestSiteSegmentsPreviewRefusesChannelOutsideTheSystemSelection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, err := tryPreviewOne(t, c, `{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email","sms"]},"operator":"atMost","times":0}`)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/condition/entries/0/selection")
}

// A count or a window outside the contract's range is refused at the edge (400); atLeast 0 is in
// range but the Condition refuses it (400): "not performed" is atMost 0.
func TestSiteSegmentsPreviewRefusesAnEventCountOutOfRange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, negative := tryPreviewOne(t, c, `{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atMost","times":-1}`)
	_, noWindow := tryPreviewOne(t, c, `{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":1,"withinDays":0}`)
	_, atLeastNone := tryPreviewOne(t, c, `{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":0}`)

	testhelper.SiteRefusal(t, negative, http.StatusBadRequest)
	testhelper.SiteRefusal(t, noWindow, http.StatusBadRequest)
	testhelper.SiteRefusal(t, atLeastNone, http.StatusBadRequest)
}

// A Segment stores a System event count and its selected Channel and reads it back.
func TestSiteSegmentsStoreAnEventCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	const def = `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":2,"withinDays":7}]}`
	sent := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)

	created, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "Opened twice", Condition: sent},
		siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	stored, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: created.ID})
	require.NoError(t, err)
	sentJSON, readJSON := testhelper.JSONOf(t, &sent), testhelper.JSONOf(t, &stored.Condition)

	assert.JSONEq(t, sentJSON, readJSON)
}

// A number test compares a number custom field and a moment test a datetime one: in Dunder,
// DunderPreviewTarget holds 12 seats and renewed two days ago.
func TestSiteSegmentsPreviewComparesNumbersAndDates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	monthAgo := time.Now().AddDate(0, 0, -30).UTC().Format(time.DateOnly)

	atLeastTen := previewOne(t, c, `{"kind":"customField","key":"seats","test":{"kind":"number","operator":"gte","value":10}}`)
	moreThanTwelve := previewOne(t, c, `{"kind":"customField","key":"seats","test":{"kind":"number","operator":"gt","value":12}}`)
	thisWeek := previewOne(t, c, `{"kind":"customField","key":"renews_at","test":{"kind":"withinLast","days":7}}`)
	beforeAMonthAgo := previewOne(t, c, `{"kind":"customField","key":"renews_at","test":{"kind":"moment","operator":"before","day":"`+monthAgo+`"}}`)

	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 1}, atLeastTen)
	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 0}, moreThanTwelve)
	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 1}, thisWeek)
	assert.Equal(t, &siteapi.SitePreviewSegmentResult{Count: 0}, beforeAMonthAgo)
}

// Each test fits a field type: a number test on a string field, a withinLast test on a number
// field, contains on a number field and eq on a datetime field are refused (400); a window of no
// days is refused at the edge (400).
func TestSiteSegmentsPreviewRefusesATestThatDoesNotFit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, numberOnText := tryPreviewOne(t, c, `{"kind":"customField","key":"plan","test":{"kind":"number","operator":"gt","value":1}}`)
	_, dateOnNumber := tryPreviewOne(t, c, `{"kind":"customField","key":"seats","test":{"kind":"withinLast","days":7}}`)
	_, containsOnNumber := tryPreviewOne(t, c, `{"kind":"customField","key":"seats","test":{"kind":"text","operator":"contains","value":"1"}}`)
	_, eqOnDatetime := tryPreviewOne(t, c, `{"kind":"customField","key":"renews_at","test":{"kind":"text","operator":"eq","value":"x"}}`)
	_, noDays := tryPreviewOne(t, c, `{"kind":"customField","key":"renews_at","test":{"kind":"withinLast","days":0}}`)

	testhelper.SiteRefusal(t, numberOnText, http.StatusBadRequest)
	testhelper.SiteRefusal(t, dateOnNumber, http.StatusBadRequest)
	testhelper.SiteRefusal(t, containsOnNumber, http.StatusBadRequest)
	testhelper.SiteRefusal(t, eqOnDatetime, http.StatusBadRequest)
	testhelper.SiteRefusal(t, noDays, http.StatusBadRequest)
}

// A Custom field test reads its operand as the field's type: in Dunder, seats is a number, and
// DunderPreviewTarget's is 12. The preview counts by the rule a send uses (ADR 0247), and an
// operand the type does not read is refused (400), naming the leaf's field.
func TestSiteSegmentsPreviewReadsACustomFieldTestAsTheFieldsType(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	seats := func(op, value string) string {
		return `{"kind":"customField","key":"seats","test":{"kind":"text","operator":"` + op + `","value":"` + value + `"}}`
	}

	plain := previewOne(t, c, seats("eq", "12"))
	fraction := previewOne(t, c, seats("eq", "12.0"))
	other := previewOne(t, c, seats("eq", "13"))
	negated := previewOne(t, c, `{"kind":"group","combinator":"and","not":true,"entries":[`+seats("eq", "12")+`]}`)
	_, wrong := tryPreviewOne(t, c, seats("eq", "twelve"))

	assert.Equal(t, int32(1), plain.Count)
	assert.Equal(t, plain.Count, fraction.Count, "12 and 12.0 are one number")
	assert.Equal(t, int32(0), other.Count)
	assert.Equal(t, int32(8), negated.Count, "a negated group is the nine Contacts of Dunder but the one the test holds for")
	testhelper.SiteRefusal(t, wrong, http.StatusBadRequest)
}

// refusedWith reports whether err is a refusal of the site answered with status.
func refusedWith(err error, status int) bool {
	refused, ok := errors.AsType[*siteapi.ProblemDetailsStatusCodeWithHeaders](err)
	return ok && refused.StatusCode == status
}

// A Custom field lists, per typed test, the operators a Condition's test of it takes, and a
// Condition takes exactly those: in Dunder, plan is a string, seats a number and renews_at a
// datetime field.
func TestSiteCustomFieldsListTheTestsAConditionTakes(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	listed, err := c.SiteCustomFieldsList(t.Context(), siteapi.SiteCustomFieldsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID)})
	require.NoError(t, err)
	seats, found := lo.Find(listed.Items, func(f siteapi.SiteCustomFieldResource) bool { return f.Key == "seats" })
	require.True(t, found)

	assert.Equal(t, siteapi.CustomFieldConditionTests{
		Text:     []siteapi.TextOperator{siteapi.TextOperatorEq, siteapi.TextOperatorNeq},
		Number:   []siteapi.NumberOperator{siteapi.NumberOperatorGt, siteapi.NumberOperatorGte, siteapi.NumberOperatorLt, siteapi.NumberOperatorLte},
		Moment:   []siteapi.MomentOperator{},
		Presence: []siteapi.PresenceOperator{siteapi.PresenceOperatorSet},
	}, seats.ConditionTests, "a number field is compared by a number test, its text by eq and neq, never by contains")
	for _, f := range listed.Items {
		for _, test := range everyTest() {
			_, err := tryPreviewOne(t, c, `{"kind":"customField","key":"`+f.Key+`","test":`+test.json+`}`)
			assert.Equal(t, !test.listed(f.ConditionTests), refusedWith(err, http.StatusBadRequest), "%s on the %s field %s", test.json, f.Type, f.Key)
		}
	}
}

// typedTest is a test of a Custom field as JSON, and whether a listing names it.
type typedTest struct {
	json   string
	listed func(siteapi.CustomFieldConditionTests) bool
}

// everyTest is a test of every operator of every typed test.
func everyTest() []typedTest {
	var out []typedTest
	// The operand "1" is one each Dunder field that takes a text test reads (a string and a number
	// field), so a refusal is the test's, never the operand's.
	for _, op := range siteapi.TextOperator("").AllValues() {
		out = append(out, typedTest{`{"kind":"text","operator":"` + string(op) + `","value":"1"}`,
			func(l siteapi.CustomFieldConditionTests) bool { return slices.Contains(l.Text, op) }})
	}
	for _, op := range siteapi.NumberOperator("").AllValues() {
		out = append(out, typedTest{`{"kind":"number","operator":"` + string(op) + `","value":1}`,
			func(l siteapi.CustomFieldConditionTests) bool { return slices.Contains(l.Number, op) }})
	}
	for _, op := range siteapi.MomentOperator("").AllValues() {
		out = append(out, typedTest{`{"kind":"moment","operator":"` + string(op) + `","day":"2026-01-02"}`,
			func(l siteapi.CustomFieldConditionTests) bool { return slices.Contains(l.Moment, op) }})
	}
	for _, op := range siteapi.PresenceOperator("").AllValues() {
		out = append(out, typedTest{`{"kind":"presence","operator":"` + string(op) + `"}`,
			func(l siteapi.CustomFieldConditionTests) bool { return slices.Contains(l.Presence, op) }})
	}
	return append(out, typedTest{`{"kind":"withinLast","days":7}`,
		func(l siteapi.CustomFieldConditionTests) bool { return l.WithinLast }})
}

// A Segment stores number and moment tests as they were sent and reads them back.
func TestSiteSegmentsStoreNumberAndMomentTests(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	ctx := t.Context()
	const def = `{"kind":"group","combinator":"and","entries":[` +
		`{"kind":"customField","key":"seats","test":{"kind":"number","operator":"lte","value":2.5}},` +
		`{"kind":"customField","key":"renews_at","test":{"kind":"moment","operator":"after","day":"2026-01-02"}},` +
		`{"kind":"customField","key":"renews_at","test":{"kind":"withinLast","days":30}}]}`
	sent := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)

	created, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "Small and renewing", Condition: sent},
		siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID)})
	require.NoError(t, err)
	stored, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DunderID), SegmentId: created.ID})
	require.NoError(t, err)
	sentJSON, readJSON := testhelper.JSONOf(t, &sent), testhelper.JSONOf(t, &stored.Condition)

	assert.JSONEq(t, sentJSON, readJSON)
}

func TestSiteSegmentsPreviewRejectsInvalidDefinition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteSegmentsCreateRejectsInvalidRuleDefinition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Bad rule",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteSegmentsCreateAndUpdateShareValidation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	bad := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`)

	// Create rejects a bad definition.
	_, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Bad", Condition: bad,
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(bad)},
		siteapi.SiteSegmentsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentActiveID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// rawBody replaces the encoded request body with a literal JSON document, so a
// test can send what the typed client cannot express (an explicit null).
type rawBody struct {
	inner ht.Client
	body  string
}

func (r rawBody) Do(req *http.Request) (*http.Response, error) {
	req.Body = io.NopCloser(strings.NewReader(r.body))
	req.ContentLength = int64(len(r.body))
	return r.inner.Do(req)
}

// A Segment is always a Condition: the contract types condition as a non-nullable
// group, so the server rejects an explicit JSON null at the edge (400 from the
// generated request validation) and leaves the stored Condition untouched. An absent
// key keeps the stored Condition.
func TestSiteSegmentsUpdateContractRejectsNullCondition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentActiveID)}
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	stored, err := reader.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams(params))
	require.NoError(t, err)

	raw := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		return rawBody{inner: inner, body: `{"revision": 1, "condition": null}`}
	})
	_, err = raw.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{}, params)
	bad := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.NewOptInt32(http.StatusBadRequest), bad.Status)

	// Absent condition still updates the name and keeps the Condition.
	updated, err := reader.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed")}, params)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Name)
	assert.Equal(t, stored.Condition, updated.Condition)
}

// With a channel the preview also says how many of the matching contacts a Broadcast there would
// take: on Telegram those with an eligible Binding on the routed Integration, not every contact.
// Duff's bot has two Contacts bound, one of them in two chats.
func TestSiteSegmentsPreviewCountsTheRecipientsOfATelegramBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)

	res, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Channel:       siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelTelegram),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationDuffTelegramID)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DuffID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewOptInt32(2), res.Recipients, "the two bound Contacts, whatever the chats each has")
	assert.Equal(t, int32(13), res.Count, "every Contact of Duff matches, the two bound ones among them")
}

// A Topic narrows the recipients as the Broadcast's own audience does (ADR 0276): the one Duff
// Contact bound in the chat that left the Topic is not counted, and without the Topic both are.
func TestSiteSegmentsPreviewLeavesOutWhoLeftTheBroadcastsTopic(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	// test writes: the opt-out of the Topic by the chat of the Contact bound in one chat is the state the preview reads
	env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.DuffID).SetDestination("77003").SetChannel(channels.Telegram).
		SetSendingSource(sendingsource.KindTopic).SetTopicID(fixtures.TopicDuffID).ExecX(t.Context())
	preview := func(topic siteapi.OptNilEntityId) *siteapi.SitePreviewSegmentResult {
		res, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
			Channel:       siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelTelegram),
			IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationDuffTelegramID)),
			TopicId:       topic,
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.DuffID)})
		require.NoError(t, err)
		return res
	}

	without := preview(siteapi.OptNilEntityId{})
	under := preview(siteapi.NewOptNilEntityId(idStr(fixtures.TopicDuffID)))

	assert.Equal(t, siteapi.NewOptInt32(2), without.Recipients)
	assert.Equal(t, siteapi.NewOptInt32(1), under.Recipients, "the Contact who left the Topic is not a recipient")
}

func TestSiteSegmentsPreviewLeavesRecipientsOutWithoutAChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	res := previewOne(t, c, `{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"preview-pro"}}`)

	assert.False(t, res.Recipients.Set)
}

// Under a dont_track default nobody granted tracking in Acme, so a count of opens is unknown for
// every Contact with an address: the preview leaves them out and says how many, and a Contact
// without one keeps its answer (ADR 0123).
func TestSiteSegmentsPreviewReportsTheContactsLeftOutForUnknownEngagement(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	preview := func(def string) *siteapi.SitePreviewSegmentResult {
		t.Helper()
		res, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err)
		return res
	}
	const unengaged = `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atMost","times":0,"withinDays":90}]}`
	const engaged = `{"kind":"group","combinator":"and","not":true,"entries":[{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atMost","times":0,"withinDays":90}]}`
	const withAddress = `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"presence","operator":"set"}}]}`
	const everyone = `{"kind":"group","combinator":"and","entries":[]}`
	tracked := preview(unengaged)
	_, err := setEngagementTrackingDefault(t, c, siteapi.EngagementTrackingDecisionDontTrack)
	require.NoError(t, err)

	untracked, negated, addressed, all := preview(unengaged), preview(engaged), preview(withAddress), preview(everyone)

	assert.Zero(t, tracked.UnknownEngagement, "everyone is tracked by default")
	assert.Equal(t, addressed.Count, untracked.UnknownEngagement, "every Contact with an address is left out")
	assert.Equal(t, untracked.UnknownEngagement, negated.UnknownEngagement, "and its negation leaves them out too")
	assert.Equal(t, all.Count, untracked.Count+negated.Count+untracked.UnknownEngagement, "matched, not matched and left out are everyone")
}
