package rules_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

const testSigner = "dGVzdC1zZWNyZXQ="

const hookURL = "https://hooks.example.com/services/T000/B000/secret-path"

// newHTTPRule creates a Rule with one HTTP Action, for the test of the Create that stores it sealed.
func newHTTPRule(t *testing.T, env *testhelper.TestEnv, m *rules.Module) (id int64, actionID string) {
	t.Helper()
	// test writes: the Create under test: an HTTP Action is stored sealed
	r, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), rules.CreateInput{
		Name:          "Call the hook",
		TriggerEvents: testhelper.RuleMatchers("rule_http"),
		Actions: []ruleaction.Action{{
			Type: ruleaction.HTTP,
			URL:  hookURL, Body: `{"email":"{{ email }}"}`,
			Headers: []httpspec.Header{{Name: "Authorization", Value: "Bearer hunter2"}}, Secret: testSigner,
		}},
	})
	require.NoError(t, err)
	stored := draftOf(t, r).Actions
	types := lo.Map(stored, func(a ruleaction.Action, _ int) ruleaction.Type { return a.Type })
	require.Equal(t, []ruleaction.Type{ruleaction.HTTP}, types)
	return r.ID, stored[0].ID
}

func TestAnHTTPActionIsStoredSealed(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)

	id, _ := newHTTPRule(t, env, m)

	r, err := m.Get(t.Context(), scoped.New(env.DB, fixtures.AcmeID), id)
	require.NoError(t, err)
	stored := draftOf(t, r).Actions
	document := testhelper.Document(t, stored)
	for _, secret := range []string{hookURL, "hooks.example.com", "hunter2", testSigner} {
		assert.NotContains(t, document, secret, "the stored Actions hold only ciphertext")
	}
	opened, err := m.OpenHTTP(stored[0])
	require.NoError(t, err)
	assert.Equal(t, hookURL, opened.URL)
	assert.Equal(t, map[string]string{"Authorization": "Bearer hunter2"}, opened.Headers)
	assert.Equal(t, testSigner, opened.Secret)
}

// draftOf is the Rule's draft, which a test that just wrote it expects.
func draftOf(t *testing.T, r *ent.Rule) *ent.RuleVersion {
	t.Helper()
	_, draft := versioneddefinition.LiveAndDraft(r)
	require.NotNil(t, draft)
	return draft
}

// The edit is a new draft above the published version, and the http Action keeps what the live
// version holds.
func TestEditingAnHTTPActionKeepsWhatIsNotResent(t *testing.T) {
	const actionID = "01J00000000000000000000001" // the Action of RuleOrRulesHook, whose live version holds the URL, header and secret below
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	s := scoped.New(env.DB, fixtures.OrRulesID)
	id := int64(fixtures.RuleOrRulesHookID)

	// test writes: the Update under test: an edit that resends only the body is a new draft above the live version, which keeps the URL, header and secret
	r, err := m.Update(t.Context(), s, id, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(t.Context(), t, s, id)), Actions: &[]ruleaction.Action{{
		Type: ruleaction.HTTP, ID: actionID,
		Body: `{"changed":true}`, Headers: []httpspec.Header{{Name: "Authorization"}},
	}}})

	require.NoError(t, err)
	stored := draftOf(t, r).Actions
	ids := lo.Map(stored, func(a ruleaction.Action, _ int) string { return a.ID })
	require.Equal(t, []string{actionID}, ids)
	opened, err := m.OpenHTTP(stored[0])
	require.NoError(t, err)
	assert.Equal(t, hookURL, opened.URL)
	assert.Equal(t, "Bearer hunter2", opened.Headers["Authorization"])
	assert.Equal(t, testSigner, opened.Secret)
	assert.JSONEq(t, `{"changed":true}`, stored[0].Body)
}

func TestAnInvalidHTTPActionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	cases := map[string]ruleaction.Action{
		"no url":                  {Type: ruleaction.HTTP, Body: `{}`},
		"not http":                {Type: ruleaction.HTTP, URL: "ftp://example.com", Body: `{}`},
		"a body that is not JSON": {Type: ruleaction.HTTP, URL: hookURL, Body: `not json`},
		"a reserved header":       {Type: ruleaction.HTTP, URL: hookURL, Body: `{}`, Headers: []httpspec.Header{{Name: "Host", Value: "x"}}},
		"an empty secret":         {Type: ruleaction.HTTP, URL: hookURL, Body: `{}`, Secret: "whsec_"},
	}
	for name, a := range cases {
		t.Run(name, func(t *testing.T) {
			// test writes: the Create under test: it refuses an invalid HTTP Action
			_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), rules.CreateInput{
				Name: "Bad", TriggerEvents: testhelper.RuleMatchers("rule_http"), Actions: []ruleaction.Action{a},
			})
			assert.ErrorIs(t, err, rules.ErrInvalid)
		})
	}
}
