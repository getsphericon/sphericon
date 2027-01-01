package site_test

import (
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

// requirementGrace is what the Workspace list says of the requirement to one of its people.
type requirementGrace struct {
	Role     siteapi.SiteMembershipRole
	Required bool
	EndsAt   siteapi.NilTimestamp
	Withheld bool
}

func requirementGraceOf(w *siteapi.SiteWorkspaceResource) requirementGrace {
	return requirementGrace{
		Role: w.Role, Required: !w.SecondFactorRequiredAt.Null, EndsAt: utcTimestamp(w.SecondFactorGraceEndsAt), Withheld: w.SecondFactorWithheld,
	}
}

// utcTimestamp is at in UTC: a response states an instant in the zone of the server.
func utcTimestamp(at siteapi.NilTimestamp) siteapi.NilTimestamp {
	return siteapi.NilTimestamp{Value: signinUTC(at.Value), Null: at.Null}
}

func nilTimestamp(at time.Time) siteapi.NilTimestamp {
	return siteapi.NewNilTimestamp(siteapi.Timestamp(at))
}

var noTimestamp = siteapi.NilTimestamp{Null: true}

func TestSecondFactorRequirementSwitchedOnGivesTheMembersSevenDays(t *testing.T) {
	at := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	env := requirementEnv(t, at)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: eid(fixtures.AcmeID)}

	requirement, err := john.SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, params)

	require.NoError(t, err)
	assert.Equal(t, nilTimestamp(at), utcTimestamp(requirement.SecondFactorRequiredAt))
	assert.Equal(t, nilTimestamp(at.Add(7*24*time.Hour)), utcTimestamp(requirement.SecondFactorRequirementGraceEndsAt))
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	assert.Equal(t, int64(fixtures.AcmeID), entries[0].WorkspaceID)
	assert.Contains(t, entries[0].Diff, "second_factor_required_at")
	stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	require.NotNil(t, stored.SecondFactorRequiredAt)
	assert.Equal(t, at, stored.SecondFactorRequiredAt.UTC())
}

// Signet requires none: its Owner has no Second factor, Penny has not confirmed hers and Steve has one.
func TestSecondFactorRequirementSwitchedOnEmailsEveryUserWithoutASecondFactor(t *testing.T) {
	env := requirementEnv(t, time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC))
	sia := env.SiteActor(t, fixtures.SignetOwnerSiaEmail)
	params := siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: eid(fixtures.SignetID)}

	_, err := sia.SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, params)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	assert.ElementsMatch(t, []string{fixtures.SignetOwnerSiaEmail, fixtures.SignetPendingPennyEmail}, recipients)
	for _, message := range messages {
		assert.Contains(t, message.Subject, fixtures.SignetName)
		assert.Contains(t, message.Text, "2026-04-08 12:00 UTC", "the deadline is 7 days after the requirement's start")
		assert.Contains(t, message.Text, "/account/security")
	}
	stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.SignetID)
	require.NoError(t, err)
	require.NotNil(t, stored.SecondFactorRequiredAt)
	assert.Equal(t, time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC), stored.SecondFactorRequiredAt.UTC())
}

// Switching it on while it is on keeps the start, so no one's grace restarts, records nothing and mails no one.
func TestSecondFactorRequirementSwitchedOnAgainChangesNothing(t *testing.T) {
	env := requirementEnv(t, time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC))
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	params := siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: eid(fixtures.UmbrellaID)}

	requirement, err := sam.SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, params)

	require.NoError(t, err)
	assert.Equal(t, nilTimestamp(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)), utcTimestamp(requirement.SecondFactorRequiredAt))
	assert.Equal(t, nilTimestamp(ritaGraceEnds), utcTimestamp(requirement.SecondFactorRequirementGraceEndsAt))
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
	assert.Empty(t, env.SystemMail.Messages())
	stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.UmbrellaID)
	require.NoError(t, err)
	require.NotNil(t, stored.SecondFactorRequiredAt)
	assert.Equal(t, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), stored.SecondFactorRequiredAt.UTC())
}

