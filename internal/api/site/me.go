package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteUserGetMe returns the authenticated user's profile. Auth is enforced by
// the security handler, so SiteAuth is always present here.
func (h *Handlers) SiteUserGetMe(ctx context.Context) (*siteapi.SiteUserResource, error) {
	return h.userResource(ctx, auth.GetSiteAuth(ctx).User)
}

// userResource is the User's profile with the Sign-up survey due only while the User carries the
// marker and the Instance still asks the survey (a switch turned off or a lapsed license stops
// asking at once, for a User marked earlier too), and with the Organizations they have a role in.
func (h *Handlers) userResource(ctx context.Context, u *ent.User) (*siteapi.SiteUserResource, error) {
	roles, err := h.Organizations.RolesOf(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return mapper.UserToResource(u, h.SignupSurvey.Enabled(), roles, h.billing(), resources.Deletion(h.Organizations.Deletable())), nil
}

// billing is whether an Organization has a Billing page on this installation.
func (h *Handlers) billing() resources.Billing { return h.AccountLink != nil }

// SiteUserUpdateMe changes the authenticated User's name, time zone, Regional format and/or password through users,
// which holds the profile rules. The email is the login identity and is not editable here. A
// password change ended every session; the acting one continues under a fresh cookie.
func (h *Handlers) SiteUserUpdateMe(ctx context.Context, req *siteapi.SiteUpdateMeInput) (*siteapi.SiteUserResourceHeaders, error) {
	u := auth.GetSiteAuth(ctx).User
	changed, err := h.ProfileChange.Change(ctx, u, inputs.ProfileChange(req))
	if err != nil {
		return nil, err
	}
	me := mapper.UserToResource(changed.User, h.SignupSurvey.Enabled(), changed.Roles, h.billing(), resources.Deletion(h.Organizations.Deletable()))
	res := &siteapi.SiteUserResourceHeaders{Response: *me}
	if changed.PasswordChanged {
		cookie, err := h.Sessions.Issue(changed.User, auth.GetSiteAuth(ctx).Session)
		if err != nil {
			return nil, err
		}
		res.SetCookie = siteapi.NewOptString(cookie.String())
	}
	return res, nil
}

// SiteUserEmailChangesCreate requests a change of the login email. It verifies the
// current password, and emails a confirmation link to the NEW address (or, when that
// address is Taken, a notice to its owner: the answer is the same) — the change only
// takes effect once that link is confirmed (SiteAuthEmailChangeConfirmationsCreate). Returns 202.
func (h *Handlers) SiteUserEmailChangesCreate(ctx context.Context, req *siteapi.SiteEmailChangeInput) error {
	u := auth.GetSiteAuth(ctx).User
	return h.Requests.EmailChange(ctx, u, inputs.EmailChange(req))
}

// SiteUserSessionsDelete ends every session of the authenticated user, on
// every device, and clears the acting browser's cookie: no session survives.
func (h *Handlers) SiteUserSessionsDelete(ctx context.Context) (*siteapi.SiteUserSessionsDeleteNoContent, error) {
	a := auth.GetSiteAuth(ctx)
	if err := h.Users.EndSessions(ctx, a.User.ID); err != nil {
		return nil, err
	}
	return &siteapi.SiteUserSessionsDeleteNoContent{SetCookie: h.Sessions.Cleared().String()}, nil
}
