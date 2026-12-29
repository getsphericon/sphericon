package mcpserver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// The questions about an Organization (ADR 0412). Each says who gets access to what, or loses it, in
// the server's words with the Workspaces' names, and each first asks the domain whether it would
// refuse the change now. The question is read again when the approved call comes, so what the domain
// refuses by then, or what changed since it was shown, stops it.

// Organization is what the questions about an Organization are read from. A use case is no
// dependency of MCP, so what one answers is read through an interface the wiring fills.
type Organization struct {
	Organizations interface {
		Get(ctx context.Context, id int64) (*ent.Organization, error)
		Workspace(ctx context.Context, id, workspaceID int64) (*ent.Workspace, error)
		PreviewWorkspaceByToken(ctx context.Context, c organizations.Caller, in organizations.TokenWorkspaceInput) (*ent.User, error)
	}
	Invitations interface {
		PreviewFromOrganization(ctx context.Context, c organizations.Caller, in invitations.OrganizationInviteInput) (invitations.OrganizationPlan, error)
	}
	Changes OrganizationChanges
}

// OrganizationChanges is what the changes of an Organization's Workspaces and people would do now,
// each under the refusals of the change itself. None changes anything.
type OrganizationChanges interface {
	// PreviewRename is whether the rename would happen.
	PreviewRename(ctx context.Context, c organizations.Caller, in Rename) error
	// PreviewRoleChange is the Membership whose Role would change, with its User and the Role they
	// have, and its Workspace.
	PreviewRoleChange(ctx context.Context, c organizations.Caller, in RoleChange) (RoleHeld, error)
	// PreviewDeactivation is who would be deactivated everywhere and what they would lose.
	PreviewDeactivation(ctx context.Context, c organizations.Caller, userID int64) (Loss, error)
}

// Rename is a Workspace's new name, on the revision read.
type Rename struct {
	WorkspaceID int64
	Revision    int64
	Name        string
}

// RoleChange is a Membership of a Workspace and the Role it would get.
type RoleChange struct {
	WorkspaceID  int64
	MembershipID int64
	Role         memberrole.Role
}

// RoleHeld is the Membership whose Role would change, as it stands, and what would end with the
// change.
type RoleHeld struct {
	Membership *ent.Membership
	Workspace  *ent.Workspace
	Ends       Admissions
}

// Admissions is which ways in that a member had a part in would end.
type Admissions struct {
	Sent     bool
	Received bool
	JoinLink bool
}

// words names what ends, "" for nothing.
func (a Admissions) words() []string {
	var out []string
	if a.Sent {
		out = append(out, "the pending invitations they sent")
	}
	if a.Received {
		out = append(out, "the pending invitations to them")
	}
	if a.JoinLink {
		out = append(out, "their join link")
	}
	return out
}

// Loss is what a Deactivation everywhere takes from a person.
type Loss struct {
	Person     *ent.User
	Workspaces []*ent.Workspace
	// BillingRole is whether they lose the Billing member role.
	BillingRole bool
	Ends        Admissions
}

// asked is the Organization's credential that asks and the Organization's name.
type asked struct {
	auth *apiauth.OrganizationTokenAuth
	name string
}

func (c *call) asked(ctx context.Context) (asked, error) {
	auth := apiauth.GetOrganizationTokenAuth(ctx)
	org, err := c.approvals.Organization.Organizations.Get(ctx, auth.Caller.OrganizationID)
	if err != nil {
		return asked{}, refusedByDomain(ctx, err)
	}
	return asked{auth: auth, name: org.Name}, nil
}

// organizationQuestion is q shown for what it says and what it is about: an answer does not hold
// once either differs.
func (c *call) organizationQuestion(q question, about ...any) question {
	sum := sha256.Sum256([]byte(q.text() + fmt.Sprint(about...)))
	q.shown = hex.EncodeToString(sum[:])
	return q
}

func (c *call) page(link func(organizationID string) applink.Link, organizationID int64) string {
	return link(strconv.FormatInt(organizationID, 10)).On(c.approvals.AppURL)
}

// refusedByDomain words a refusal of the domain as /api answers it: the question could not be asked.
func refusedByDomain(ctx context.Context, err error) error {
	rec := httptest.NewRecorder()
	problem.ErrorHandler(ctx, rec, nil, err)
	return fmt.Errorf("HTTP %d %s: %s", rec.Code, http.StatusText(rec.Code), untrustedRefusal(bytes.TrimSpace(rec.Body.Bytes())))
}

// id is an argument that names a record.
func (c *call) id(argument string) (int64, error) {
	id, err := strconv.ParseInt(c.text(argument), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New(argument + " is not an id")
	}
	return id, nil
}

