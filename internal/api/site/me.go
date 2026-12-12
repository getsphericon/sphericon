package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// SiteUserGetMe returns the authenticated user's profile. Auth is enforced by
// the security handler, so SiteAuth is always present here.
func (h *Handlers) SiteUserGetMe(ctx context.Context) (*siteapi.SiteUserResource, error) {
	return h.userResource(auth.GetSiteAuth(ctx).User), nil
}

// userResource is the User's profile with the Sign-up survey due only while the User carries the
// marker and the Instance still asks the survey (a switch turned off or a lapsed license stops
// asking at once, for a User marked earlier too).
func (h *Handlers) userResource(u *ent.User) *siteapi.SiteUserResource {
	res := mapper.UserToResource(u)
	res.SignupSurveyDue = u.SignupSurveyDueAt != nil && h.SignupSurvey.Enabled()
	return res
}

// SiteUserUpdateMe changes the authenticated User's name, time zone, Regional format and/or password through users,
// which holds the profile rules. The email is the login identity and is not editable here. A
// password change ended every session; the acting one continues under a fresh cookie.
func (h *Handlers) SiteUserUpdateMe(ctx context.Context, req *siteapi.SiteUpdateMeInput) (*siteapi.SiteUserResourceHeaders, error) {
	u := auth.GetSiteAuth(ctx).User
	change := users.ProfileChange{
		Name:                (*string)(req.Name.Ptr()),
		Timezone:            (*string)(req.Timezone.Ptr()),
		ClearTimezone:       req.Timezone.IsNull(),
		RegionalFormat:      (*string)(req.RegionalFormat.Ptr()),
		ClearRegionalFormat: req.RegionalFormat.IsNull(),
		NewPassword:         req.NewPassword.Or(""),
		CurrentPassword:     req.CurrentPassword.Or(""),
	}
	changed, err := h.Users.ChangeProfile(ctx, u, change)
	if err != nil {
		return nil, err
	}
	res := &siteapi.SiteUserResourceHeaders{Response: *h.userResource(changed.User)}
	if changed.PasswordChanged {
		cookie, err := h.Sessions.Issue(changed.User, auth.GetSiteAuth(ctx).Session)
		if err != nil {
			return nil, err
		}
		res.SetCookie = siteapi.NewOptString(cookie.String())
	}
	return res, nil
}

// SiteUserEmailChange requests a change of the login email. It verifies the
// current password, and emails a confirmation link to the NEW address (or, when that
// address is Taken, a notice to its owner: the answer is the same) — the change only
// takes effect once that link is confirmed (SiteAuthConfirmEmailChange). Returns 202.
func (h *Handlers) SiteUserEmailChange(ctx context.Context, req *siteapi.SiteEmailChangeInput) error {
	u := auth.GetSiteAuth(ctx).User
	return h.Requests.EmailChange(ctx, u, inputs.EmailChange(req))
}

// SiteUserSignOutEverywhere ends every session of the authenticated user, on
// every device, and clears the acting browser's cookie: no session survives.
func (h *Handlers) SiteUserSignOutEverywhere(ctx context.Context) (*siteapi.SiteUserSignOutEverywhereNoContent, error) {
	a := auth.GetSiteAuth(ctx)
	if err := h.Users.EndSessions(ctx, a.User.ID); err != nil {
		return nil, err
	}
	return &siteapi.SiteUserSignOutEverywhereNoContent{SetCookie: h.Sessions.Cleared().String()}, nil
}
