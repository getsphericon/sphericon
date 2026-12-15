package jobs_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Set field and Notify steps reading the response an HTTP step kept (ADR 0125, ADR 0161).

// answering is a hook that answers every call with a 200 and body.
type answering string

func (a answering) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(a))), Header: http.Header{}}, nil
}

func fromHTTP(name, key string) ruleaction.Value {
	return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceHttp, Name: name, Key: key}
}

func shopStep() automationstep.Step {
	return automationstep.New(automationstep.HTTP{Name: "shop", URL: "https://example.com/coupon", Body: `{}`})
}

// callShop makes the call of the HTTP step the Enrollment stands on, the shop answering body, and
// runs the Steps that follow.
func callShop(t *testing.T, env *testhelper.TestEnv, runID int64, body string) {
	t.Helper()
	stepper := automations.NewStepExecution(env.Bus, newMod(env, resolvingTo(nil)), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), noFence, env.Cipher, answering(body), time.Now)
	// test writes: ExecuteHTTP is the operation under test: it keeps the shop's answer for the Steps after it
	_, err := stepper.ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.ExecuteHTTPInput{
		RunID: runID, StepID: env.CurrentStepID(t, runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: time.Now()},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, automations.RunStepArgs{})
}

// A Set field after an HTTP step `shop` copies `coupon` from its response; a Notify names it, and
// one before the step renders it empty.
func TestASetFieldStepAndANotifyStepAfterAnHTTPStepReadItsResponse(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Shop",
		notifyStep(notifyMembers[:1], "Before: [{{ http.shop.body.coupon }}]"),
		shopStep(),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromHTTP("shop", "coupon")),
		notifyStep(notifyMembers[:1], "After: [{{ http.shop.body.coupon }}]"))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)
	runID := enrollmentOf(t, env, auto, contactID)
	callShop(t, env, runID, `{"coupon":"SAVE10"}`)

	got := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	setRecord := recordOfStep(t, env, runID, 2)
	outcome, skipped := lo.FromPtr(setRecord.Outcome), lo.FromPtr(setRecord.EffectSkipReason)
	assert.Equal(t, automationsteprecord.OutcomeDone, outcome)
	assert.Empty(t, skipped)
	assert.Equal(t, "SAVE10", got)
	texts := lo.Map(env.SystemMail.To(ownerAddress), func(m messaging.EmailMessage, _ int) string { return m.Text })
	says := func(part string) bool {
		return lo.ContainsBy(texts, func(text string) bool { return strings.Contains(text, part) })
	}
	assert.True(t, says("Before: []"), "nothing kept yet renders empty")
	assert.True(t, says("After: [SAVE10"), "the kept coupon")
}

// A response without the property records no_property and the Enrollment moves on.
func TestASetFieldStepOfAnHTTPResponseWithoutThePropertyIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Shop", shopStep(),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromHTTP("shop", "coupon")),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("kept")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)
	runID := enrollmentOf(t, env, auto, contactID)
	callShop(t, env, runID, `{"other":1}`)

	rec := recordOfStep(t, env, runID, 1)
	assert.Equal(t, automationsteprecord.EffectSkipReasonNoProperty, lo.FromPtr(rec.EffectSkipReason))
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "kept", plan)
}

// A Set field naming an HTTP step that comes after it, or none, is refused on save; a Rule still
// admits none.
func TestASetFieldStepNamingNoEarlierHTTPStepIsRefusedAtSave(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	save := func(steps ...automationstep.Step) error {
		// test writes: the Create under test
		_, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "Save", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}}, Steps: new(automationstep.Root(steps...)),
		})
		return err
	}
	set := setFieldStep(fixtures.CustomFieldAcmePlanKey, fromHTTP("shop", "coupon"))

	require.NoError(t, save(shopStep(), set))
	require.ErrorIs(t, save(set, shopStep()), automations.ErrInvalidStep, "the step comes after")
	require.ErrorIs(t, save(set), automations.ErrInvalidStep, "no such step")
	require.ErrorIs(t, save(setFieldStep(fixtures.CustomFieldAcmePlanKey, fromHTTP("", "coupon"))), automations.ErrInvalidStep, "no name")
}
