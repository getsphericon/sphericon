package site_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/frequencycap"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A /ui update takes the resource as read (ADR 0206): the frontend sends what it read with its
// edit, and the members it does not edit (the id, the revision, the timestamps, what the server
// derives) are taken and ignored.

// withReadMembers is the form with each member that an update takes and ignores filled. The contract types
// those as raw JSON, and what one holds is never read, so each holds a text that fits none of them.
func withReadMembers[Form any](form *Form) *Form {
	members := reflect.ValueOf(form).Elem()
	for _, field := range members.Fields() {
		if field.Type() == reflect.TypeFor[jx.Raw]() {
			field.Set(reflect.ValueOf(jx.Raw(`"as read"`)))
		}
	}
	return form
}

// editedID is what an update answers: the id of the resource and the one field it edited.
type editedID struct {
	ID    siteapi.EntityID
	Field string
}

// storedMembers are the members of a stored row, but those the update writes: the edited ones, the revision and the
// time of the change.
func storedMembers(row any, edited []string) map[string]any {
	written := append([]string{"Edges", "Revision", "UpdatedAt"}, edited...)
	members := map[string]any{}
	for field, value := range reflect.ValueOf(row).Elem().Fields() {
		if field.IsExported() && !slices.Contains(written, field.Name) {
			members[field.Name] = value.Interface()
		}
	}
	return members
}

// rowsAsRead is the stored row that each update of the test below changes, and the members of it that the form writes.
var rowsAsRead = map[string]struct {
	row    func(ctx context.Context, env *testhelper.TestEnv) any
	edited []string
}{
	// The form is the whole profile, and a new address is not a verified one.
	"a Contact": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
		},
		[]string{
			"FirstName", "LastName", "Email", "City", "Country", "TimeZone", "Birthday", "EmailVerifiedAt", "EmailVerifiedVia",
			"WrittenXid",
		},
	},
	// A new address starts a new health record.
	"a Webhook endpoint": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
		},
		[]string{"URL", "HealthGeneration"},
	},
	"a Rule": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Rule.GetX(ctx, fixtures.RuleTagClickedID)
		},
		[]string{"Name"},
	},
	"an Automation": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Automation.GetX(ctx, fixtures.AutomationWelcomeSeriesID)
		},
		[]string{"Name"},
	},
	"a Segment": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Segment.GetX(ctx, fixtures.SegmentAllContactsAcmeID)
		},
		[]string{"Name"},
	},
	"a Custom field": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.CustomField.GetX(ctx, fixtures.CustomFieldAcmePlanID)
		},
		[]string{"Name"},
	},
	"a Connection": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Connection.GetX(ctx, fixtures.ConnectionAcmeSesID)
		},
		[]string{"Name"},
	},
	// The form says from which Integration it goes out.
	"a Broadcast": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
		},
		[]string{"Name", "IntegrationID"},
	},
	"the Workspace": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Workspace.GetX(ctx, fixtures.AcmeID)
		},
		[]string{"Name"},
	},
	"a Membership": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.Membership.GetX(ctx, fixtures.AcmeMemberMembershipID)
		},
		[]string{"Role"},
	},
	"an API token": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.Unscoped.APIToken.GetX(ctx, fixtures.ProductionTokenID)
		},
		[]string{"Name"},
	},
	// The change is an entry of the User's feed, whose position it moves.
	"the User": {
		func(ctx context.Context, env *testhelper.TestEnv) any {
			return env.DB.User.GetX(ctx, fixtures.OwnerJohnID)
		},
		[]string{"Name", "FeedPosition"},
	},
}

