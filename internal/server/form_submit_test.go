package server_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestFormHostAcceptsTheDisplayedVersionOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	formID := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormAcmeGraceID)
	in := &siteapi.SiteOnsiteFormInput{
		Name: "Form under test",
		Definition: siteapi.SiteOnsiteFormDefinition{
			Title: "Join the newsletter", Audience: siteapi.SiteOnsiteFormAudienceEveryone,
			Email: siteapi.NewOptBool(true), FirstName: siteapi.NewOptBool(true),
			PermissionStatement: siteapi.NewOptString("Allow engagement tracking"),
		},
	}
	// test writes: the initial publication provides the version already on screen when the form changes.
	_, err := actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)

	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	post := func(key, filling, visitor, email string, corruptProof bool) *httptest.ResponseRecorder {
		t.Helper()
		return submitDisplayedForm(t, env, formID, version, key, filling, visitor, email, corruptProof)
	}

	require.Equal(t, http.StatusBadRequest, post(fixtures.AcmeCollectKey, "filling-invalid-email", "", "invalid email", false).Code)
	require.Equal(t, http.StatusBadRequest, post(fixtures.AcmeCollectKey, "filling-invalid-proof", "", "proof@example.com", true).Code)
	require.Equal(t, http.StatusNotFound, post(fixtures.GlobexCollectKey, "filling-other-workspace", "", "workspace@example.com", false).Code)

	// Publishing a new version does not replace the fields or permission statement already on screen.
	in.Definition.PermissionStatement = siteapi.NewOptString("Replacement permission statement")
	// test writes: the old display must keep using its disclosure after this draft goes live.
	draft, err := actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	// test writes: the replacement starts the first grace period on the controlled clock.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)

	clock.Advance(time.Hour - time.Second)
	accepted := post(fixtures.AcmeCollectKey, "filling-without-tracker", "", "visitor@example.com", false)
	require.Equal(t, http.StatusNoContent, accepted.Code, accepted.Body.String())
	require.Equal(t, http.StatusNoContent, post(fixtures.AcmeCollectKey, "filling-without-tracker", "", "visitor@example.com", false).Code)

	knownDevice := "form-known-device"
	// test writes: the test exercises a browser that submits after it already identified a different contact.
	_, err = env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorId: knownDevice, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, post(fixtures.AcmeCollectKey, "filling-known-visitor", knownDevice, "second@example.com", false).Code)
	require.Equal(t, http.StatusNoContent, post(fixtures.AcmeCollectKey, "filling-anonymous-visitor", "form-anonymous-device", "third@example.com", false).Code)
	// test writes: the later event reveals which contact the visitor remains bound to after the form submission.
	err = env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorId: knownDevice, Action: "after_form"}},
	})
	require.NoError(t, err)

	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-at-deadline", "", "deadline@closed.example", false).Code)
	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-after-deadline", "", "expired@closed.example", false).Code)

	all := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{"visitor@example.com", "second@example.com", "third@example.com"},
		lo.Map(all, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assert.Empty(t, all[0].VisitorID)
	assert.Equal(t, version, all[0].Properties["versionId"])
	assert.Equal(t, "Allow engagement tracking", all[0].Properties["permissionStatement"])
	assert.Equal(t, false, all[0].Properties["permission"])
	assert.Empty(t, all[1].VisitorID)
	assert.Equal(t, "form-anonymous-device", all[2].VisitorID)
	tracked := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	after, found := lo.Find(tracked, func(ev *events.CollectedEvent) bool { return ev.Action == "after_form" })
	require.True(t, found)
	assert.EqualValues(t, fixtures.ContactAliceID, after.ContactID)

	version = displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	// test writes: the deactivation itself starts the grace period being checked.
	_, err = actor.SiteOnsiteFormsDeactivate(t.Context(), siteapi.SiteOnsiteFormsDeactivateParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "deactivation stops new displays")
	clock.Advance(30 * time.Minute)
	in.Definition.FirstName = siteapi.NewOptBool(false)
	// test writes: editing a deactivated form midway through its grace must preserve the original deadline.
	draft, err = actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	// Publishing the draft replaces an already-inactive version and preserves its earlier deadline.
	clock.Advance(29*time.Minute + 59*time.Second)
	// test writes: publishing the new draft must also preserve the inactive version’s deadline.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	accepted = post(fixtures.AcmeCollectKey, "filling-after-deactivation", "", "deactivated@example.com", false)
	require.Equal(t, http.StatusNoContent, accepted.Code, accepted.Body.String())
	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-after-edit", "", "after-edit@closed.example", false).Code)
	all = testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{"visitor@example.com", "second@example.com", "third@example.com", "deactivated@example.com"},
		lo.Map(all, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assert.Equal(t, version, all[3].Properties["versionId"])
	assert.Equal(t, "Replacement permission statement", all[3].Properties["permissionStatement"])
	assert.Equal(t, "Form name", all[3].Properties["firstName"])

	// Create a second grace period by replacing the active version, then archive both versions.
	version = displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	in.Definition.FirstName = siteapi.NewOptBool(true)
	// test writes: this draft provides the replacement that opens a grace period before Archive.
	draft, err = actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	// test writes: the replacement puts the formerly live version in grace before the Archive.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	superseded, latest := version, displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, latest)
	require.NotEqual(t, latest, superseded)

	// test writes: Archive is the operation that revokes all in-flight submissions being checked.
	_, err = actor.SiteOnsiteFormsArchive(t.Context(), siteapi.SiteOnsiteFormsArchiveParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "archive stops new displays")
	refused := post(fixtures.AcmeCollectKey, "filling-after-archive", "", "archived@closed.example", false)
	require.Equal(t, http.StatusGone, refused.Code, refused.Body.String())
	assert.Contains(t, refused.Body.String(), "no longer accepting submissions")

	// test writes: Restore must leave the published version inactive and the grace period revoked.
	_, err = actor.SiteOnsiteFormsUnarchive(t.Context(), siteapi.SiteOnsiteFormsUnarchiveParams{WorkspaceId: workspace, ID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "restore leaves the form inactive")
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-restored-old", "", "restored-old@closed.example", false).Code)
	version = latest
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-restored-live", "", "restored-live@closed.example", false).Code)
	afterRestore := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	assert.Equal(t, all, afterRestore)

	tracking := testhelper.Module[*engagementtracking.Module](env)
	for _, email := range []string{"deadline@closed.example", "expired@closed.example", "after-edit@closed.example", "archived@closed.example", "restored-old@closed.example", "restored-live@closed.example"} {
		permission, err := tracking.Of(t.Context(), env.DB.Scoped(fixtures.AcmeID), channels.Email, email)
		require.NoError(t, err)
		assert.Equal(t, engagementtracking.ReadingDefault, permission.State, email)
	}
}

func TestFormHostRequestsEmailConfirmationWithoutEngagementConsent(t *testing.T) {
	env := testhelper.Setup(t)
	id := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)

	email := "form-confirmation@example.com"
	response := submitDisplayedForm(t, env, id, version, key, "filling-confirmed-opt-in", "", email, false)
	require.Equal(t, http.StatusNoContent, response.Code, response.Body.String())

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Equal(t, []string{email}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func getFormHost(t *testing.T, env *testhelper.TestEnv, path string, query url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+path+"?"+query.Encode(), nil))
}

func requireHiddenForm(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityId, reason string) {
	t.Helper()
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, id)
	require.Empty(t, version, reason)
}

