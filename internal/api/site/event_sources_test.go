package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/eventsourcekey"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

func acme() siteapi.EntityID { return testhelper.EID[siteapi.EntityID](fixtures.AcmeID) }

// issueKey opens access to a Website input.
func issueKey(t *testing.T, c *siteapi.Client, platform string) *siteapi.SiteEventSourceKeyResponse {
	t.Helper()
	listed := listEventSources(t, c)
	for i := range listed {
		source := &listed[i]
		if source.Platform == platform && source.InputName == "Website" {
			// test writes: reissuing is the operation under test and callers check the Key or resulting access.
			res, err := c.SiteEventSourcesCreateKey(t.Context(), siteapi.SiteEventSourcesCreateKeyParams{WorkspaceID: acme(), InputID: source.InputID})
			require.NoError(t, err)
			return res
		}
	}
	// test writes: first connection is the operation under test and callers check the Key or resulting access.
	res, err := c.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Website"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceID: acme(), Platform: platform})
	require.NoError(t, err)
	return res
}

func listEventSources(t *testing.T, c *siteapi.Client) []siteapi.SiteEventSourceResource {
	t.Helper()
	list, err := c.SiteEventSourcesList(t.Context(), siteapi.SiteEventSourcesListParams{WorkspaceID: acme()})
	require.NoError(t, err)
	return list
}

// eventInputKey is the value of the EventInputs Key of the prefix (fixtures/event_source_keys.yml).
func eventInputKey(prefix string) string {
	return credentials.EventSourceKey.Value(prefix, "event-inputs-"+prefix+"-secret00000000")
}

// storedInputKeys are the prefixes of the Keys the input holds, the oldest first, an expired one included.
func storedInputKeys(t *testing.T, env *testhelper.TestEnv, inputID int64) []string {
	t.Helper()
	keys := env.Unscoped.EventSourceKey.Query().Where(eventsourcekey.EventSourceInputID(inputID)).Order(ent.Asc(eventsourcekey.FieldID)).AllX(t.Context())
	return lo.Map(keys, func(key *ent.EventSourceKey, _ int) string { return key.Prefix })
}

// eventInputView is what the list says of an input and its Keys.
type eventInputView struct {
	State         siteapi.SiteEventSourceInputState
	ServerOnly    bool
	Key, Previous string
}

// Any Member reads the inputs, each with its state and the prefixes of the Keys that open it now: an expired
// predecessor is not one, and no Key is ever shown whole.
func TestSiteEventSourcesList(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.EventInputsMemberEmail)
	params := siteapi.SiteEventSourcesListParams{WorkspaceID: eid(fixtures.EventInputsID)}

	inputs, err := member.SiteEventSourcesList(t.Context(), params)

	require.NoError(t, err)
	views := lo.SliceToMap(inputs, func(input siteapi.SiteEventSourceResource) (siteapi.EntityID, eventInputView) {
		return input.InputID, eventInputView{input.State, input.ServerOnly, input.KeyPrefix.Value, input.PreviousKey.Value.Prefix}
	})
	active, disabled, archived := siteapi.SiteEventSourceInputStateActive, siteapi.SiteEventSourceInputStateDisabled, siteapi.SiteEventSourceInputStateArchived
	assert.Equal(t, map[siteapi.EntityID]eventInputView{
		eid(fixtures.EventInputsWebsiteID):        {State: active, Key: "inwebsitekey"},
		eid(fixtures.EventInputsBackendID):        {State: active, ServerOnly: true, Key: "inbackendkp2", Previous: "inbackendkp1"},
		eid(fixtures.EventInputsRotatingID):       {State: active, Key: "inrotatingp2", Previous: "inrotatingp1"},
		eid(fixtures.EventInputsRotatedID):        {State: active, Key: "inrotatedkp2"},
		eid(fixtures.EventInputsPausedID):         {State: disabled, Key: "inpausedkey2", Previous: "inpausedkey1"},
		eid(fixtures.EventInputsPausedRotatedID):  {State: disabled, Key: "inpausedrot2"},
		eid(fixtures.EventInputsArchivedID):       {State: archived},
		eid(fixtures.EventInputsArchivedPausedID): {State: archived},
		eid(fixtures.EventInputsDisconnectedID):   {State: active, ServerOnly: true},
	}, views)
	raw, err := json.Marshal(inputs)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "omes_")
}

