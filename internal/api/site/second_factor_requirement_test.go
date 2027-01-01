package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Umbrella's requirement started 2026-03-01: Rita's Membership predates it (grace
// ends 2026-03-08), Nina joined 2026-03-05 (grace ends 2026-03-12). Fixture times
// are UTC.
var (
	ritaGraceEnds = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC).Add(7 * 24 * time.Hour)
	ninaGraceEnds = time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC).Add(7 * 24 * time.Hour)
)

func requirementEnv(t *testing.T, at time.Time) *testhelper.TestEnv {
	t.Helper()
	c := testhelper.NewClock(at)
	return testhelper.Setup(t, testhelper.WithClock(c.Now))
}

// requireSecondFactor switches the Workspace's Two-factor requirement on as c.
func requireSecondFactor(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteSecondFactorRequirementResource {
	t.Helper()
	// test writes: requiring the second factor is the operation under test of every caller: they assert its answer and its grace, the mail it sends to the Users without a Second factor, or the refusal of a withheld Owner
	res, err := c.SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return res
}

// liftRequirement switches the Workspace's Two-factor requirement off as c.
func liftRequirement(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteSecondFactorRequirementResource {
	t.Helper()
	res, err := tryLiftRequirement(t, c, workspaceID)
	require.NoError(t, err)
	return res
}

// tryLiftRequirement asks to switch the Workspace's Two-factor requirement off as c, for a test
// that expects the refusal.
func tryLiftRequirement(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) (*siteapi.SiteSecondFactorRequirementResource, error) {
	t.Helper()
	// test writes: lifting the requirement is the operation under test: every caller asserts its answer or its refusal
	return c.SiteWorkspacesLiftSecondFactorRequirement(t.Context(), siteapi.SiteWorkspacesLiftSecondFactorRequirementParams{WorkspaceID: workspaceID})
}

func workspaceOf(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) siteapi.SiteWorkspaceResource {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	for i := range list {
		if list[i].ID == workspaceID {
			return list[i]
		}
	}
	require.Failf(t, "workspace not listed", "%s", workspaceID)
	return siteapi.SiteWorkspaceResource{}
}

// siteGet sends a GET as the fixture user and returns the status and the body.
func siteGet(t *testing.T, env *testhelper.TestEnv, email, path string) (status int, body []byte) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	token := env.SiteToken(t, email, nil)
	req.AddCookie(testhelper.RequestCookie("JWT", token))
	rec := env.Serve(req)
	return rec.Code, rec.Body.Bytes()
}

// problemCode is the `code` of an RFC 7807 problem body.
func problemCode(t *testing.T, body []byte) string {
	t.Helper()
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(body, &problem))
	return problem.Code
}