// grantedRole is a Role a person can be given from the Organization.
func grantedRole(value any) (memberrole.Role, error) {
	name, _ := value.(string)
	switch role := memberrole.Role(name); role {
	case memberrole.Member, memberrole.Admin:
		return role, nil
	case memberrole.Owner:
	}
	return "", errors.New("role is member or admin: the owner role is given in the console alone")
}

// namedPerson is a person in a question: the address, which tells who it is, and then their own
// name, quoted so that it cannot read as part of the question.
func namedPerson(u *ent.User) string {
	return wholeLine(u.Email.String()) + " (" + quoted(u.Name) + ")"
}

func createWorkspaceQuestion(ctx context.Context, c *call) (question, error) {
	a, err := c.asked(ctx)
	if err != nil {
		return question{}, err
	}
	in := organizations.TokenWorkspaceInput{Name: c.text("name"), MadeByID: a.auth.MadeByID}
	if email := c.text("ownerEmail"); email != "" {
		in.OwnerEmail = &email
	}
	owner, err := c.approvals.Organization.Organizations.PreviewWorkspaceByToken(ctx, a.auth.Caller, in)
	if err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	return c.organizationQuestion(question{
		act:   "An agent asks to create the workspace " + quoted(in.Name) + " in the organization " + quoted(a.name) + ".",
		facts: []string{"Its owner will be " + namedPerson(owner) + "."},
		page:  c.page(pagelinks.OrganizationsOrganizationIdWorkspaces, a.auth.Caller.OrganizationID),
	}, owner.ID, in.Name), nil
}

func renameWorkspaceQuestion(ctx context.Context, c *call) (question, error) {
	a, err := c.asked(ctx)
	if err != nil {
		return question{}, err
	}
	workspaceID, err := c.id("workspaceId")
	if err != nil {
		return question{}, err
	}
	ws, err := c.approvals.Organization.Organizations.Workspace(ctx, a.auth.Caller.OrganizationID, workspaceID)
	if err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	if err := c.holdRevision(ws.Revision); err != nil {
		return question{}, err
	}
	name := c.text("name")
	if err := c.approvals.Organization.Changes.PreviewRename(ctx, a.auth.Caller,
		Rename{WorkspaceID: workspaceID, Revision: ws.Revision, Name: name}); err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	return c.organizationQuestion(question{
		act:   "An agent asks to rename the workspace " + quoted(ws.Name) + " to " + quoted(name) + ".",
		facts: []string{"Organization: " + quoted(a.name) + ". Its members and recipients read the new name."},
		page:  c.page(pagelinks.OrganizationsOrganizationIdWorkspaces, a.auth.Caller.OrganizationID),
	}, ws.ID, ws.Revision, name), nil
}

// invitedPlaces reads the Workspaces argument of an invitation.
func invitedPlaces(value any) ([]invitations.Place, error) {
	list, _ := value.([]any)
	places := make([]invitations.Place, 0, len(list))
	for _, item := range list {
		fields, _ := item.(map[string]any)
		text, _ := fields["workspaceId"].(string)
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil || id <= 0 {
			return nil, errors.New("workspaces[].workspaceId is not an id")
		}
		role, err := grantedRole(fields["role"])
		if err != nil {
			return nil, err
		}
		places = append(places, invitations.Place{WorkspaceID: id, Role: memberrole.Invited(role)})
	}
	return places, nil
}

// inviteQuestion names every address with the Workspaces it gets and the Role in each. Nothing of
// the list is cut: an address left out of the question would be let in unseen.
func inviteQuestion(ctx context.Context, c *call) (question, error) {
	a, err := c.asked(ctx)
	if err != nil {
		return question{}, err
	}
	places, err := invitedPlaces(c.args["workspaces"])
	if err != nil {
		return question{}, err
	}
	emails := lo.Map(listed(c.args, "emails"), func(v any, _ int) string { return fmt.Sprint(v) })
	plan, err := c.approvals.Organization.Invitations.PreviewFromOrganization(ctx, a.auth.Caller,
		invitations.OrganizationInviteInput{Emails: emails, Workspaces: places})
	if err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	if len(plan.Invites) == 0 {
		return question{}, errors.New("nobody would be invited: each address is a member of each of these workspaces, or deactivated there")
	}
	names := make(map[int64]string, len(plan.Workspaces))
	for _, ws := range plan.Workspaces {
		names[ws.ID] = quoted(ws.Name)
	}
	// The addresses that get the same Workspaces share a line.
	var order []string
	invited := map[string][]string{}
	for _, invite := range plan.Invites {
		gets := strings.Join(lo.Map(invite.Places, func(p invitations.Place, _ int) string {
			return names[p.WorkspaceID] + " as " + string(p.Role)
		}), ", ")
		if _, seen := invited[gets]; !seen {
			order = append(order, gets)
		}
		invited[gets] = append(invited[gets], wholeLine(invite.Email.String()))
	}
	facts := lo.Map(order, func(gets string, _ int) string {
		return "Gets access to " + gets + ": " + strings.Join(invited[gets], ", ")
	})
	for _, replaced := range plan.Replaces {
		facts = append(facts, wholeLine(replaced.Email.String())+" has a pending invitation to "+strings.Join(lo.Map(replaced.Places, func(p invitations.Place, _ int) string {
			return names[p.WorkspaceID] + " as " + string(p.Role)
		}), ", ")+": its link stops working and this invitation replaces it.")
	}
	facts = append(facts, skippedLines(plan.Skipped)...)
	facts = append(facts, "These invitations stop working if this access of the agent is revoked.")
	return c.organizationQuestion(question{
		act:   "An agent asks to invite people into workspaces of the organization " + quoted(a.name) + ". Each gets an email.",
		facts: facts,
		page:  c.page(pagelinks.OrganizationsOrganizationIdPeople, a.auth.Caller.OrganizationID),
	}, places), nil
}

