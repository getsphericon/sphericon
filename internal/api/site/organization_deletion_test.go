package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organizationhold"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func deletionNames(list []siteapi.SiteOrganizationDeletionWorkspace) []string {
	return lo.Map(list, func(w siteapi.SiteOrganizationDeletionWorkspace, _ int) string { return w.Name })
}

// deletionBlocksOf are the deletion blocks of the Organization id, each as its key, message and link.
func deletionBlocksOf(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	blocks, err := testhelper.Module[*organizations.Module](env).DeletionBlocks(t.Context(), id)
	require.NoError(t, err)
	return lo.Map(blocks, func(b *ent.OrganizationDeletionBlock, _ int) string {
		return b.Key + ": " + b.Message + " " + lo.FromPtr(b.ActionURL)
	})
}

func TestSiteOrganizationsPreviewDeletionNamesTheWorkspacesAndTheBlocks(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner         string
		organization  int64
		live, deleted []string
		blocks        []siteapi.SiteOrganizationDeletionBlock
	}{
		"live and deleted Workspaces": {
			fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID,
			[]string{"Harbor Bakery", "Harbor Cycles", "Harbor Dental"}, []string{"Harbor Florist"}, []siteapi.SiteOrganizationDeletionBlock{},
		},
		"a deletion block": {
			fixtures.CinderOwnerCleoEmail, fixtures.CinderOrganizationID, []string{}, []string{},
			[]siteapi.SiteOrganizationDeletionBlock{{
				Message: "Settle the account first.", ActionURL: siteapi.NewNilSiteHoldActionURL("https://account.example.test/settle"),
			}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteOrganizationsPreviewDeletionParams{OrganizationID: eid(tc.organization)}

			preview, err := owner.SiteOrganizationsPreviewDeletion(t.Context(), params)

			require.NoError(t, err)
			live, deleted := deletionNames(preview.LiveWorkspaces), deletionNames(preview.DeletedWorkspaces)
			assert.Equal(t, tc.live, live)
			assert.Equal(t, tc.deleted, deleted)
			assert.Equal(t, tc.blocks, preview.Blocks)
		})
	}
}

// Marsh has one Workspace, deleted a day ago. The deletion ends its window at once, so it is due for erasure
// and no longer restored, and ends everything the Organization gave: roles, Invitations, holds and tokens.
func TestSiteOrganizationsDeleteEndsWhatTheOrganizationGave(t *testing.T) {
	env := testhelper.Setup(t)
	eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)
	params := siteapi.SiteOrganizationsDeleteParams{OrganizationID: eid(fixtures.MarshOrganizationID)}

	err := eda.SiteOrganizationsDelete(t.Context(), params)

	require.NoError(t, err)
	tombstone := env.DB.Organization.GetX(t.Context(), fixtures.MarshOrganizationID)
	assert.NotNil(t, tombstone.DeletedAt)
	assert.Empty(t, tombstone.Name)
	press := env.DB.Workspace.GetX(t.Context(), fixtures.MarshPressID)
	erasedFrom := press.DiscardedAt.Add(testhelper.DeletionWindow)
	due := !erasedFrom.After(time.Now())
	assert.True(t, due)
	holders := organizationRoleHolders(t, env, fixtures.MarshOrganizationID)
	assert.Empty(t, holders)
	pending := pendingInvitationsOf(t, env, fixtures.MarshOrganizationID)
	assert.Empty(t, pending)
	held, err := env.DB.OrganizationHold.Query().Where(organizationhold.OrganizationID(fixtures.MarshOrganizationID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, held)
	tokens, err := env.Unscoped.OrganizationToken.Query().Where(organizationtoken.OrganizationID(fixtures.MarshOrganizationID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, tokens)
	entries := env.OrganizationAuditEntries(t, fixtures.MarshOrganizationID, "organization.delete")
	actors := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string { return lo.FromPtr(e.ActorName) })
	assert.Equal(t, []string{fixtures.MarshOwnerEdaName}, actors)
}

// The refusal names what is in the way.
func TestSiteOrganizationsDeleteIsHeldBack(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner        string
		organization int64
		says         string
	}{
		"by live Workspaces": {
			fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID, "Harbor Bakery, Harbor Cycles, Harbor Dental",
		},
		"by a deletion block": {
			fixtures.CinderOwnerCleoEmail, fixtures.CinderOrganizationID, "Settle the account first. https://account.example.test/settle",
		},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteOrganizationsDeleteParams{OrganizationID: eid(tc.organization)}

			err := owner.SiteOrganizationsDelete(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
			message := testhelper.SiteMessage(refused)
			assert.Contains(t, message, tc.says)
			kept := env.DB.Organization.GetX(t.Context(), tc.organization)
			assert.Nil(t, kept.DeletedAt)
		})
	}
}

func TestSiteOrganizationsDeleteRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationsDeleteParams{OrganizationID: eid(fixtures.MarshOrganizationID)}

	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"an Owner of another":    {fixtures.TidewaterOwnerIvyEmail, http.StatusNotFound},
		"a Billing member of it": {fixtures.MarshBillingOtoEmail, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			err := actor.SiteOrganizationsDelete(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			kept := env.DB.Organization.GetX(t.Context(), fixtures.MarshOrganizationID)
			assert.Nil(t, kept.DeletedAt)
		})
	}
}

