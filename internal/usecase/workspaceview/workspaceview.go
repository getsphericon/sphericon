// Package workspaceview is the use case of the Workspace view (ADR 0111, amended by #1218): the
// operations of the Workspace screens, each of which answers with the Workspace summary (GLOSSARY)
// as the caller sees it. The summary is built once below /site and /api, which map the same values
// into their own contracts. It reads identity (the Workspace and, for a User, the Memberships) and
// sending (the Holds on the Workspace, its Send cap with the last 24 hours of sends and the lengths
// a message is written against), so it is a use case, not a module of either context.
//
// A member reads it as a View: the summary with their Membership and their grace under the
// Workspace's Two-factor requirement, which a strong session meets. Every operation of a member on
// a Workspace that answers with that View is here, since use cases do not import each other and a
// driver makes one call: the change in identity and the read of sending that follows it are one
// operation. Those are the changes of its settings, creating a Workspace (ADR 0043: the Workspace
// with its Owner Membership and the Send cap it starts with, read from suspension's default, ADR
// 0067, ADR 0146) and restoring one inside its
// deletion window. What depends on the surface (the Permissions a Role maps to, the Instance's own
// addresses) is the surface's mapping.
//
// It takes the bus's raw transactions: a Workspace being created belongs to no scope until it
// exists, and a deleted one has no scope its Owner can reach until it is restored.
package workspaceview

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/smsrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Summary is one Workspace's summary.
type Summary struct {
	Workspace *ent.Workspace
	// Holds are the Holds its owner sees on its sending: the pending deletion and the active Staff
	// holds (holds.Standing).
	Holds []*ent.Hold
	// SendCap is the Send cap the send path enforces with the sends of the last 24 hours (ADR
	// 0067); nil when none applies.
	SendCap *providerlimit.SendCapStatus
	// ShortLinkLength is how long a short tracked link of the Workspace is, 0 when the Instance
	// tracks no links; SMSMaxLength is the longest text an SMS goes out as. The SMS counter
	// counts against both.
	ShortLinkLength int
	SMSMaxLength    smsrender.Limit
	// TrackingTarget is the host a Tracking domain's CNAME points at, "" when the Instance has none.
	TrackingTarget string
	// SecondFactorRequirementGraceEndsAt is when the grace of the members the Workspace had when
	// its Two-factor requirement began ends (ADR 0020); nil without a requirement.
	SecondFactorRequirementGraceEndsAt *time.Time
	// ConsentStatementRequired is whether the Workspace must still state that its list consented
	// before its marketing email is armed (outboundmessages.Module.ConsentStatementRequired, ADR 0268).
	ConsentStatementRequired bool
	// ConsentStatementRequiredWithoutConfirmedOptIn is whether turning confirmed opt-in off would
	// make it required, so the switch asks for it in the same request
	// (outboundmessages.Module.ConsentStatementRequiredWithoutConfirmedOptIn).
	ConsentStatementRequiredWithoutConfirmedOptIn bool
	// ConsentStatedBy is the email of the User who stated it, nil while it is not stated or once that
	// User is deleted.
	ConsentStatedBy *emailaddress.Address
}

// View is the summary of a Workspace as one of its members sees it.
type View struct {
	// Membership is the member's, its User loaded and its Workspace the one the summary read.
	Membership *ent.Membership
	Summary    Summary
	// SecondFactorGraceEndsAt is when the member's grace under the Workspace's Two-factor
	// requirement ends (ADR 0020), nil when none applies: the Workspace has no requirement, the
	// User has a Second factor, or the session is strong.
	SecondFactorGraceEndsAt *time.Time
	// SecondFactorWithheld is whether that grace is over: the requirement withholds the Workspace
	// from the member (secondfactors.Module.CheckRequirement) until they enroll.
	SecondFactorWithheld bool
}

// UpdateInput renames the Workspace and, when PostalAddress is set, sets its postal address (null
// clears it, refused while marketing email is armed).
type UpdateInput struct {
	// Revision is the Workspace's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision      *int64
	Name          string
	PostalAddress patch.Field[postaladdress.Address]
}

// SetTimezoneInput is a change of the Workspace time zone: the IANA zone, made on Revision (ADR 0119).
type SetTimezoneInput struct {
	Revision *int64
	Zone     string
}

// SetEngagementTrackingDefaultInput is a change of the Workspace's Engagement tracking default (ADR
// 0120), made on Revision (ADR 0119).
type SetEngagementTrackingDefaultInput struct {
	Revision *int64
	Default  workspace.EngagementTrackingDefault
}

// SetTrackerConsentInput changes the Workspace's browser tracking policy (ADR 0296).
type SetTrackerConsentInput struct {
	Revision              *int64
	RequireTrackerConsent bool
}

