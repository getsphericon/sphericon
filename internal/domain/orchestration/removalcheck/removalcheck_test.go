package removalcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// underLock runs check in a transaction of the Workspace holding its lock (ADR 0099, ADR 0108), as
// every removal that checks a row runs it, and returns what it answered.
func underLock(t *testing.T, env *testhelper.TestEnv, workspaceID int64, check func(*scoped.WorkspaceLocked) error) error {
	t.Helper()
	_, answer := testhelper.UnderWorkspaceLock(t, env.Bus, scoped.New(env.DB, workspaceID), func(l *scoped.WorkspaceLocked) (struct{}, error) {
		return struct{}{}, check(l)
	})
	return answer
}

// A Tag is in Definition use through a Segment's Condition, a step of a kept Automation and a kept
// Rule (in a Condition leaf or a tag Action), each named in that order and by id order.
func TestATagNamedByDefinitionsIsRefusedNamingThemInOrder(t *testing.T) {
	env := testhelper.Setup(t)

	vip := underLock(t, env, fixtures.AcmeID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagVipName)
	})
	newsletter := underLock(t, env, fixtures.AcmeID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagNewsletterName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationTagOnEngagementID, Name: fixtures.AutomationTagOnEngagementName},
		{Kind: liveuse.Rule, ID: fixtures.RuleVipOnlyID, Name: fixtures.RuleVipOnlyName},
		{Kind: liveuse.Rule, ID: fixtures.RuleMultiTriggerID, Name: fixtures.RuleMultiTriggerName},
	}}, vip)
	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Segment, ID: fixtures.SegmentNewsletterReadersID, Name: fixtures.SegmentNewsletterReadersName},
	}}, newsletter)
}

// The Segment version an armed Broadcast pinned keeps the Tag's name, so it holds the Tag on its own
// (ADR 0316).
func TestATagNamedOnlyInAnArmedBroadcastsPinnedVersionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	refused := underLock(t, env, fixtures.AcmeID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagRenewalDueName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastScheduledRenewalID, Name: fixtures.BroadcastScheduledRenewalName},
	}}, refused)
}

func TestATagNothingNamesPasses(t *testing.T) {
	env := testhelper.Setup(t)

	answer := underLock(t, env, fixtures.AcmeID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagUnusedName)
	})

	assert.NoError(t, answer)
}

// A retype is refused while a Segment tests the field with a leaf the new type does not take; a
// leaf every type takes (notNull) does not hold the type. Duff's "Ends soon" tests ends_on with a
// moment test, "Has it" only that has_it is there.
func TestACustomFieldRetypeIsRefusedOnlyByALeafTheNewTypeDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)

	endsOn := underLock(t, env, fixtures.DuffID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDuffEndsOnKey, customfieldtype.String)
	})
	hasIt := underLock(t, env, fixtures.DuffID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDuffHasItKey, customfieldtype.String)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectCustomField, Users: []liveuse.User{
		{Kind: liveuse.Segment, ID: fixtures.SegmentDuffEndsSoonID, Name: fixtures.SegmentDuffEndsSoonName},
	}}, endsOn)
	assert.NoError(t, hasIt)
}

// The default Integration is in Live use through the scheduled and the sending Broadcast that name
// none and the active Automation that sends email: Broadcasts first, then Automations.
func TestAnIntegrationLiveWorkSendsThroughIsRefusedNamingItInOrder(t *testing.T) {
	env := testhelper.Setup(t)

	refused := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Integration(t.Context(), s, fixtures.IntegrationMeridianDefaultID)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectIntegration, Users: []liveuse.User{
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastMeridianScheduledID, Name: fixtures.BroadcastMeridianScheduledName},
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastMeridianSendingID, Name: fixtures.BroadcastMeridianSendingName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationMeridianWelcomeID, Name: fixtures.AutomationMeridianWelcomeName},
	}}, refused)
}

