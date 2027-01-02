package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// inspectedWarehouse is a database whose check a test changes, with a setting that may stay blank.
type inspectedWarehouse struct {
	*integrationstest.Warehouse

	// found changes what the check answers.
	found func(report *v1.CheckConnectionResponse)
}

func (w *inspectedWarehouse) Provider() integrations.Provider {
	provider := w.Warehouse.Provider()
	provider.Connection = w
	provider.Manifest.AccountSchemaJson = strings.Replace(provider.Manifest.GetAccountSchemaJson(),
		`"properties":{`, `"properties":{"schema":{"type":"string","title":"Schema"},`, 1)
	return provider
}

func (w *inspectedWarehouse) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	report, err := w.Warehouse.CheckConnection(ctx, req)
	if err == nil {
		w.found(report)
	}
	return report, err
}

// closed is a check that finds the account itself unusable.
func closed(issue *v1.Issue) func(*v1.CheckConnectionResponse) {
	return func(report *v1.CheckConnectionResponse) {
		report.Access, report.Issue, report.Features = v1.CheckState_CHECK_STATE_UNAVAILABLE, issue, nil
	}
}

// lacking is a check of an open account whose database does not take the feed.
func lacking(issue *v1.Issue, rights ...string) func(*v1.CheckConnectionResponse) {
	return func(report *v1.CheckConnectionResponse) {
		for _, feature := range report.GetFeatures() {
			feature.Availability, feature.Issue, feature.MissingRights = v1.CheckState_CHECK_STATE_UNAVAILABLE, issue, rights
		}
	}
}

// inspectedEnv is an Instance with the database, whose check answers with found.
func inspectedEnv(t *testing.T, found func(*v1.CheckConnectionResponse)) *testhelper.TestEnv {
	t.Helper()
	database := &inspectedWarehouse{Warehouse: &integrationstest.Warehouse{}, found: found}
	return testhelper.Setup(t, testhelper.WithEmbeddedProvider(database.Provider()))
}

// wrongSetting is the issue of a setting the database cannot work with.
func wrongSetting(setting string) *v1.Issue {
	return &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: setting}
}

// feedObstacles are what stands in the way of a feed, as the check of the database finds it.
func feedObstacles() map[string]func(*v1.CheckConnectionResponse) {
	refused := &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}
	return map[string]func(*v1.CheckConnectionResponse){
		"rights":                            lacking(refused, "CREATE VIEW", "DROP TABLE", "user@example.com said no"),
		"only what is no name of a right":   lacking(refused, "Code: 497."),
		"a setting that only the feed uses": lacking(wrongSetting("database")),
		"a setting that nobody filled in":   lacking(wrongSetting("schema")),
		"no setting of the Provider's":      lacking(wrongSetting("engine Ordinary")),
		"a setting of a closed account":     closed(wrongSetting("database")),
		"an old server":                     closed(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}),
	}
}

func TestSiteConnectionsCheckNamesWhatStandsInTheWayOfAFeed(t *testing.T) {
	const (
		setup       = siteapi.ConnectionCheckIssueSetupRequired
		denied      = siteapi.ConnectionCheckIssuePermissionDenied
		unsupported = siteapi.ConnectionCheckIssueUnsupported
	)
	feature := func(issue siteapi.ConnectionCheckIssue, setting siteapi.OptString, rights ...string) siteapi.ConnectionFeatureCheck {
		return siteapi.ConnectionFeatureCheck{
			Capability: siteapi.ProviderCapabilityWarehouseFeed, Availability: siteapi.ConnectionCheckStateUnavailable,
			Issue: siteapi.NewOptConnectionCheckIssue(issue), Setting: setting, MissingRights: rights,
		}
	}
	blank := feature(setup, siteapi.NewOptString("schema"))
	blank.SettingBlank = siteapi.NewOptBool(true)
	found := feedObstacles()
	for name, tc := range map[string]struct {
		setting siteapi.OptString
		want    siteapi.ConnectionFeatureCheck
	}{
		"rights":                            {siteapi.OptString{}, feature(denied, siteapi.OptString{}, "CREATE VIEW", "DROP TABLE")},
		"only what is no name of a right":   {siteapi.OptString{}, feature(denied, siteapi.OptString{})},
		"a setting that only the feed uses": {siteapi.OptString{}, feature(setup, siteapi.NewOptString("database"))},
		"a setting that nobody filled in":   {siteapi.OptString{}, blank},
		"no setting of the Provider's":      {siteapi.OptString{}, feature(setup, siteapi.OptString{})},
		"a setting of a closed account":     {siteapi.NewOptString("database"), feature(setup, siteapi.NewOptString("database"))},
		"an old server":                     {siteapi.OptString{}, feature(unsupported, siteapi.OptString{})},
	} {
		t.Run(name, func(t *testing.T) {
			env := inspectedEnv(t, found[name])
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborWarehouseID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.setting, report.Setting)
			assert.Equal(t, []siteapi.ConnectionFeatureCheck{tc.want}, report.Features)
		})
	}
}