// Each update edits a resource that has an id, answers it with the edit, and leaves the rest of it as it was.
func TestSiteUpdateTakesTheMembersOfTheResourceAsRead(t *testing.T) {
	workspaceID := eid(fixtures.AcmeID)
	for name, tc := range map[string]struct {
		update func(t *testing.T, john *siteapi.Client) editedID
		stored func(ctx context.Context, env *testhelper.TestEnv) string
		want   editedID
	}{
		"a Contact": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(fakeContactForm(gofakeit.New(1)))
			form.FirstName = "Renamed"
			updated, err := john.SiteContactsUpdate(t.Context(), form, siteapi.SiteContactsUpdateParams{WorkspaceID: workspaceID, ContactID: eid(fixtures.ContactAliceID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.FirstName}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return lo.FromPtr(env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID).FirstName)
		}, editedID{eid(fixtures.ContactAliceID), "Renamed"}},
		"a Webhook endpoint": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("https://hooks.example.com/as-read")})
			updated, err := john.SiteWebhooksUpdate(t.Context(), form, siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: eid(fixtures.WebhookCodebasicsID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.URL}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID).URL
		}, editedID{eid(fixtures.WebhookCodebasicsID), "https://hooks.example.com/as-read"}},
		"a Rule": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateRuleInput{
				Name:          "Renamed",
				TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_click"),
				Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, noCondition),
				Actions:       []siteapi.SiteRuleActionEdit{actionEdit(siteapi.SiteRuleActionInput{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("rule-clicked-v2")})},
			})
			updated, err := john.SiteRulesUpdate(t.Context(), form, siteapi.SiteRulesUpdateParams{WorkspaceID: workspaceID, RuleID: eid(fixtures.RuleTagClickedID)})
			require.NoError(t, err)
			return editedID{updated.ID, string(updated.Name)}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Rule.GetX(ctx, fixtures.RuleTagClickedID).Name
		}, editedID{eid(fixtures.RuleTagClickedID), "Renamed"}},
		"an Automation": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")})
			updated, err := john.SiteAutomationsUpdate(t.Context(), form, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: eid(fixtures.AutomationWelcomeSeriesID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Automation.GetX(ctx, fixtures.AutomationWelcomeSeriesID).Name
		}, editedID{eid(fixtures.AutomationWelcomeSeriesID), "Renamed"}},
		"a Segment": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed")})
			updated, err := john.SiteSegmentsUpdate(t.Context(), form, siteapi.SiteSegmentsUpdateParams{WorkspaceID: workspaceID, SegmentID: eid(fixtures.SegmentAllContactsAcmeID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Segment.GetX(ctx, fixtures.SegmentAllContactsAcmeID).Name
		}, editedID{eid(fixtures.SegmentAllContactsAcmeID), "Renamed"}},
		"a Custom field": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Renamed")})
			updated, err := john.SiteCustomFieldsUpdate(t.Context(), form, siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: workspaceID, CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.CustomField.GetX(ctx, fixtures.CustomFieldAcmePlanID).Name
		}, editedID{eid(fixtures.CustomFieldAcmePlanID), "Renamed"}},
		"a Connection": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateConnectionInput{Name: "Renamed"})
			updated, err := john.SiteConnectionsUpdate(t.Context(), form, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspaceID, ConnectionID: eid(fixtures.ConnectionAcmeSesID)})
			require.NoError(t, err)
			return editedID{updated.ID, string(updated.Name)}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Connection.GetX(ctx, fixtures.ConnectionAcmeSesID).Name
		}, editedID{eid(fixtures.ConnectionAcmeSesID), "Renamed"}},
		"a Broadcast": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(fakeBroadcastForm(gofakeit.New(1)))
			form.Name = "Renamed"
			updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: eid(fixtures.BroadcastDraftID)})
			require.NoError(t, err)
			return editedID{updated.ID, string(updated.Name)}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name
		}, editedID{eid(fixtures.BroadcastDraftID), "Renamed"}},
		"the Workspace": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(fakeWorkspaceUpdateForm(gofakeit.New(1)))
			form.Name = "Renamed"
			updated, err := john.SiteWorkspacesUpdate(t.Context(), form, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: workspaceID})
			require.NoError(t, err)
			return editedID{updated.Workspace.ID, updated.Workspace.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.Workspace.GetX(ctx, fixtures.AcmeID).Name
		}, editedID{eid(fixtures.AcmeID), "Renamed"}},
		"a Membership": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin})
			updated, err := john.SiteMembershipsUpdate(t.Context(), form, siteapi.SiteMembershipsUpdateParams{WorkspaceID: workspaceID, MembershipID: eid(fixtures.AcmeMemberMembershipID)})
			require.NoError(t, err)
			return editedID{updated.ID, string(updated.Role)}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return string(env.Unscoped.Membership.GetX(ctx, fixtures.AcmeMemberMembershipID).Role)
		}, editedID{eid(fixtures.AcmeMemberMembershipID), "admin"}},
		"an API token": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateTokenInput{Name: "Renamed"})
			updated, err := john.SiteTokensUpdate(t.Context(), form, siteapi.SiteTokensUpdateParams{WorkspaceID: workspaceID, TokenID: eid(fixtures.ProductionTokenID)})
			require.NoError(t, err)
			return editedID{updated.ID, updated.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.Unscoped.APIToken.GetX(ctx, fixtures.ProductionTokenID).Name
		}, editedID{eid(fixtures.ProductionTokenID), "Renamed"}},
		"the User": {func(t *testing.T, john *siteapi.Client) editedID {
			t.Helper()
			form := withReadMembers(&siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Renamed")})
			updated, err := john.SiteUserUpdateMe(t.Context(), form)
			require.NoError(t, err)
			return editedID{updated.Response.ID, updated.Response.Name}
		}, func(ctx context.Context, env *testhelper.TestEnv) string {
			return env.DB.User.GetX(ctx, fixtures.OwnerJohnID).Name
		}, editedID{eid(fixtures.OwnerJohnID), "Renamed"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			read := rowsAsRead[name]
			before := storedMembers(read.row(t.Context(), env), read.edited)

			updated := tc.update(t, john)

			assert.Equal(t, tc.want, updated)
			kept := tc.stored(t.Context(), env)
			assert.Equal(t, tc.want.Field, kept)
			after := storedMembers(read.row(t.Context(), env), read.edited)
			assert.Equal(t, before, after)
		})
	}
}