// SetLinkIdentityInput is a change of the Workspace's Link identity token settings (ADR 0160): the
// switch and the hostnames of its sites, made on Revision (ADR 0119).
type SetLinkIdentityInput struct {
	Revision            *int64
	LinkIdentityEnabled bool
	LinkIdentityHosts   []string
}

// SetSecondFactorRequirementInput switches the Two-factor requirement on (Required) or off, made on
// Revision (ADR 0119); nil names none (ADR 0205).
type SetSecondFactorRequirementInput struct {
	Revision *int64
	Required bool
}

// UseCase reads the Workspace view, and makes the changes of a Workspace that answer with it.
type UseCase struct {
	bus             *events.Bus
	users           *users.Module
	workspaces      *workspaces.Module
	memberships     *memberships.Module
	defaultSendCap  *suspension.DefaultSendCap
	instance        *instancestates.Module
	secondFactors   *secondfactors.Module
	holds           *holds.Holds
	outbound        *outboundmessages.Module
	trackingDomains *trackingdomains.Module
	removalCheck    *removalcheck.Module
	confirmations   *confirmations.Module
	unchecked       *workspacesunchecked.Module
	now             func() time.Time
}

// Modules are the modules the use case reads and changes the Workspace through. RemovalCheck finds the marketing email still to send that holds the postal address
// (ADR 0156); Confirmations records the grandfathered Confirmations turning confirmed opt-in on
// asserts (ADR 0013); DefaultSendCap is the Send cap a created Workspace starts with (ADR 0146).
type Modules struct {
	Users           *users.Module
	Workspaces      *workspaces.Module
	Memberships     *memberships.Module
	DefaultSendCap  *suspension.DefaultSendCap
	Instance        *instancestates.Module
	SecondFactors   *secondfactors.Module
	Holds           *holds.Holds
	Outbound        *outboundmessages.Module
	TrackingDomains *trackingdomains.Module
	RemovalCheck    *removalcheck.Module
	Confirmations   *confirmations.Module
}

// New builds the use case over the bus whose transactions create and restore a Workspace and the
// modules it reads and changes; now is the Instance clock a restore measures the deletion window on
// (the unchecked operations it builds, workspacesunchecked.New) and that bounds the withdrawal a
// default turned to dont_track queues.
func New(bus *events.Bus, mods Modules, now func() time.Time) *UseCase {
	return &UseCase{
		bus: bus, users: mods.Users, workspaces: mods.Workspaces, memberships: mods.Memberships,
		defaultSendCap: mods.DefaultSendCap, instance: mods.Instance, secondFactors: mods.SecondFactors,
		holds: mods.Holds, outbound: mods.Outbound, trackingDomains: mods.TrackingDomains,
		removalCheck: mods.RemovalCheck, confirmations: mods.Confirmations, unchecked: workspacesunchecked.New(bus, now), now: now,
	}
}

// Of is the summary of the Workspace of the scope s.
func (u *UseCase) Of(ctx context.Context, s *ent.Scoped) (Summary, error) {
	ws, err := u.workspaces.Get(ctx, s)
	if err != nil {
		return Summary{}, err
	}
	return u.summarize(ctx, s, ws)
}

// OfMembers is the View of every live Workspace the User is a member of, oldest Workspace first,
// each read in its own scope as the User; strongSession is whether the User's session meets the
// Two-factor requirement by itself (Caller.StrongSession).
func (u *UseCase) OfMembers(ctx context.Context, userID int64, strongSession bool) ([]View, error) {
	ms, err := u.memberships.OfUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	sums, err := u.summarizeAll(ctx, lo.Map(ms, func(m *ent.Membership, _ int) *ent.Workspace { return m.Edges.Workspace }))
	if err != nil {
		return nil, err
	}
	views := make([]View, len(ms))
	for i, m := range ms {
		views[i] = View{Membership: m, Summary: sums[i]}
	}
	if err := u.withGrace(ctx, views, strongSession); err != nil {
		return nil, err
	}
	return views, nil
}