// A Member who turns the feed on is told what stands in its way.
func TestSiteWarehouseFeedsTurnOnTellsWhatStandsInTheWay(t *testing.T) {
	found := feedObstacles()
	for name, message := range map[string]string{
		"rights":                            "lacks the rights CREATE VIEW and DROP TABLE. Grant them, then try again",
		"only what is no name of a right":   "lacks the required permission",
		"a setting that only the feed uses": "this feature cannot use what “Database” names",
		"a setting that nobody filled in":   "needs a value in “Schema”, which is blank",
		"no setting of the Provider's":      "Something is not set up as this feature needs",
		"a setting of a closed account":     "This value of Database does not work",
		"an old server":                     "does not work with this version",
	} {
		t.Run(name, func(t *testing.T) {
			env := inspectedEnv(t, found[name])
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteWarehouseFeedsTurnOnParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborWarehouseID)}
			form := &siteapi.SiteTurnOnWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval3h}

			_, err := owner.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

			refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
			assert.Contains(t, refusal, message)
		})
	}
}

// silentServer is a check that a server which is down does not answer.
func silentServer(report *v1.CheckConnectionResponse) {
	report.Access, report.Features = v1.CheckState_CHECK_STATE_UNKNOWN, nil
	report.Issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}
}

// warehouseForm is the form of a second account of the database.
func warehouseForm() *siteapi.SiteCreateConnectionInput {
	return fakeNewSourceForm(gofakeit.New(1), integrationstest.WarehouseID,
		testhelper.SiteAccess(map[string]string{"database": feedDatabase}, map[string]string{"password": "fixture-warehouse-password"}))
}

func TestSiteConnectionsCreateSaysThatTheServerDidNotAnswer(t *testing.T) {
	env := inspectedEnv(t, silentServer)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
	form := warehouseForm()

	_, err := owner.SiteConnectionsCreate(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable))
	assert.Contains(t, refusal, "The provider did not answer the check")
}

func TestSiteWarehouseFeedsTurnOnSaysThatTheServerDidNotAnswer(t *testing.T) {
	env := inspectedEnv(t, silentServer)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteWarehouseFeedsTurnOnParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborWarehouseID)}
	form := &siteapi.SiteTurnOnWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval3h}

	_, err := owner.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable))
	assert.Contains(t, refusal, "The provider did not answer the check")
}

// refusedSettings are what a Provider may not take of the settings of an account.
var refusedSettings = map[string]struct {
	issue          *v1.Issue
	field, message string
	// recorded is the issue the Audit log has of the authorization that was not replaced.
	recorded siteapi.ConnectionCheckIssue
}{
	"a setting": {wrongSetting("database"), "authorization.values.database", "This value of Database does not work", siteapi.ConnectionCheckIssueSetupRequired},
	"a setting that is not known": {
		wrongSetting("engine Ordinary"), "authorization", "cannot be used with these settings", siteapi.ConnectionCheckIssueSetupRequired,
	},
	"an old server": {
		&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}, "authorization", "does not work with this version", siteapi.ConnectionCheckIssueUnsupported,
	},
	"a password": {
		&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}, "authorization", "refused access with these credentials",
		siteapi.ConnectionCheckIssueInvalidCredentials,
	},
}

func TestSiteConnectionsCreateIsRefusedAtTheSettingThatIsWrong(t *testing.T) {
	for name, tc := range refusedSettings {
		t.Run(name, func(t *testing.T) {
			env := inspectedEnv(t, closed(tc.issue))
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
			form := warehouseForm()

			_, err := owner.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields[tc.field], tc.message)
			failures := env.AuditEntries(t, fixtures.HarborID, "connection.setup_failed")
			assert.Empty(t, failures)
		})
	}
}

// Settings that are not replaced are a failure the Audit log has.
func TestSiteConnectionsUpdateIsRefusedAtTheSettingThatIsWrong(t *testing.T) {
	for name, tc := range refusedSettings {
		t.Run(name, func(t *testing.T) {
			env := inspectedEnv(t, closed(tc.issue))
			before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionHarborWarehouseID)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborWarehouseID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"database": feedDatabase}, map[string]string{"password": "fixture-warehouse-password"}))

			_, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields[tc.field], tc.message)
			kept := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionHarborWarehouseID)
			assert.Equal(t, fixtures.ConnectionHarborWarehouseName, kept.Name)
			assert.Equal(t, before.AuthorizationEncrypted, kept.AuthorizationEncrypted)
			failures := env.AuditEntries(t, fixtures.HarborID, "connection.setup_failed")
			require.Equal(t, []string{string(params.ConnectionID)}, auditTargetIDs(failures))
			diff, err := json.Marshal(failures[0].Diff)
			require.NoError(t, err)
			want := testhelper.Document(t, map[string]any{
				"operation": map[string]any{"to": "rotateAuthorization"}, "issue": map[string]any{"to": tc.recorded},
			})
			assert.JSONEq(t, want, string(diff))
		})
	}
}