// A draft's email sends nothing until it is armed, so an Integration only a draft names passes.
func TestAnIntegrationOnlyADraftSendsThroughPasses(t *testing.T) {
	env := testhelper.Setup(t)

	answer := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Integration(t.Context(), s, fixtures.IntegrationMeridianDraftOnlyID)
	})

	assert.NoError(t, answer)
}

// A Sending domain is used through the From a send's email goes out with: a Broadcast and an
// Automation step with no From of their own send from the From of the Integration they go through,
// read from the sender the resolver builds for it.
func TestASendingDomainIsRefusedThroughTheFromOfTheIntegrationASendGoesThrough(t *testing.T) {
	env := testhelper.Setup(t)

	refused := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).SendingDomain(t.Context(), s, fixtures.SendingDomainMeridianRelayDomain)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectSendingDomain, Users: []liveuse.User{
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastMeridianViaRelayID, Name: fixtures.BroadcastMeridianViaRelayName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationMeridianViaRelayID, Name: fixtures.AutomationMeridianViaRelayName},
	}}, refused)
}

// A paused account builds no sender, yet the sends through its Integration go out from its From once
// it resumes: the stored From holds the domain all the same.
func TestASendingDomainIsRefusedThroughTheFromOfAnIntegrationWhoseAccountIsPaused(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.MeridianID)
	relay, err := s.Integration().Get(t.Context(), fixtures.IntegrationMeridianRelayID)
	require.NoError(t, err)
	// test writes: the account the relay sends through, paused
	_, err = testhelper.Module[*connections.Module](env).SetPaused(t.Context(), s, *relay.ConnectionID, true)
	require.NoError(t, err)

	refused := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).SendingDomain(t.Context(), s, fixtures.SendingDomainMeridianRelayDomain)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectSendingDomain, Users: []liveuse.User{
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastMeridianViaRelayID, Name: fixtures.BroadcastMeridianViaRelayName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationMeridianViaRelayID, Name: fixtures.AutomationMeridianViaRelayName},
	}}, refused)
}

// A Broadcast's own From uses its domain; a failed Broadcast is history and holds none.
func TestASendingDomainIsRefusedThroughABroadcastsOwnFromAndNotByHistory(t *testing.T) {
	env := testhelper.Setup(t)

	news := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).SendingDomain(t.Context(), s, fixtures.SendingDomainMeridianNewsDomain)
	})
	mail := underLock(t, env, fixtures.MeridianID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).SendingDomain(t.Context(), s, fixtures.SendingDomainMeridianMailDomain)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectSendingDomain, Users: []liveuse.User{
		{Kind: liveuse.Broadcast, ID: fixtures.BroadcastMeridianFromNewsID, Name: fixtures.BroadcastMeridianFromNewsName},
	}}, news)
	assert.NoError(t, mail)
}

// The postal address is held by the marketing email still to send, whose footer carries it (ADR
// 0156): Acme's scheduled email Broadcast and its active Automation with an email step.
func TestThePostalAddressIsHeldByTheMarketingEmailStillToSend(t *testing.T) {
	env := testhelper.Setup(t)

	refused := underLock(t, env, fixtures.AcmeID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).PostalAddress(t.Context(), s)
	})

	used, ok := liveuse.As(refused)
	require.True(t, ok, "a *liveuse.Error")
	assert.Equal(t, liveuse.SubjectPostalAddress, used.What)
	assert.Contains(t, used.Users, liveuse.User{Kind: liveuse.Broadcast, ID: fixtures.BroadcastScheduledID, Name: fixtures.BroadcastScheduledName})
	assert.Contains(t, used.Users, liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationHoldDemoID, Name: fixtures.AutomationHoldDemoName})
}

// A text carries no address: the scheduled SMS Broadcast of TextScheduled does not hold it.
func TestATextStillToSendDoesNotHoldThePostalAddress(t *testing.T) {
	env := testhelper.Setup(t)

	answer := underLock(t, env, fixtures.TextScheduledID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).PostalAddress(t.Context(), s)
	})

	assert.NoError(t, answer)
}