func displayedFormVersion(t *testing.T, env *testhelper.TestEnv, key string, id siteapi.EntityId) string {
	t.Helper()
	config := getFormHost(t, env, "/forms/config", url.Values{"key": {key}})
	require.Equal(t, http.StatusOK, config.Code, config.Body.String())
	type displayed struct {
		ID      string `json:"id"`
		Version string `json:"version"`
	}
	var state struct {
		Forms []displayed `json:"forms"`
	}
	require.NoError(t, json.Unmarshal(config.Body.Bytes(), &state))
	selected, _ := lo.Find(state.Forms, func(form displayed) bool { return form.ID == string(id) })
	return selected.Version
}

func submitDisplayedForm(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityId, version, key, filling, visitor, email string, corruptProof bool) *httptest.ResponseRecorder {
	t.Helper()
	query := url.Values{"key": {key}, "id": {string(id)}, "version": {version}, "submissionId": {filling}}
	challengeResponse := getFormHost(t, env, "/forms/challenge", query)
	require.Equal(t, http.StatusOK, challengeResponse.Code, challengeResponse.Body.String())
	proof := solveFormChallenge(t, challengeResponse.Body.Bytes())
	if corruptProof {
		proof["signature"] = "invalid"
	}
	body, err := json.Marshal(map[string]any{
		"key": key, "id": id, "version": version, "submissionId": filling,
		"visitorId": visitor, "email": email, "firstName": "Form name", "proof": proof,
		"permission": strings.HasSuffix(email, "@closed.example"),
	})
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, env.AppURL+"/forms/submit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(req)
}

func solveFormChallenge(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var proof map[string]any
	require.NoError(t, json.Unmarshal(body, &proof))
	for i := 0; i <= int(proof["maxNumber"].(float64)); i++ {
		hash := sha256.Sum256([]byte(fmt.Sprint(proof["salt"]) + strconv.Itoa(i)))
		if hex.EncodeToString(hash[:]) == proof["challenge"] {
			proof["number"] = i
			delete(proof, "maxNumber")
			return proof
		}
	}
	t.Fatal("the Form host returned a challenge with no solution")
	return nil
}