// Story 35: an Owner or Admin withheld by the requirement can still turn it off.
func TestSecondFactorRequirementIsLiftedByAnOwnerOrAnAdmin(t *testing.T) {
	for name, email := range map[string]string{
		"an Admin with a Second factor": fixtures.SecondFactorSamEmail,
		"a withheld Owner":              fixtures.UmbrellaOwnerRitaEmail,
	} {
		t.Run(name, func(t *testing.T) {
			env := requirementEnv(t, ninaGraceEnds.Add(time.Hour))

			requirement, err := tryLiftRequirement(t, env.SiteActor(t, email), eid(fixtures.UmbrellaID))

			require.NoError(t, err)
			assert.Equal(t, noTimestamp, requirement.SecondFactorRequiredAt)
			assert.Equal(t, noTimestamp, requirement.SecondFactorRequirementGraceEndsAt)
			umbrella, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.UmbrellaID)
			require.NoError(t, err)
			assert.Nil(t, umbrella.SecondFactorRequiredAt)
			entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
			workspaces := lo.Map(entries, func(e *events.AuditEntry, _ int) int64 { return e.WorkspaceID })
			assert.Equal(t, []int64{fixtures.UmbrellaID}, workspaces)
			assert.Empty(t, env.SystemMail.Messages(), "switching it off mails no one")
		})
	}
}

func TestSecondFactorRequirementIsNotLiftedByAnyoneElse(t *testing.T) {
	env := requirementEnv(t, ninaGraceEnds.Add(time.Hour))
	for name, person := range map[string]struct {
		email       string
		workspaceID int64
		status      int
	}{
		"a Member":          {fixtures.MemberMaryEmail, fixtures.AcmeID, http.StatusForbidden},
		"a withheld Member": {fixtures.UmbrellaMemberNinaEmail, fixtures.UmbrellaID, http.StatusForbidden},
		"an outsider":       {fixtures.OutsiderOscarEmail, fixtures.AcmeID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			before, err := env.Unscoped.Workspace.Get(t.Context(), person.workspaceID)
			require.NoError(t, err)

			_, err = tryLiftRequirement(t, env.SiteActor(t, person.email), eid(person.workspaceID))

			testhelper.SiteRefusal(t, err, person.status)
			after, err := env.Unscoped.Workspace.Get(t.Context(), person.workspaceID)
			require.NoError(t, err)
			assert.Equal(t, before.SecondFactorRequiredAt, after.SecondFactorRequiredAt)
		})
	}
}

// The exemption is for turning the requirement off only.
func TestSecondFactorRequirementIsNotSwitchedOnByAWithheldOwner(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	rita := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail)
	params := siteapi.SiteWorkspacesRequireSecondFactorParams{WorkspaceID: eid(fixtures.UmbrellaID)}
	before, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.UmbrellaID)
	require.NoError(t, err)

	_, err = rita.SiteWorkspacesRequireSecondFactor(t.Context(), &siteapi.SiteRequireSecondFactorInput{}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, siteapi.SiteErrorCodeSecondFactorRequired, refused.Code.Value)
	after, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.UmbrellaID)
	require.NoError(t, err)
	assert.Equal(t, before.SecondFactorRequiredAt, after.SecondFactorRequiredAt, "the grace of the Owner is not restarted")
}

// Grace ends seven days after the later of the requirement's start and the Membership.
func TestSecondFactorRequirementGraceIsToldToEachMember(t *testing.T) {
	inGrace, over := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), ritaGraceEnds.Add(time.Hour)
	for name, member := range map[string]struct {
		at          time.Time
		email       string
		workspaceID int64
		grace       requirementGrace
	}{
		"there before the requirement": {
			inGrace, fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaID,
			requirementGrace{Role: siteapi.SiteMembershipRoleOwner, Required: true, EndsAt: nilTimestamp(ritaGraceEnds)},
		},
		"who joined after it": {
			inGrace, fixtures.UmbrellaMemberNinaEmail, fixtures.UmbrellaID,
			requirementGrace{Role: siteapi.SiteMembershipRoleMember, Required: true, EndsAt: nilTimestamp(ninaGraceEnds)},
		},
		"with a Second factor, who has no deadline": {
			inGrace, fixtures.SecondFactorSamEmail, fixtures.UmbrellaID,
			requirementGrace{Role: siteapi.SiteMembershipRoleAdmin, Required: true, EndsAt: noTimestamp},
		},
		"whose grace is over": {
			over, fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaID,
			requirementGrace{Role: siteapi.SiteMembershipRoleOwner, Required: true, EndsAt: nilTimestamp(ritaGraceEnds), Withheld: true},
		},
		"of a Workspace without the requirement": {
			over, fixtures.UmbrellaOwnerRitaEmail, fixtures.InitechID,
			requirementGrace{Role: siteapi.SiteMembershipRoleMember, EndsAt: noTimestamp},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := requirementEnv(t, member.at)

			workspace := workspaceOf(t, env.SiteActor(t, member.email), eid(member.workspaceID))

			assert.Equal(t, member.grace, requirementGraceOf(&workspace))
		})
	}
}