// One is the View of the Workspace of s for the caller, as OfMembers answers it for each.
func (u *UseCase) One(ctx context.Context, s *ent.Scoped, c memberships.Caller) (View, error) {
	ws, err := u.workspaces.Get(ctx, s)
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// UpdateResult includes advice about the address submitted in this update.
type UpdateResult struct {
	View

	PostalCodeWarning bool
}

// Update renames the Workspace of s and sets its postal address (workspacesunchecked.Module.EditIn) and
// answers its View for the caller. Clearing an address the Workspace has is refused with the
// Removal check's *liveuse.Error naming them while marketing email is armed (ADR 0156); saving an
// empty address over none, as a rename does, is not checked. The check and the edit run in one
// transaction under the Workspace lock, which Schedule, Send and Publish take too, so none of them
// arms an email between the check and the write.
func (u *UseCase) Update(ctx context.Context, s *ent.Scoped, c memberships.Caller, in UpdateInput) (UpdateResult, error) {
	var ws *ent.Workspace
	err := u.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		edit, err := u.unchecked.EditIn(ctx, wl, workspacesunchecked.EditInput{
			Revision: in.Revision, Name: in.Name, PostalAddress: in.PostalAddress,
		})
		if err != nil {
			return err
		}
		if edit.ClearsPostalAddress() {
			if err := u.removalCheck.PostalAddress(ctx, wl); err != nil {
				return err
			}
		}
		ws, err = u.unchecked.ApplyEdit(ctx, wl, edit)
		return err
	})
	if err != nil {
		return UpdateResult{}, err
	}
	view, err := u.view(ctx, s, c.Membership, c.StrongSession, ws)
	if err != nil {
		return UpdateResult{}, err
	}
	result := UpdateResult{View: view}
	if _, set := in.PostalAddress.Get(); set {
		result.PostalCodeWarning = workspaces.PostalAddress(ws).HasPostalCodeWarning()
	}
	return result, nil
}

