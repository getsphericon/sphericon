package testhelper

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// DemoteVehementAdmin makes Vehement's admin (VehementAdminMembership) a member, as its Owner Val
// does in the console: the request after it reads the lower Role.
func (env *TestEnv) DemoteVehementAdmin(t *testing.T) {
	t.Helper()
	// test writes: the helper is the Owner's demotion of Vehement's admin, whose effect on the admin's next request every caller compares with the request before it
	_, err := env.SiteActor(t, fixtures.VehementOwnerValEmail).SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: EID[siteapi.EntityID](fixtures.VehementID), MembershipID: EID[siteapi.EntityID](fixtures.VehementAdminMembershipID)})
	require.NoError(t, err)
}

// ListContactsWith is the error /api answers a contacts list on the bearer with: nil when it lists.
func (env *TestEnv) ListContactsWith(t *testing.T, bearer string) error {
	t.Helper()
	_, err := env.ExternalWithToken(t, bearer).ContactsList(t.Context(), externalapi.ContactsListParams{})
	return err
}

// IdentifyVisitor identifies Acme's Visitor by the email through the tracker's collect key.
func (env *TestEnv) IdentifyVisitor(t *testing.T, visitorID, email string) {
	t.Helper()
	// test writes: the helper is the claimed (public key) Identify, whose result for the Visitor's chat, binding or stitched activity every caller asserts
	_, err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: visitorID, Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(email)),
	})
	require.NoError(t, err)
}

// AttentionItemAbout is the item of the Needs attention report of that kind about the subject id.
func AttentionItemAbout(items []siteapi.SiteAttentionItem, kind siteapi.AttentionKind, id int64) (siteapi.SiteAttentionItem, bool) {
	return lo.Find(items, func(i siteapi.SiteAttentionItem) bool {
		return i.Kind == kind && !i.Subject.Null && AttentionSubjectOf(i.Subject.Value).ID == EID[siteapi.EntityID](id)
	})
}

// AttentionSubjectRef is the id and the name of what a Needs attention item is about, whatever
// its type; an Event source's name is its platform.
type AttentionSubjectRef struct {
	ID   siteapi.EntityID
	Name string
}

// AttentionSubjectOf reads the id and the name of the subject's arm.
func AttentionSubjectOf(s siteapi.SiteAttentionSubject) AttentionSubjectRef {
	sum := s.OneOf
	switch sum.Type {
	case siteapi.SiteAttentionBroadcastSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionBroadcastSubject.ID, Name: sum.SiteAttentionBroadcastSubject.Name}
	case siteapi.SiteAttentionSendingDomainSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionSendingDomainSubject.ID, Name: sum.SiteAttentionSendingDomainSubject.Name}
	case siteapi.SiteAttentionSendingDomainEnvelopeSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionSendingDomainEnvelopeSubject.ID, Name: sum.SiteAttentionSendingDomainEnvelopeSubject.Name}
	case siteapi.SiteAttentionIntegrationSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionIntegrationSubject.ID, Name: sum.SiteAttentionIntegrationSubject.Name}
	case siteapi.SiteAttentionConnectionSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionConnectionSubject.ID, Name: sum.SiteAttentionConnectionSubject.Name}
	case siteapi.SiteAttentionAutomationSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionAutomationSubject.ID, Name: sum.SiteAttentionAutomationSubject.Name}
	case siteapi.SiteAttentionWebhookEndpointSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionWebhookEndpointSubject.ID, Name: sum.SiteAttentionWebhookEndpointSubject.Name}
	case siteapi.SiteAttentionEventSourceSubjectSiteAttentionSubjectSum:
		return AttentionSubjectRef{ID: sum.SiteAttentionEventSourceSubject.ID, Name: sum.SiteAttentionEventSourceSubject.Platform}
	}
	return AttentionSubjectRef{}
}