func TestOnSelfHostedSiteOrganizationsDeleteIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)
	params := siteapi.SiteOrganizationsDeleteParams{OrganizationID: eid(fixtures.MarshOrganizationID)}

	err := eda.SiteOrganizationsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := env.DB.Organization.GetX(t.Context(), fixtures.MarshOrganizationID)
	assert.Nil(t, kept.DeletedAt)
}

func TestOnSelfHostedSiteOrganizationsPreviewDeletionIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)
	params := siteapi.SiteOrganizationsPreviewDeletionParams{OrganizationID: eid(fixtures.MarshOrganizationID)}

	_, err := eda.SiteOrganizationsPreviewDeletion(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteUserGetMeOffersTheDeletionOnSaaSAlone(t *testing.T) {
	for mode, want := range map[config.Mode][]bool{
		config.ModeSaaS:       {true},
		config.ModeSelfHosted: {false},
	} {
		t.Run(string(mode), func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(mode))
			eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)

			me, err := eda.SiteUserGetMe(t.Context())

			require.NoError(t, err)
			deletable := lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) bool { return o.DeletionAvailable })
			assert.Equal(t, want, deletable)
		})
	}
}

// The deletion of Reed ended the window of Reed Press (TestSiteOrganizationsDeleteEndsWhatTheOrganizationGave),
// and the erase takes it as any other past its window.
func TestEraseDueErasesTheWorkspaceOfADeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	erase := newErase(env, time.Now)

	// test writes: the erase is the operation under test
	_, err := erase.EraseDue(t.Context())

	require.NoError(t, err)
	press := env.DB.Workspace.GetX(t.Context(), fixtures.ReedPressID)
	assert.NotNil(t, press.ErasedAt)
	assert.Empty(t, press.Name)
}

// Uma owned Reed, which is deleted: she is left with no Membership and no role, as a new User is.
func TestSiteFirstOrganizationGetAsksTheOwnerOfADeletedOrganizationForANewOne(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.ReedFormerOwnerUmaEmail)

	offer, err := uma.SiteFirstOrganizationGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: true, Name: "Reed"}, offer)
}

func TestSiteNewWorkspaceGetOffersNoDeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.ReedFormerOwnerUmaEmail)

	offer, err := uma.SiteNewWorkspaceGet(t.Context())

	require.NoError(t, err)
	assert.True(t, offer.OrganizationNameRequired)
	assert.Empty(t, offer.Organizations)
}

func TestSiteUserDeleteMeIsOpenToTheOwnerOfADeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActorProven(t, fixtures.ReedFormerOwnerUmaEmail)

	_, err := uma.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.ReedFormerOwnerUmaEmail)
	assert.False(t, exists)
}

// An Edition sets the block; core has no endpoint for it.
func TestSetDeletionBlockKeepsOneBlockOfEachKey(t *testing.T) {
	for name, tc := range map[string]struct {
		key  string
		want []string
	}{
		"a new key": {"review", []string{
			"account: Settle the account first. https://account.example.test/settle",
			"review: Wait for the review. https://account.example.test/review",
		}},
		"the key of a block": {fixtures.OrganizationDeletionBlockCinderKey, []string{
			"account: Wait for the review. https://account.example.test/review",
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			module := testhelper.Module[*organizations.Module](env)
			in := organizations.SetDeletionBlockInput{
				OrganizationID: fixtures.CinderOrganizationID, Key: tc.key,
				Message: "Wait for the review.", ActionURL: new("https://account.example.test/review"),
			}

			// test writes: the block is the operation under test
			err := module.SetDeletionBlock(t.Context(), in)

			require.NoError(t, err)
			blocks := deletionBlocksOf(t, env, fixtures.CinderOrganizationID)
			assert.Equal(t, tc.want, blocks)
		})
	}
}

func TestSetDeletionBlockFindsNoDeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*organizations.Module](env)
	in := organizations.SetDeletionBlockInput{
		OrganizationID: fixtures.ReedOrganizationID, Key: "account",
		Message: "Settle the account first.",
	}

	// test writes: the block's refusal is under test
	err := module.SetDeletionBlock(t.Context(), in)

	require.ErrorIs(t, err, organizations.ErrNotFound)
	blocks := deletionBlocksOf(t, env, fixtures.ReedOrganizationID)
	assert.Empty(t, blocks)
}

func TestClearDeletionBlockLeavesNothingInTheWay(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*organizations.Module](env)
	in := organizations.DeletionBlockKey{OrganizationID: fixtures.CinderOrganizationID, Key: fixtures.OrganizationDeletionBlockCinderKey}

	// test writes: clearing the block is the operation under test
	err := module.ClearDeletionBlock(t.Context(), in)

	require.NoError(t, err)
	blocks := deletionBlocksOf(t, env, fixtures.CinderOrganizationID)
	assert.Empty(t, blocks)
}