// SetTimezone sets the time zone of the Workspace of s (workspaces.Module.SetTimezone, ADR 0057)
// and answers its View for the caller.
func (u *UseCase) SetTimezone(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetTimezoneInput) (View, error) {
	ws, err := u.workspaces.SetTimezone(ctx, s, in.Revision, in.Zone)
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// SetEngagementTrackingDefault sets the Engagement tracking default of the Workspace of s
// (workspaces.Module.SetEngagementTrackingDefault, ADR 0120) and answers its View for the caller.
// Turning it from track to dont_track queues, in the transaction of the change, the withdrawal of
// the tracking of every message created until then to a Destination without a granted
// (outboundmessages.WithdrawUngrantedArgs), which deletes nothing. Turning it back to track queues
// nothing and restores nothing, and a turn to the value it has changes nothing.
func (u *UseCase) SetEngagementTrackingDefault(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetEngagementTrackingDefaultInput) (View, error) {
	var ws *ent.Workspace
	err := u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		was, err := u.workspaces.Get(ctx, ts)
		if err != nil {
			return err
		}
		if ws, err = u.workspaces.SetEngagementTrackingDefault(ctx, ts, in.Revision, in.Default); err != nil {
			return err
		}
		if was.EngagementTrackingDefault == ws.EngagementTrackingDefault || ws.EngagementTrackingDefault != workspace.EngagementTrackingDefaultDontTrack {
			return nil
		}
		return q.Enqueue(ctx, outboundmessages.WithdrawUngrantedArgs{WorkspaceID: ws.ID, Before: u.now()}, nil)
	})
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// SetTrackerConsent sets the browser tracking policy of the Workspace and returns the caller's view.
func (u *UseCase) SetTrackerConsent(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetTrackerConsentInput) (View, error) {
	ws, err := u.workspaces.SetTrackerConsent(ctx, s, in.Revision, in.RequireTrackerConsent)
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// SetLinkIdentity sets the Link identity token settings of the Workspace of s
// (workspaces.Module.SetLinkIdentity, ADR 0160) and answers its View for the caller.
func (u *UseCase) SetLinkIdentity(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetLinkIdentityInput) (View, error) {
	ws, err := u.workspaces.SetLinkIdentity(ctx, s, in.Revision, workspaces.SetLinkIdentityInput{Enabled: in.LinkIdentityEnabled, Hosts: in.LinkIdentityHosts})
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// SetSecondFactorRequirement switches the Two-factor requirement of the Workspace of s on, from
// now, or off (workspaces.Module.SetSecondFactorRequirement, which tells the Users without a
// Second factor when it goes on) and answers its View for the caller, whose grace starts with it.
func (u *UseCase) SetSecondFactorRequirement(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetSecondFactorRequirementInput) (View, error) {
	ws, err := u.workspaces.SetSecondFactorRequirement(ctx, s, workspaces.SetSecondFactorRequirementInput{
		Revision: in.Revision, Required: in.Required,
	})
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// StateConsent records the Consent statement of the Workspace of s, stated by the caller (ADR 0268;
// workspaces.Module.StateConsent: once, never withdrawn, a second statement changes nothing), and
// answers its View for the caller.
func (u *UseCase) StateConsent(ctx context.Context, s *ent.Scoped, c memberships.Caller) (View, error) {
	ws, err := u.workspaces.StateConsent(ctx, s, c.Membership.UserID)
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// view is the View of the Workspace ws of s for the caller, ws as it reads now: the caller's
// Membership takes it in place of the one it was loaded with, so the grace follows a change of
// the requirement.
func (u *UseCase) view(ctx context.Context, s *ent.Scoped, member *ent.Membership, strongSession bool, ws *ent.Workspace) (View, error) {
	sum, err := u.summarize(ctx, s, ws)
	if err != nil {
		return View{}, err
	}
	m := *member
	m.Edges.Workspace = ws
	views := []View{{Membership: &m, Summary: sum}}
	if err := u.withGrace(ctx, views, strongSession); err != nil {
		return View{}, err
	}
	return views[0], nil
}

// withGrace sets each View's grace end and whether it is over, read for all of them at once on the
// Instance clock; a strong session has none.
func (u *UseCase) withGrace(ctx context.Context, views []View, strongSession bool) error {
	if strongSession || len(views) == 0 {
		return nil
	}
	ms := lo.Map(views, func(v View, _ int) *ent.Membership { return v.Membership })
	ends, err := u.secondFactors.Deadlines(ctx, ms)
	if err != nil {
		return err
	}
	now := u.now()
	for i := range views {
		if end, ok := ends[views[i].Membership.ID]; ok {
			views[i].SecondFactorGraceEndsAt = &end
			views[i].SecondFactorWithheld = !now.Before(end)
		}
	}
	return nil
}

// summarizeAll reads the summary of each Workspace of wss, in order, through the batched reads of
// the modules that own them (the standing Holds, the Send cap with its sends, the serving host of the
// Tracking domain behind the short link length): the queries run are the same for any number of
// Workspaces. summarize is the read of one.
func (u *UseCase) summarizeAll(ctx context.Context, wss []*ent.Workspace) ([]Summary, error) {
	ids := lo.Map(wss, func(ws *ent.Workspace, _ int) int64 { return ws.ID })
	standings, err := u.holds.StandingsWith(ctx, wss)
	if err != nil {
		return nil, err
	}
	sendCaps, err := u.outbound.SendCapStatuses(ctx, wss)
	if err != nil {
		return nil, err
	}
	linkLengths, err := u.outbound.ShortLinkLengths(ctx, ids)
	if err != nil {
		return nil, err
	}
	staters, err := u.consentStaters(ctx, wss)
	if err != nil {
		return nil, err
	}
	return lo.Map(wss, func(ws *ent.Workspace, _ int) Summary {
		return u.summaryOf(ws, standings[ws.ID].Holds(), sendCaps[ws.ID], linkLengths[ws.ID], staters)
	}), nil
}

// summarize reads the summary of the Workspace ws through s, its scope. ws is its row as it reads
// now, after any change the caller made: its standing is read from it.
func (u *UseCase) summarize(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (Summary, error) {
	standing, err := u.holds.StandingWith(ctx, s, ws)
	if err != nil {
		return Summary{}, err
	}
	sendCap, err := u.outbound.SendCapStatus(ctx, s, ws)
	if err != nil {
		return Summary{}, err
	}
	linkLength, err := u.outbound.ShortLinkLength(ctx, s)
	if err != nil {
		return Summary{}, err
	}
	staters, err := u.consentStaters(ctx, []*ent.Workspace{ws})
	if err != nil {
		return Summary{}, err
	}
	return u.summaryOf(ws, standing.Holds(), sendCap, linkLength, staters), nil
}

// consentStaters reads the email of the User who stated each Workspace's Consent statement, by User
// id.
func (u *UseCase) consentStaters(ctx context.Context, wss []*ent.Workspace) (map[int64]emailaddress.Address, error) {
	ids := lo.FilterMap(wss, func(ws *ent.Workspace, _ int) (int64, bool) {
		return lo.FromPtr(ws.ConsentStatedBy), ws.ConsentStatedBy != nil
	})
	return u.users.EmailsOf(ctx, ids)
}

// summaryOf is the Summary of ws from the parts a read of one or of many has read: the one place a
// Summary is built.
func (u *UseCase) summaryOf(ws *ent.Workspace, held []*ent.Hold, sendCap *providerlimit.SendCapStatus, linkLength int, staters map[int64]emailaddress.Address) Summary {
	var statedBy *emailaddress.Address
	if ws.ConsentStatedBy != nil {
		if email, ok := staters[*ws.ConsentStatedBy]; ok {
			statedBy = &email
		}
	}
	return Summary{
		Workspace:       ws,
		Holds:           held,
		SendCap:         sendCap,
		ShortLinkLength: linkLength,
		SMSMaxLength:    u.outbound.SMSLengthLimit(),
		TrackingTarget:  u.trackingDomains.Target(),

		ConsentStatementRequired:                      u.outbound.ConsentStatementRequired(ws),
		ConsentStatementRequiredWithoutConfirmedOptIn: u.outbound.ConsentStatementRequiredWithoutConfirmedOptIn(ws),
		ConsentStatedBy:                               statedBy,

		SecondFactorRequirementGraceEndsAt: secondfactors.RequirementGraceEnds(ws.SecondFactorRequiredAt),
	}
}