func TestSecondFactorRequirementLeavesTheWorkspaceReachableInGrace(t *testing.T) {
	env := requirementEnv(t, time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC))
	rita := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail)

	_, err := rita.SiteTagsList(t.Context(), siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.UmbrellaID)})

	require.NoError(t, err)
}

// After grace the requiring Workspace alone is withheld.
func TestSecondFactorRequirementLeavesTheRestReachableAfterGrace(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	for name, path := range map[string]string{
		"a Workspace without the requirement": sitelinks.TagsList(testhelper.ID(fixtures.InitechID)).String(),
		"the list of the Workspaces":          "/ui/workspaces",
		"the User's own account":              "/ui/me",
		"the User's Second factor":            "/ui/me/second-factor",
	} {
		t.Run(name, func(t *testing.T) {
			status, _ := siteGet(t, env, fixtures.UmbrellaOwnerRitaEmail, path)

			assert.Equal(t, http.StatusOK, status)
		})
	}
}

func TestSecondFactorRequirementIsMetByAStrongSessionWithoutASecondFactor(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	params := siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.UmbrellaID)}
	for name, method := range map[string]sessions.Method{
		"begun with a second step": sessions.MethodSecondFactor,
		"begun with a Passkey":     sessions.MethodPasskey,
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.UmbrellaOwnerRitaEmail, func(c *apiauth.SessionClaims) { c.Method = method })

			_, err := env.SiteWithToken(t, token).SiteTagsList(t.Context(), params)

			require.NoError(t, err)
		})
	}
}

func TestSecondFactorRequirementWithholdsTheWorkspaceFromAWeakSessionAfterGrace(t *testing.T) {
	env := requirementEnv(t, ritaGraceEnds.Add(time.Hour))
	params := siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.UmbrellaID)}
	for name, method := range map[string]sessions.Method{
		"begun with a password": sessions.MethodPassword,
		"begun with a provider": sessions.MethodProvider,
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.UmbrellaOwnerRitaEmail, func(c *apiauth.SessionClaims) { c.Method = method })

			_, err := env.SiteWithToken(t, token).SiteTagsList(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, siteapi.SiteErrorCodeSecondFactorRequired, refused.Code.Value)
		})
	}
}

// The grace end the Workspace list shows follows the withhold decision: a Passkey session
// of a User with no Second factor meets the requirement, a password or provider one does not.
// Keys' requirement began 2026-06-01 12:00; its owner holds a Passkey and no Second factor.
func TestSecondFactorRequirementGraceEndFollowsTheStrengthOfTheSession(t *testing.T) {
	ends := nilTimestamp(time.Date(2026, 6, 8, 12, 0, 0, 0, time.UTC))
	env := requirementEnv(t, time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC))
	for name, session := range map[string]struct {
		method sessions.Method
		endsAt siteapi.NilTimestamp
	}{
		"begun with a password":    {sessions.MethodPassword, ends},
		"begun with a provider":    {sessions.MethodProvider, ends},
		"begun with a Passkey":     {sessions.MethodPasskey, noTimestamp},
		"begun with a second step": {sessions.MethodSecondFactor, noTimestamp},
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.KeysOwnerEmail, func(c *apiauth.SessionClaims) { c.Method = session.method })

			workspaces, err := env.SiteWithToken(t, token).SiteWorkspacesList(t.Context())

			require.NoError(t, err)
			endsAt := lo.SliceToMap(workspaces, func(w siteapi.SiteWorkspaceResource) (string, siteapi.NilTimestamp) {
				return w.Name, utcTimestamp(w.SecondFactorGraceEndsAt)
			})
			assert.Equal(t, map[string]siteapi.NilTimestamp{fixtures.KeysName: session.endsAt}, endsAt)
		})
	}
}