func TestSiteEventSourcesListIsClosedToAnotherWorkspacesMember(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventSourcesListParams{WorkspaceID: eid(fixtures.EventInputsID)}

	_, err := john.SiteEventSourcesList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An owner and an admin connect an input and read its Key once. The first input of a platform makes its Event
// source, a later one joins it, and an input is a claim unless it is declared server-only.
func TestSiteEventSourcesAddInput(t *testing.T) {
	for name, tc := range map[string]struct {
		actor, platform string
		serverOnly      siteapi.OptBool
		trust           inputtrust.State
	}{
		"the first of a platform": {fixtures.EventInputsOwnerEmail, "rudderstack", siteapi.OptBool{}, inputtrust.Claim},
		"beside others":           {fixtures.EventInputsAdminEmail, "segment", siteapi.NewOptBool(true), inputtrust.ServerOnly},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: eid(fixtures.EventInputsID), Platform: tc.platform}
			form := fakeNewEventSourceForm(gofakeit.New(1))
			form.Name = "Checkout"
			form.ServerOnly = tc.serverOnly

			added, err := actor.SiteEventSourcesAddInput(t.Context(), form, params)

			require.NoError(t, err)
			key := credentials.EventSourceKey.Parse(added.Key)
			require.NotNil(t, key, "the Key is a well-formed value")
			assert.Equal(t, siteapi.NewNilString(key.Prefix), added.Resource.KeyPrefix)
			assert.True(t, added.Resource.KeyExpiresAt.Null)
			assert.True(t, added.Resource.KeyLastUsedAt.Null)
			assert.False(t, added.Resource.PreviousKey.Set)
			source := env.Unscoped.EventSource.Query().Where(eventsource.WorkspaceID(fixtures.EventInputsID), eventsource.Platform(tc.platform)).OnlyX(t.Context())
			input := env.Unscoped.EventSourceInput.GetX(t.Context(), testhelper.Key(added.Resource.InputID))
			assert.Equal(t, source.ID, input.EventSourceID)
			assert.Equal(t, "Checkout", input.Name)
			assert.Equal(t, tc.trust, input.TrustState)
			assert.True(t, input.Enabled)
			stored := env.Unscoped.EventSourceKey.Query().Where(eventsourcekey.EventSourceInputID(input.ID)).OnlyX(t.Context())
			assert.True(t, credentials.VerifySecret(key.Secret, stored.Hash))
		})
	}
}

func TestSiteEventSourcesAddInputRefusesAMember(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.EventInputsMemberEmail)
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceID: eid(fixtures.EventInputsID), Platform: "rudderstack"}
	form := fakeNewEventSourceForm(gofakeit.New(1))

	_, err := member.SiteEventSourcesAddInput(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	connected := env.Unscoped.EventSource.Query().Where(eventsource.WorkspaceID(fixtures.EventInputsID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.EventSourceEventInputsSegmentID}, connected)
}

// A disconnected input opens again under the same id and keeps its declaration.
func TestSiteEventSourcesCreateKey(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesCreateKeyParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsDisconnectedID)}

	issued, err := ivy.SiteEventSourcesCreateKey(t.Context(), params)

	require.NoError(t, err)
	key := credentials.EventSourceKey.Parse(issued.Key)
	require.NotNil(t, key, "the Key is a well-formed value")
	assert.Equal(t, params.InputID, issued.Resource.InputID)
	assert.True(t, issued.Resource.ServerOnly)
	stored := env.Unscoped.EventSourceKey.Query().Where(eventsourcekey.EventSourceInputID(fixtures.EventInputsDisconnectedID)).OnlyX(t.Context())
	assert.Equal(t, key.Prefix, stored.Prefix)
	assert.True(t, credentials.VerifySecret(key.Secret, stored.Hash))
}

// Revoking takes every Key of the input, a rotation's predecessor among them. The input stays, disconnected,
// with its declaration.
func TestSiteEventSourcesRevokeKeys(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsBackendID)}

	err := ivy.SiteEventSourcesRevokeKeys(t.Context(), params)

	require.NoError(t, err)
	keys := storedInputKeys(t, env, fixtures.EventInputsBackendID)
	assert.Empty(t, keys)
	input := env.Unscoped.EventSourceInput.GetX(t.Context(), fixtures.EventInputsBackendID)
	assert.Equal(t, inputtrust.ServerOnly, input.TrustState)
	assert.True(t, input.Enabled)
	assert.Nil(t, input.ArchivedAt)
}

func TestSiteEventSourcesUpdateRenamesAnInput(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesUpdateParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsWebsiteID)}
	form := fakeEventSourceForm(gofakeit.New(1))
	form.Name = "Storefront"

	renamed, err := ada.SiteEventSourcesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, renamed.Key.Set, "a rename issues no Key")
	input := env.Unscoped.EventSourceInput.GetX(t.Context(), fixtures.EventInputsWebsiteID)
	assert.Equal(t, "Storefront", input.Name)
	assert.Equal(t, inputtrust.Claim, input.TrustState)
	keys := storedInputKeys(t, env, fixtures.EventInputsWebsiteID)
	assert.Equal(t, []string{"inwebsitekey"}, keys)
}