func TestOwnerAndAdminSwitchTheRequirementAndAMemberCannot(t *testing.T) {
	at := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	c := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	w := requireSecondFactor(t, john, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.True(t, time.Time(w.SecondFactorRequiredAt.Value).Equal(at))
	read := workspaceOf(t, john, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.True(t, time.Time(read.SecondFactorGraceEndsAt.Value).Equal(at.Add(7*24*time.Hour)),
		"an existing Membership gets 7 days from the requirement's start")
	assert.True(t, time.Time(w.SecondFactorRequirementGraceEndsAt.Value).Equal(at.Add(7*24*time.Hour)),
		"the members there at the requirement's start have 7 days from it")

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	e := entries[0]
	assert.Equal(t, int64(fixtures.AcmeID), e.WorkspaceID)
	assert.Contains(t, e.Diff, "second_factor_required_at")

	// Switching it on again keeps the start, so no one's grace restarts.
	c.Set(at.Add(48 * time.Hour))
	again := requireSecondFactor(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.True(t, time.Time(again.SecondFactorRequiredAt.Value).Equal(at))
	assert.True(t, time.Time(again.SecondFactorRequirementGraceEndsAt.Value).Equal(at.Add(7*24*time.Hour)))
	afterRepeat := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, entries, afterRepeat, "switching it on again records nothing")

	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err := tryLiftRequirement(t, mary, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = tryLiftRequirement(t, oscar, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	cleared, err := tryLiftRequirement(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	require.NoError(t, err, "an admin may clear it")
	assert.True(t, cleared.SecondFactorRequiredAt.Null)
	assert.True(t, cleared.SecondFactorRequirementGraceEndsAt.Null)
	afterClear := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	workspaces := lo.Map(afterClear, func(e *events.AuditEntry, _ int) int64 { return e.WorkspaceID })
	assert.Equal(t, []int64{fixtures.AcmeID, fixtures.UmbrellaID}, workspaces)
}

func TestGraceEndsSevenDaysAfterTheLaterOfTheRequirementAndTheMembership(t *testing.T) {
	env := requirementEnv(t, time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC))

	rita := workspaceOf(t, env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.True(t, time.Time(rita.SecondFactorGraceEndsAt.Value).Equal(ritaGraceEnds), "existing Membership")
	assert.False(t, rita.SecondFactorWithheld, "in grace the Workspace is not withheld")

	nina := workspaceOf(t, env.SiteActor(t, fixtures.UmbrellaMemberNinaEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.True(t, time.Time(nina.SecondFactorGraceEndsAt.Value).Equal(ninaGraceEnds), "new Membership")

	sam := workspaceOf(t, env.SiteActor(t, fixtures.SecondFactorSamEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.False(t, sam.SecondFactorRequiredAt.Null)
	assert.True(t, sam.SecondFactorGraceEndsAt.Null, "a User with a Second factor has no deadline")

	assert.Equal(t, siteapi.SiteMembershipRoleOwner, rita.Role, "the list carries the User's role")
	assert.Equal(t, siteapi.SiteMembershipRoleMember, nina.Role)
	assert.Equal(t, siteapi.SiteMembershipRoleAdmin, sam.Role)

	initech := workspaceOf(t, env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.True(t, initech.SecondFactorGraceEndsAt.Null, "a Workspace without the requirement")

	code, _ := siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, sitelinks.TagsList(testhelper.ID(fixtures.UmbrellaID)).String())
	assert.Equal(t, http.StatusOK, code, "in grace the Workspace is reachable")
}

func TestAfterGraceTheRequiringWorkspaceAloneIsWithheld(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))

	code, body := siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, sitelinks.TagsList(testhelper.ID(fixtures.UmbrellaID)).String())
	assert.Equal(t, http.StatusForbidden, code)
	problem := problemCode(t, body)
	assert.Equal(t, "second_factor_required", problem)
	rita := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail)
	umbrella := workspaceOf(t, rita, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	initech := workspaceOf(t, rita, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.True(t, umbrella.SecondFactorWithheld, "the list says the Workspace is withheld")
	assert.False(t, initech.SecondFactorWithheld, "a Workspace without the requirement")

	for _, path := range []string{
		sitelinks.TagsList(testhelper.ID(fixtures.InitechID)).String(),
		"/ui/workspaces",
		"/ui/me",
		"/ui/me/second-factor",
	} {
		code, _ := siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, path)
		assert.Equal(t, http.StatusOK, code, path)
	}
}

func TestTurningTheRequirementOnEmailsEveryUserWithoutASecondFactor(t *testing.T) {
	env := requirementEnv(t, time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC))
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)

	liftRequirement(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.Empty(t, env.SystemMail.Messages(), "switching it off mails no one")

	requireSecondFactor(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	msgs := env.SystemMail.Messages()
	to := make([]string, 0, len(msgs))
	for _, m := range msgs {
		to = append(to, m.To)
		assert.Contains(t, m.Subject, "Umbrella")
		assert.Contains(t, m.Text, "2026-04-08 12:00 UTC", "the deadline is 7 days after the requirement's start")
		assert.Contains(t, m.Text, "/account/security")
	}
	assert.ElementsMatch(t, []string{fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaMemberNinaEmail}, to,
		"Users without a Second factor; Sam has one")

	requireSecondFactor(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	after := env.SystemMail.Messages()
	assert.Equal(t, msgs, after, "switching it on while it is on mails no one")
}

// Story 35: an Owner or Admin withheld by the requirement can still turn it off;
// every other operation of the Workspace stays withheld, and the role check holds.
func TestAWithheldOwnerCanStillTurnTheRequirementOff(t *testing.T) {
	env := requirementEnv(t, ninaGraceEnds.Add(time.Hour))

	_, err := tryLiftRequirement(t, env.SiteActor(t, fixtures.UmbrellaMemberNinaEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	testhelper.SiteRefusal(t, err, http.StatusForbidden, "a withheld member still may not")

	code, _ := siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, sitelinks.TagsList(testhelper.ID(fixtures.UmbrellaID)).String())
	require.Equal(t, http.StatusForbidden, code, "Rita is withheld")

	res := liftRequirement(t, env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.True(t, res.SecondFactorRequiredAt.Null)

	code, _ = siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, sitelinks.TagsList(testhelper.ID(fixtures.UmbrellaID)).String())
	assert.Equal(t, http.StatusOK, code, "without the requirement Umbrella is reachable again")
}

// The exemption is for turning the requirement off only.
func TestAWithheldOwnerCannotSwitchTheRequirementOn(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	_, err := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail).SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID)})
	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, siteapi.SiteErrorCodeSecondFactorRequired, problem.Code.Value)
}

func TestAStrongSessionMeetsTheRequirementWithoutASecondFactor(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	path := sitelinks.TagsList(testhelper.ID(fixtures.UmbrellaID)).String()
	get := func(method sessions.Method) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		token := env.SiteToken(t, fixtures.UmbrellaOwnerRitaEmail, func(c *apiauth.SessionClaims) {
			c.Method = method
		})
		req.AddCookie(testhelper.RequestCookie("JWT", token))
		rec := env.Serve(req)
		return rec.Code
	}

	assert.Equal(t, http.StatusForbidden, get(sessions.MethodPassword))
	assert.Equal(t, http.StatusForbidden, get(sessions.MethodProvider))
	assert.Equal(t, http.StatusOK, get(sessions.MethodSecondFactor))
	assert.Equal(t, http.StatusOK, get(sessions.MethodPasskey))
}

// The grace end the Workspace list shows follows the withhold decision: a Passkey session
// of a User with no Second factor meets the requirement, a password or provider one does not.
func TestTheGraceEndFollowsTheStrengthOfTheSession(t *testing.T) {
	// Keys' requirement began 2026-06-01 12:00; its owner holds a Passkey and no Second factor.
	c := testhelper.NewClock(time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	graceEnds := func(method sessions.Method) any {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ui/workspaces", nil)
		token := env.SiteToken(t, fixtures.KeysOwnerEmail, func(c *apiauth.SessionClaims) {
			c.Method = method
		})
		req.AddCookie(testhelper.RequestCookie("JWT", token))
		rec := env.Serve(req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var list []map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
		ids := lo.Map(list, func(w map[string]any, _ int) any { return w["id"] })
		require.Equal(t, []any{testhelper.ID(fixtures.KeysID)}, ids)
		return list[0]["secondFactorGraceEndsAt"]
	}

	assert.NotNil(t, graceEnds(sessions.MethodPassword))
	assert.NotNil(t, graceEnds(sessions.MethodProvider))
	assert.Nil(t, graceEnds(sessions.MethodPasskey), "a Passkey session has no grace to count down")
	assert.Nil(t, graceEnds(sessions.MethodSecondFactor))
}