// What an Integration's read shows of its settings has the secret redacted: sent back, it replaces nothing.
func TestSiteIntegrationUpdateKeepsTheStoredSettingsBesideTheReadOnes(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), IntegrationID: eid(fixtures.IntegrationAcmeSmtpLoginID)}
	form := withReadMembers(&siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")})
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)

	updated, err := john.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.IntegrationAcmeSmtpLoginID), updated.ID)
	assert.Equal(t, "Renamed", updated.Name)
	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)
	assert.Equal(t, before.ConfigEncrypted, after.ConfigEncrypted)
	assert.Equal(t, "Renamed", after.Name)
}

// The address a rename sends back as read is kept and not checked again, though its country's
// layout refuses it now (an address saved without the postal code its layout now requires): the
// fixture Workspace PostalGap holds one.
func TestSiteWorkspaceRenameKeepsTheAddressAsReadUnchecked(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PostalGapOwnerPatEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.PostalGapID)}
	form := fakeAddressForm(siteapi.PostalAddressInput{
		Country: siteapi.NewOptString("US"), Line1: siteapi.NewOptString("100 Market Street"), Line2: siteapi.NewOptString(""), Line3: siteapi.NewOptString(""),
		Sublocality: siteapi.NewOptString(""), Locality: siteapi.NewOptString("Springfield"), Region: siteapi.NewOptString("IL"), PostalCode: siteapi.NewOptString(""),
	})

	saved, err := pat.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.Name), saved.Workspace.Name)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.PostalGapID)
	assert.Equal(t, string(form.Name), stored.Name)
	address := storedPostalAddress(t, env, fixtures.PostalGapID)
	assert.Equal(t, []string{"US", "100 Market Street", "", "", "", "Springfield", "IL", ""}, address)
}

// The name, the subject and the texts read blank stay blank: each goes out as its default.
func TestSiteConfirmationEmailUpdateKeepsTheBlanksAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetConfirmationEmailParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := withReadMembers(&siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: testhelper.AcmeConfirmationFrom, FromName: siteapi.NewOptString(""), Subject: siteapi.NewOptString(""),
		Intro: siteapi.NewOptString(""), ButtonLabel: siteapi.NewOptString(""), Closing: siteapi.NewOptString(""),
	})

	updated, err := john.SiteWorkspacesSetConfirmationEmail(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, testhelper.AcmeConfirmationFrom, updated.FromEmail)
	assert.Empty(t, updated.FromName)
	assert.Empty(t, updated.Subject)
	assert.Empty(t, updated.Intro)
	assert.Empty(t, updated.ButtonLabel)
	assert.Empty(t, updated.Closing)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	from := lo.FromPtr(stored.ConfirmationFromEmail)
	assert.Equal(t, string(testhelper.AcmeConfirmationFrom), string(from))
	blanks := lo.Map([]*string{
		stored.ConfirmationFromName, stored.ConfirmationSubject, stored.ConfirmationIntro, stored.ConfirmationButtonLabel, stored.ConfirmationClosing,
	}, func(text *string, _ int) string { return lo.FromPtr(text) })
	assert.Equal(t, []string{"", "", "", "", ""}, blanks)
}

// A null Reporting currency is how a read before the choice gives it: it chooses none, and keeps the one
// that was chosen since.
func TestSiteRevenueSettingsUpdateKeepsTheCurrencyOnANull(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID int64
		owner       string
		want        siteapi.NilCurrencyCode
		stored      string
	}{
		"none chosen yet": {fixtures.AcmeID, fixtures.OwnerJohnEmail, siteapi.NilCurrencyCode{Null: true}, ""},
		"one chosen":      {fixtures.QuillID, fixtures.QuillOwnerQuinnEmail, siteapi.NewNilCurrencyCode("EUR"), "EUR"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: eid(tc.workspaceID)}
			form := withReadMembers(&siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(14)})
			form.ReportingCurrency.SetToNull()

			updated, err := owner.SiteWorkspacesUpdateRevenueSettings(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, updated.ReportingCurrency)
			assert.Equal(t, siteapi.AttributionWindowDays(14), updated.AttributionWindowDays)
			stored := env.Unscoped.Workspace.GetX(t.Context(), tc.workspaceID)
			currency := lo.FromPtr(stored.ReportingCurrency)
			assert.Equal(t, tc.stored, currency)
			assert.Equal(t, 14, stored.AttributionWindowDays)
		})
	}
}