// A server-only declaration gives the calls of an input more authority, so no Key issued before it keeps
// working: both Keys of a rotation go and a new one is answered once.
func TestSiteEventSourcesUpdateDeclaresAnInputServerOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesUpdateParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsRotatingID)}
	form := fakeEventSourceForm(gofakeit.New(1))
	form.ServerOnly = true

	declared, err := ada.SiteEventSourcesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, declared.Resource.ServerOnly)
	assert.False(t, declared.Resource.PreviousKey.Set)
	key := credentials.EventSourceKey.Parse(declared.Key.Value)
	require.NotNil(t, key, "the Key is a well-formed value")
	keys := storedInputKeys(t, env, fixtures.EventInputsRotatingID)
	assert.Equal(t, []string{key.Prefix}, keys)
}

// Lowering the trust takes authority away, so the Keys stay, a rotation's predecessor with its deadline.
func TestSiteEventSourcesUpdateTakesTheServerOnlyDeclarationBack(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesUpdateParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsBackendID)}
	form := fakeEventSourceForm(gofakeit.New(1))

	lowered, err := ada.SiteEventSourcesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, lowered.Resource.ServerOnly)
	assert.False(t, lowered.Key.Set)
	assert.Equal(t, "inbackendkp1", lowered.Resource.PreviousKey.Value.Prefix)
	keys := storedInputKeys(t, env, fixtures.EventInputsBackendID)
	assert.Equal(t, []string{"inbackendkp1", "inbackendkp2"}, keys)
	previous := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyBackendPreviousID)
	assert.WithinDuration(t, env.FixturesNow().Add(12*time.Hour), *previous.ExpiresAt, time.Second)
}

func TestSiteEventSourcesUpdateIsAuditedWithItsActor(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesUpdateParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsWebsiteID)}
	form := &siteapi.SiteUpdateEventSourceInput{Name: fixtures.EventInputsWebsiteName, ServerOnly: true}

	_, err := ada.SiteEventSourcesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.EventInputsID, "event_source_input.update")
	require.Equal(t, []string{fixtures.EventInputsWebsiteName}, auditTargetNames(entries))
	assert.Equal(t, "event_source_input", entries[0].TargetType)
	assert.Equal(t, string(eid(fixtures.EventInputsWebsiteID)), entries[0].TargetID)
	assert.Equal(t, fixtures.EventInputsAdminName, entries[0].Actor.Name)
	assert.Contains(t, entries[0].Diff, "trust_state")
}

func auditTargetNames(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.TargetName })
}

// A Key is in the Audit log by its prefix, and never its secret or its hash.
func TestSiteEventSourcesCreateKeyIsAuditedWithoutTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesCreateKeyParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsDisconnectedID)}

	issued, err := ivy.SiteEventSourcesCreateKey(t.Context(), params)

	require.NoError(t, err)
	key := credentials.EventSourceKey.Parse(issued.Key)
	require.NotNil(t, key, "the Key is a well-formed value")
	entries := env.AuditEntries(t, fixtures.EventInputsID, "event_source_key.create")
	require.Equal(t, []string{key.Prefix}, auditTargetNames(entries))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, fixtures.EventInputsOwnerName, entries[0].Actor.Name)
	diff, err := json.Marshal(entries[0].Diff)
	require.NoError(t, err)
	assert.NotContains(t, string(diff), key.Secret)
	assert.NotContains(t, string(diff), credentials.HashSecret(key.Secret))
}

func TestSiteEventSourcesRevokeKeysIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsWebsiteID)}

	err := ivy.SiteEventSourcesRevokeKeys(t.Context(), params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.EventInputsID, "event_source_key.delete")
	require.Equal(t, []string{"inwebsitekey"}, auditTargetNames(entries))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, fixtures.EventInputsOwnerName, entries[0].Actor.Name)
}

// eventInputStanding is what the writes of an input change on its row.
type eventInputStanding struct {
	Name     string
	Enabled  bool
	Trust    inputtrust.State
	Archived bool
	Keys     []string
}

func eventInputStandingOf(t *testing.T, env *testhelper.TestEnv, inputID int64) eventInputStanding {
	t.Helper()
	input := env.Unscoped.EventSourceInput.Query().Where(eventsourceinput.ID(inputID)).OnlyX(t.Context())
	return eventInputStanding{input.Name, input.Enabled, input.TrustState, input.ArchivedAt != nil, storedInputKeys(t, env, inputID)}
}