// skippedLines says where addresses are not invited, and why.
func skippedLines(skipped []invitations.OrganizationSkipped) []string {
	var lines []string
	for _, why := range []struct {
		reason invitations.SkipReason
		words  string
	}{
		{invitations.SkipAlreadyMember, "Not invited where they are members already: "},
		{invitations.SkipDeactivatedMember, "Not invited where they are deactivated, so they get no access there: "},
	} {
		at := lo.FilterMap(skipped, func(s invitations.OrganizationSkipped, _ int) (string, bool) {
			return wholeLine(s.Email.String()) + " (" + quoted(s.WorkspaceName) + ")", s.Reason == why.reason
		})
		if len(at) > 0 {
			lines = append(lines, why.words+strings.Join(at, ", "))
		}
	}
	return lines
}

func changeRoleQuestion(ctx context.Context, c *call) (question, error) {
	a, err := c.asked(ctx)
	if err != nil {
		return question{}, err
	}
	workspaceID, err := c.id("workspaceId")
	if err != nil {
		return question{}, err
	}
	membershipID, err := c.id("membershipId")
	if err != nil {
		return question{}, err
	}
	role, err := grantedRole(c.args["role"])
	if err != nil {
		return question{}, err
	}
	held, err := c.approvals.Organization.Changes.PreviewRoleChange(ctx, a.auth.Caller,
		RoleChange{WorkspaceID: workspaceID, MembershipID: membershipID, Role: role})
	if err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	member := held.Membership
	facts := []string{"Now: " + string(member.Role) + ". Organization: " + quoted(a.name) + "."}
	if ends := held.Ends.words(); len(ends) > 0 {
		facts = append(facts, "Also ends there: "+strings.Join(ends, ", ")+".")
	}
	return c.organizationQuestion(question{
		act: "An agent asks to make " + namedPerson(member.Edges.User) + " " +
			roleNoun(role) + " of the workspace " + quoted(held.Workspace.Name) + ".",
		facts: facts,
		page:  c.page(pagelinks.OrganizationsOrganizationIdPeople, a.auth.Caller.OrganizationID),
		// The Membership's last change too: an approval does not put back a Role taken away since.
	}, member.ID, member.UpdatedAt.UnixNano(), role), nil
}

func roleNoun(role memberrole.Role) string {
	if role == memberrole.Admin {
		return "an admin"
	}
	return "a member"
}

func deactivateQuestion(ctx context.Context, c *call) (question, error) {
	a, err := c.asked(ctx)
	if err != nil {
		return question{}, err
	}
	userID, err := c.id("userId")
	if err != nil {
		return question{}, err
	}
	found, err := c.approvals.Organization.Changes.PreviewDeactivation(ctx, a.auth.Caller, userID)
	if err != nil {
		return question{}, refusedByDomain(ctx, err)
	}
	lost := lo.Map(found.Workspaces, func(ws *ent.Workspace, _ int) string { return quoted(ws.Name) })
	if found.BillingRole {
		lost = append(lost, "the Billing member role")
	}
	loses := "They have access to none of its workspaces now."
	if len(lost) > 0 {
		loses = "They lose access to " + strings.Join(lost, ", ") + "."
	}
	ends := append(found.Ends.words(), "their personal tokens and agent connections there")
	ids := lo.Map(found.Workspaces, func(ws *ent.Workspace, _ int) int64 { return ws.ID })
	return c.organizationQuestion(question{
		act: "An agent asks to deactivate " + namedPerson(found.Person) +
			" everywhere in the organization " + quoted(a.name) + ".",
		facts: []string{loses, "Also ends: " + strings.Join(ends, ", ") + "."},
		page:  c.page(pagelinks.OrganizationsOrganizationIdPeople, a.auth.Caller.OrganizationID),
	}, userID, ids), nil
}
