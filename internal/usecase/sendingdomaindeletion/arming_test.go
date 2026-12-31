package sendingdomaindeletion_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestArmingAndRemovingTheRowsASendNeeds(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		refusal             error
	}{
		{"schedule after domain deletion", "domain", "schedule", broadcasts.ErrFromNotVerified},
		{"send after domain deletion", "domain", "send", broadcasts.ErrFromNotVerified},
		{"publish after domain deletion", "domain", "publish", automations.ErrUnverifiedFrom},
		{"change From after domain deletion", "domain", "edit", integrations.ErrFromNotVerified},
		{"publish after integration deletion", "integration", "publish", automations.ErrIntegrationNotFound},
		{"domain deletion after send", "send", "domain", nil},
		{"domain deletion after publish", "publish", "domain", nil},
		{"integration deletion after publish", "publish", "integration", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			env := testhelper.Setup(t, testhelper.Committed())
			s := env.DB.Scoped(fixtures.SendRaceID)
			sends := testhelper.Module[*broadcasts.Module](env)
			revision := testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastSendRaceDraftID)
			automation := testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationSendRaceID)
			relay := testhelper.IntegrationRevisionIn(ctx, t, s, fixtures.SendRaceRelayID)
			writers := map[string]func() error{
				"domain": func() error {
					return testhelper.Module[*sendingdomaindeletion.UseCase](env).Delete(ctx, s, fixtures.SendingDomainSendRaceID)
				},
				"integration": func() error {
					return testhelper.Module[*integrationdeletion.UseCase](env).Delete(ctx, s, fixtures.SendRaceRelayID)
				},
				"schedule": func() error {
					// test writes: the Schedule competes with the deletion under test
					_, err := sends.Schedule(ctx, s, fixtures.BroadcastSendRaceDraftID, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
					return err
				},
				"send": func() error {
					// test writes: the Send competes with the deletion under test
					_, err := sends.Send(ctx, s, fixtures.BroadcastSendRaceDraftID, revision)
					return err
				},
				"publish": func() error {
					// test writes: the Publish competes with the deletion under test
					_, err := testhelper.Module[*automations.Module](env).Publish(ctx, s, fixtures.AutomationSendRaceID, automation)
					return err
				},
				"edit": func() error {
					config := integrations.ConfigInput{Generic: &integrations.GenericConfig{ProviderID: providers.ID("smtp"), Channel: channels.Email, ConnectionID: new(int64(fixtures.ConnectionSendRaceID)), Values: map[string]string{"from": "new@" + fixtures.SendingDomainSendRaceDomain}}}
					// test writes: this change of From must see the deletion it waits for
					_, err := testhelper.Module[*integrations.Module](env).Update(ctx, s, fixtures.SendRaceRelayID, integrations.UpdateInput{Revision: &relay, Config: patch.Set(config)})
					return err
				},
			}
			errs := env.QueueBehindWorkspaceLock(t, s, testhelper.Writer{Name: tc.first, Run: writers[tc.first]}, testhelper.Writer{Name: tc.second, Run: writers[tc.second]})
			require.NoError(t, errs[tc.first])
			requireArmingRefusal(t, errs[tc.second], tc.refusal, tc.first)
		})
	}
}

func requireArmingRefusal(t *testing.T, err, want error, first string) {
	t.Helper()
	if want == nil {
		var used *liveuse.Error
		require.ErrorAs(t, err, &used)
		expected := liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationSendRaceID, Name: fixtures.AutomationSendRaceName}
		if first == "send" {
			expected = liveuse.User{Kind: liveuse.Broadcast, ID: fixtures.BroadcastSendRaceDraftID, Name: fixtures.BroadcastSendRaceDraftName}
		}
		require.Equal(t, []liveuse.User{expected}, used.Users)
		return
	}
	require.ErrorIs(t, err, want)
}

func TestDeletingADomainAfterAFromChangeSeesTheAutomationItNowServes(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WorkspaceMailThroughExecutor())
	s := env.DB.Scoped(fixtures.SendRaceID)
	automation := testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationSendRaceID)
	// test writes: the Publish makes the Automation live before its From moves.
	_, err := testhelper.Module[*automations.Module](env).Publish(ctx, s, fixtures.AutomationSendRaceID, automation)
	require.NoError(t, err)
	revision := testhelper.IntegrationRevisionIn(ctx, t, s, fixtures.SendRaceRelayID)
	config := integrations.ConfigInput{Generic: &integrations.GenericConfig{ProviderID: providers.ID("smtp"), Channel: channels.Email, ConnectionID: new(int64(fixtures.ConnectionSendRaceID)), Values: map[string]string{"from": "hello@" + fixtures.SendingDomainSendRaceNextDomain}}}
	errs := env.QueueBehindWorkspaceLock(t, s,
		testhelper.Writer{Name: "edit", Run: func() error {
			// test writes: changing the From moves the live Automation to the domain being deleted.
			_, err := testhelper.Module[*integrations.Module](env).Update(ctx, s, fixtures.SendRaceRelayID, integrations.UpdateInput{Revision: &revision, Config: patch.Set(config)})
			return err
		}},
		testhelper.Writer{Name: "delete", Run: func() error {
			return testhelper.Module[*sendingdomaindeletion.UseCase](env).Delete(ctx, s, fixtures.SendingDomainSendRaceNextID)
		}})
	require.NoError(t, errs["edit"])
	var used *liveuse.Error
	require.ErrorAs(t, errs["delete"], &used)
	require.Equal(t, []liveuse.User{{Kind: liveuse.Automation, ID: fixtures.AutomationSendRaceID, Name: fixtures.AutomationSendRaceName}}, used.Users)
}
