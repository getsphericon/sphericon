package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// SiteAuthSignUpsCreate is the Sign-up (ADR 0030): the Workspace creation decides, and the answer
// carries its outcome and, when a verification link follows, the Sign-up browser's cookie
// (whatever the address, ADR 0031). No session starts and no Workspace is made here; they
// follow the proof.
func (h *Handlers) SiteAuthSignUpsCreate(ctx context.Context, req *siteapi.SiteSignUpInput) (*siteapi.SiteVerificationRequestAcceptedHeaders, error) {
	res, err := h.SignUp.SignUp(ctx, inputs.SignUp(req))
	if err != nil {
		return nil, err
	}
	accepted := &siteapi.SiteVerificationRequestAcceptedHeaders{}
	if res.Browser != "" {
		accepted.Response.NextRequestAt = siteapi.NewOptTimestamp(siteapi.Timestamp(response.NextRequestAt(res.Verification.NextRequestAt)))
		accepted.SetCookie = siteapi.NewOptString(h.Sessions.SignUpBrowser(res.Browser, users.VerificationLinkTTL).String())
	}
	return accepted, nil
}

// SiteAuthVerificationEmailsCreate sends the verification link again to an Unverified User (ADR 0030,
// users.Requests.Verification). It answers 202 the same way for an unknown, an already verified
// and an unverified address, so neither the answer nor its timing says whether the address has an
// account. The per-IP cap answers 429 in the rate limit middleware, before this runs. The Sign-up
// browser cookie is SameSite=Strict: the browser withholds it on the cross-site click from the
// mail, but sends it on the page's own request that follows (same site), which carries the token.
func (h *Handlers) SiteAuthVerificationEmailsCreate(ctx context.Context, req *siteapi.SiteResendVerificationInput, params siteapi.SiteAuthVerificationEmailsCreateParams) (*siteapi.SiteVerificationRequestAccepted, error) {
	resend := inputs.ResendVerification(req)
	resend.Browser = params.SIGNUPBROWSER.Or("")
	schedule, err := h.Requests.Verification(ctx, resend)
	if err != nil {
		return nil, err
	}
	accepted := &siteapi.SiteVerificationRequestAccepted{}
	if !schedule.NextRequestAt.IsZero() {
		accepted.NextRequestAt = siteapi.NewOptTimestamp(siteapi.Timestamp(response.NextRequestAt(schedule.NextRequestAt)))
	}
	return accepted, nil
}