// eventInputWrites are the changes an existing input takes, each as one request.
var eventInputWrites = map[string]func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error{
	"create key": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		_, err := c.SiteEventSourcesCreateKey(ctx, siteapi.SiteEventSourcesCreateKeyParams{WorkspaceID: workspaceID, InputID: inputID})
		return err
	},
	"rotate key": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		_, err := c.SiteEventSourcesCreateKeyRotation(ctx, siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: workspaceID, InputID: inputID})
		return err
	},
	"retire key": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesRetireKey(ctx, siteapi.SiteEventSourcesRetireKeyParams{
			WorkspaceID: workspaceID, InputID: inputID, KeyID: eid(fixtures.EventInputsKeyWebsiteID),
		})
	},
	"revoke keys": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesRevokeKeys(ctx, siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceID: workspaceID, InputID: inputID})
	},
	"update": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		_, err := c.SiteEventSourcesUpdate(ctx, &siteapi.SiteUpdateEventSourceInput{Name: "Renamed", ServerOnly: true},
			siteapi.SiteEventSourcesUpdateParams{WorkspaceID: workspaceID, InputID: inputID})
		return err
	},
	"disable": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesDisable(ctx, siteapi.SiteEventSourcesDisableParams{WorkspaceID: workspaceID, InputID: inputID})
	},
	"enable": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesEnable(ctx, siteapi.SiteEventSourcesEnableParams{WorkspaceID: workspaceID, InputID: inputID})
	},
	"archive": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesArchive(ctx, siteapi.SiteEventSourcesArchiveParams{WorkspaceID: workspaceID, InputID: inputID})
	},
	"unarchive": func(ctx context.Context, c *siteapi.Client, workspaceID, inputID siteapi.EntityID) error {
		// test writes: the change of the input is the operation its callers check.
		return c.SiteEventSourcesUnarchive(ctx, siteapi.SiteEventSourcesUnarchiveParams{WorkspaceID: workspaceID, InputID: inputID})
	},
}

// Changing an input takes event_sources:manage (ADR 0300), and an input of another Workspace is not found.
func TestSiteEventSourceWritesRefuseWhoDoesNotManageTheInput(t *testing.T) {
	for who, tc := range map[string]struct {
		actor       string
		workspaceID int64
		status      int
	}{
		"a member":                      {fixtures.EventInputsMemberEmail, fixtures.EventInputsID, http.StatusForbidden},
		"an owner of another Workspace": {fixtures.OwnerJohnEmail, fixtures.AcmeID, http.StatusNotFound},
	} {
		for write, send := range eventInputWrites {
			t.Run(who+", "+write, func(t *testing.T) {
				env := testhelper.Setup(t)
				actor := env.SiteActor(t, tc.actor)

				err := send(t.Context(), actor, eid(tc.workspaceID), eid(fixtures.EventInputsWebsiteID))

				testhelper.SiteRefusal(t, err, tc.status)
				standing := eventInputStandingOf(t, env, fixtures.EventInputsWebsiteID)
				assert.Equal(t, eventInputStanding{fixtures.EventInputsWebsiteName, true, inputtrust.Claim, false, []string{"inwebsitekey"}}, standing)
			})
		}
	}
}

// A working Key is replaced by a rotation and never by another Key, one rotation runs at a time, and an
// archived input takes no change until it is restored.
func TestSiteEventSourceWritesRefuseWhatTheStateDoesNotTake(t *testing.T) {
	archived := eventInputStanding{fixtures.EventInputsArchivedName, true, inputtrust.Claim, true, []string{}}
	for name, tc := range map[string]struct {
		write   string
		inputID int64
		want    eventInputStanding
	}{
		"a Key beside a working one": {"create key", fixtures.EventInputsWebsiteID,
			eventInputStanding{fixtures.EventInputsWebsiteName, true, inputtrust.Claim, false, []string{"inwebsitekey"}}},
		"a rotation during another": {"rotate key", fixtures.EventInputsRotatingID,
			eventInputStanding{fixtures.EventInputsRotatingName, true, inputtrust.Claim, false, []string{"inrotatingp1", "inrotatingp2"}}},
		"a rotation without a Key": {"rotate key", fixtures.EventInputsDisconnectedID,
			eventInputStanding{fixtures.EventInputsDisconnectedName, true, inputtrust.ServerOnly, false, []string{}}},
		"a Key of an archived input":    {"create key", fixtures.EventInputsArchivedID, archived},
		"a change of an archived input": {"update", fixtures.EventInputsArchivedID, archived},
		"disabling an archived input":   {"disable", fixtures.EventInputsArchivedID, archived},
		"enabling an archived input": {"enable", fixtures.EventInputsArchivedPausedID,
			eventInputStanding{fixtures.EventInputsArchivedPausedName, false, inputtrust.Claim, true, []string{}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)

			err := eventInputWrites[tc.write](t.Context(), ivy, eid(fixtures.EventInputsID), eid(tc.inputID))

			refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.NotEmpty(t, testhelper.SiteMessage(refusal))
			standing := eventInputStandingOf(t, env, tc.inputID)
			assert.Equal(t, tc.want, standing)
		})
	}
}
