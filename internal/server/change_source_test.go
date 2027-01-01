package server_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
)

// licensedAudit is the Audit log of an Edition whose License has it, without which no Audit entry is
// delivered.
type licensedAudit struct{ app.EditionAudit }

func (licensedAudit) Licensed() bool { return true }

// A change by the platform's staff says so, and nothing in the delivery tells which of them made it
// (ADR 0022, ADR 0421). The core's own staff surface changes nothing in a Workspace, so the request is one
// of an Edition's service surface, with the suspension a staff member asks for behind it.
func TestAChangeByStaffIsDeliveredAsStaffWithoutTheirIdentity(t *testing.T) {
	const staffID = 987654321
	env := testhelper.Setup(t, testhelper.WithEdition(func(i do.Injector) {
		do.OverrideValue(i, app.EditionGrant{Features: []instancestates.LicenseFeature{instancestates.LicenseStaff}})
		do.OverrideValue(i, app.EditionParts{Audit: licensedAudit{}})
	}))
	listener := internalServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// test writes: the staff member's change whose delivery is under test
		_, err := testhelper.Module[*suspension.Suspender](env).Suspend(r.Context(), fixtures.InitechID,
			suspension.SuspendInput{By: suspension.StaffMember(staffID), Reason: "abuse report"})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))

	res := serveRequest(t, listener, http.MethodPost, applink.At(paths.Service, "suspensions").String(), nil)
	require.Equal(t, http.StatusOK, res.Code)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	delivered, ok := lo.Find(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery) bool { return d.EndpointID == fixtures.WebhookInitechAuditID })
	require.True(t, ok, "the endpoint that selects audit.entry hears of the suspension")
	source := delivered.ChangeSource(t)
	assert.Equal(t, map[string]any{"kind": "staff", "apiTokenId": nil}, source)
	assert.NotContains(t, string(delivered.Body), strconv.Itoa(staffID))
}

// What a person sends themselves is their own change, whether they are known or not: a form, the tracker's
// identify, and the button of the confirmation page, which is on the frontend's API.
func TestWhatAPersonSendsIsTheContactsOwn(t *testing.T) {
	for name, send := range map[string]func(*testing.T, *testhelper.TestEnv){
		"a form": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
			version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, id)
			res := submitFormAnswers(t, env, id, version, fixtures.SqConfirmerCollectKey, "change-source-filling",
				map[string]any{"email": "source@example.com", "visitorId": "source-device", "permission": true}, false)
			require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		},
		"an identify": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the person the tracker identifies
			err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
				VisitorID: "source-device", Email: collectapi.NewOptNilEmailAddress("source@example.com"),
			})
			require.NoError(t, err)
		},
		"a confirmation": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			link, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
				Destination: fixtures.ContactSqConfirmerLeftEmail, WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerLeftID,
			})
			require.NoError(t, err)
			_, token, _ := strings.Cut(link, paths.LinkConfirm)
			// test writes: the Confirmation the person gives
			err = env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			send(t, env)

			sources := lo.Uniq(lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource }))
			assert.Equal(t, []events.ChangeSource{{Kind: changesource.Contact}}, sources)
		})
	}
}
