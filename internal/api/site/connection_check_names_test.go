package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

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

	// found, while set, changes what the check answers.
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
	if err == nil && w.found != nil {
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

func TestSiteConnectionCheckNamesWhatStandsInTheWayOfAFeed(t *testing.T) {
	const (
		setup       = siteapi.ConnectionCheckIssueSetupRequired
		denied      = siteapi.ConnectionCheckIssuePermissionDenied
		unsupported = siteapi.ConnectionCheckIssueUnsupported
	)
	wrong := func(setting string) *v1.Issue {
		return &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: setting}
	}
	refused := &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}
	feature := func(issue siteapi.ConnectionCheckIssue, setting siteapi.OptString, rights ...string) siteapi.ConnectionFeatureCheck {
		return siteapi.ConnectionFeatureCheck{
			Capability: siteapi.ProviderCapabilityWarehouseFeed, Availability: siteapi.ConnectionCheckStateUnavailable,
			Issue: siteapi.NewOptConnectionCheckIssue(issue), Setting: setting, MissingRights: rights,
		}
	}
	blank := feature(setup, siteapi.NewOptString("schema"))
	blank.SettingBlank = siteapi.NewOptBool(true)
	tests := []struct {
		name    string
		found   func(*v1.CheckConnectionResponse)
		setting siteapi.OptString
		want    siteapi.ConnectionFeatureCheck
		// refusal is what a Member who turns the feed on is told.
		refusal string
	}{
		{"rights", lacking(refused, "CREATE VIEW", "DROP TABLE", "user@example.com said no"), siteapi.OptString{},
			feature(denied, siteapi.OptString{}, "CREATE VIEW", "DROP TABLE"), "lacks the rights CREATE VIEW and DROP TABLE. Grant them, then try again"},
		{"only what is no name of a right", lacking(refused, "Code: 497."), siteapi.OptString{},
			feature(denied, siteapi.OptString{}), "lacks the required permission"},
		{"a setting that only the feed cannot use", lacking(wrong("database")), siteapi.OptString{},
			feature(setup, siteapi.NewOptString("database")), "this feature cannot use what “Database” names"},
		{"a setting that only the feed needs and nobody filled in", lacking(wrong("schema")), siteapi.OptString{},
			blank, "needs a value in “Schema”, which is blank"},
		{"no setting of the Provider's", lacking(wrong("engine Ordinary")), siteapi.OptString{},
			feature(setup, siteapi.OptString{}), "Something is not set up as this feature needs"},
		{"a setting of a closed account", closed(wrong("database")), siteapi.NewOptString("database"),
			feature(setup, siteapi.NewOptString("database")), "This value of Database does not work"},
		{"an old server", closed(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}), siteapi.OptString{},
			feature(unsupported, siteapi.OptString{}), "does not work with this version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database := &inspectedWarehouse{Warehouse: &integrationstest.Warehouse{}}
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(database.Provider()))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			connection := connectDatabase(t, owner, acme(), feedDatabase)
			database.found = tt.found

			report, err := owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: connection})
			require.NoError(t, err)
			assert.Equal(t, tt.setting, report.Setting)
			assert.Equal(t, []siteapi.ConnectionFeatureCheck{tt.want}, report.Features)

			_, err = turnOnFeed(t, owner, acme(), connection)
			refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
			assert.Contains(t, refusal, tt.refusal)
		})
	}
}

// Nothing stands in the way of a server that is down, and nothing was replaced.
func TestSiteConnectionSaysThatItsServerDidNotAnswer(t *testing.T) {
	database := &inspectedWarehouse{Warehouse: &integrationstest.Warehouse{}}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(database.Provider()))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	connection := connectDatabase(t, owner, acme(), feedDatabase)
	database.found = func(report *v1.CheckConnectionResponse) {
		report.Access, report.Features = v1.CheckState_CHECK_STATE_UNKNOWN, nil
		report.Issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}
	}

	// test writes: saving an account whose server is down is the operation under test.
	_, created := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.WarehouseID, Name: "Second",
		Authorization: siteapi.ConnectionSettings{"database": feedDatabase, "password": "fixture-warehouse-password"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	_, turnedOn := turnOnFeed(t, owner, acme(), connection)

	for _, err := range []error{created, turnedOn} {
		refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable))
		assert.Contains(t, refusal, "The provider did not answer the check")
	}
}

func TestSiteConnectionToSaveIsRefusedAtTheSettingThatIsWrong(t *testing.T) {
	tests := []struct {
		name, field, message string
		issue                *v1.Issue
		// recorded is the issue the Audit log has of the authorization that was not replaced.
		recorded siteapi.ConnectionCheckIssue
	}{
		{"a setting", "authorization.database", "This value of Database does not work",
			&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: "database"}, siteapi.ConnectionCheckIssueSetupRequired},
		{"a setting that is not known", "authorization", "cannot be used with these settings",
			&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, Setting: "engine Ordinary"}, siteapi.ConnectionCheckIssueSetupRequired},
		{"an old server", "authorization", "does not work with this version",
			&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}, siteapi.ConnectionCheckIssueUnsupported},
		{"a password", "authorization", "refused access with these credentials",
			&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}, siteapi.ConnectionCheckIssueInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database := &inspectedWarehouse{Warehouse: &integrationstest.Warehouse{}}
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(database.Provider()))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			connection := connectDatabase(t, owner, acme(), feedDatabase)
			database.found = closed(tt.issue)
			settings := siteapi.ConnectionSettings{"database": feedDatabase, "password": "fixture-warehouse-password"}

			// test writes: saving settings the Provider does not take is the operation under test.
			_, created := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
				ProviderID: integrationstest.WarehouseID, Name: "Second", Authorization: settings,
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
			// test writes: so is replacing them.
			_, replaced := owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
				Name: "Reports", Authorization: siteapi.NewOptConnectionSettings(settings),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: connection})

			for _, err := range []error{created, replaced} {
				problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				assert.Contains(t, problem.Fields[tt.field], tt.message)
			}
			failures := env.AuditEntries(t, fixtures.AcmeID, "connection.setup_failed")
			require.Equal(t, []string{string(connection)}, auditTargetIDs(failures))
			diff, err := json.Marshal(failures[0].Diff)
			require.NoError(t, err)
			assert.JSONEq(t, `{"operation":{"to":"rotateAuthorization"},"issue":{"to":"`+string(tt.recorded)+`"}}`, string(diff))
		})
	}
}