// The Control group turns on with the share sent beside the switch, and its period starts.
func TestSiteControlGroupUpdateTakesTheStartAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := withReadMembers(&siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true), Share: siteapi.NewOptControlGroupShare(7)})

	updated, err := john.SiteWorkspacesUpdateControlGroup(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(7), updated.Share)
	assert.False(t, updated.StartedAt.Null)
	period := env.Unscoped.ControlGroupPeriod.Query().
		Where(controlgroupperiod.WorkspaceID(fixtures.AcmeID), controlgroupperiod.EndedAtIsNil()).OnlyX(t.Context())
	assert.Equal(t, 7, period.Share)
}

// A Frequency cap and a Sending window left out are lifted, not given their Channel's default: the cap reads
// without a limit and the window open all day.
func TestSiteSendingRulesReplaceLiftsWhatIsLeftOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := withReadMembers(&siteapi.SiteReplaceSendingRulesInput{FrequencyCaps: []siteapi.FrequencyCapInput{}, SendingWindows: []siteapi.SendingWindowInput{}})

	updated, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.FrequencyCap{{
		Channel: siteapi.FrequencyCapChannelSMS, Country: siteapi.NilCountryCode{Null: true},
		MaxMessages: siteapi.NilFrequencyCapMaxMessages{Null: true}, PeriodMinutes: siteapi.NilFrequencyCapPeriodMinutes{Null: true},
	}}, updated.FrequencyCaps)
	assert.Equal(t, []siteapi.SiteSendingWindow{acmeWindow, onWhatsApp(acmeWindow)}, updated.SendingWindows)
	caps := env.Unscoped.FrequencyCap.Query().Where(frequencycap.WorkspaceID(fixtures.AcmeID)).AllX(t.Context())
	limits := lo.Map(caps, func(c *ent.FrequencyCap, _ int) *int { return c.MaxMessages })
	assert.Empty(t, lo.Compact(limits), "no cap keeps a limit")
}

func TestSiteBrandKitSaveTakesTheMembersOfTheBrandKitAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := withReadMembers(fakeBrandKitForm(gofakeit.New(1)))
	form.AccentColor = "#123456"

	saved, err := olga.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "#123456", saved.AccentColor)
	assertBrandKitStored(t, env, fixtures.InitechID, form)
}

// A Template written in the editor goes back with its document and the body built from it: the
// body beside the document is not read, and an edit of the document builds a new one.
func TestSiteTemplateUpdateBuildsTheBodyFromTheDocumentAlone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateAuthoredID)}
	form := withReadMembers(&siteapi.SiteUpdateTemplateInput{
		Doc: siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Second")),
	})

	updated, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.TemplateAuthoredID), updated.ID)
	assert.Equal(t, fixtures.TemplateAuthoredName, updated.Name)
	assert.Contains(t, updated.Body, "Second")
	assert.NotContains(t, updated.Body, "as read")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateAuthoredID)
	assert.Equal(t, updated.Body, stored.Body)
	assert.Contains(t, string(stored.Doc), "Second")
}

// A Template with nothing written yet reads a null document, which its update takes: the null
// keeps it empty, and the edit of the subject is saved.
func TestSiteTemplateUpdateTakesATemplateWithNoDocumentAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillUnwrittenID)}
	form := withReadMembers(&siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Hello")})
	form.Doc.SetToNull()

	updated, err := quinn.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, updated.Body)
	assert.Nil(t, updated.Doc)
	assert.Equal(t, "Unwritten", updated.Name)
	assert.Equal(t, "Hello", updated.Subject)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateQuillUnwrittenID)
	assert.Equal(t, "Hello", stored.Subject)
	assert.Empty(t, stored.Doc)
	assert.Empty(t, stored.Body)
}

func TestSiteDomainJoinSetTakesTheRevisionAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := withReadMembers(&siteapi.SiteSetDomainJoinInput{Enabled: true, NotifyMe: true})

	updated, err := john.SiteDomainJoinSet(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.Enabled)
	assert.True(t, updated.NotifyMe)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.True(t, stored.DomainJoinEnabled)
	assert.True(t, stored.DomainJoinNotify)
}
