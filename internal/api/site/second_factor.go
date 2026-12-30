package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// SiteSecondFactorGetStatus answers whether the User has a Second factor, a pending
// enrollment, and how many Recovery codes are left (never the codes).
func (h *Handlers) SiteSecondFactorGetStatus(ctx context.Context) (*siteapi.SiteSecondFactorStatus, error) {
	u := auth.GetSiteAuth(ctx).User
	st, err := h.SecondFactor.Status(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	passwordSet, proofFresh := h.passwordStanding(ctx, u)
	return new(mapper.SecondFactorStatusToResource(resources.SecondFactorState{Status: st, Standing: resources.Standing{PasswordSet: passwordSet, IdentityProofFresh: proofFresh}})), nil
}

// SiteSecondFactorStartEnrollment creates a pending TOTP secret (ADR 0020) once the User proves
// their identity (the module's step): a hijacked session alone cannot enroll a factor of its own.
func (h *Handlers) SiteSecondFactorStartEnrollment(ctx context.Context, req *siteapi.SiteSecondFactorStartInput) (*siteapi.SiteSecondFactorEnrollment, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	e, err := h.FactorSelfService.StartEnrollment(ctx, u, proof)
	if err != nil {
		return nil, err
	}
	return new(mapper.SecondFactorEnrollmentToResource(e)), nil
}

// SiteSecondFactorConfirmEnrollment activates the pending secret with the password
// and a valid code, returns the Recovery codes once and reissues the acting session
// (the epoch moved).
func (h *Handlers) SiteSecondFactorConfirmEnrollment(ctx context.Context, req *siteapi.SiteSecondFactorConfirmInput) (*siteapi.SiteRecoveryCodesHeaders, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	in := inputs.SecondFactorConfirm(req)
	in.Proof = proof
	issued, err := h.FactorSelfService.ConfirmEnrollment(ctx, u, in)
	if err != nil {
		return nil, err
	}
	return h.recoveryCodes(ctx, issued)
}

// SiteSecondFactorRegenerateRecoveryCodes replaces the Recovery codes after the
// password and a current code are proven, and reissues the acting session.
func (h *Handlers) SiteSecondFactorRegenerateRecoveryCodes(ctx context.Context, req *siteapi.SiteRecoveryCodesInput) (*siteapi.SiteRecoveryCodesHeaders, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	in := inputs.RecoveryCodesRegenerate(req)
	in.Proof = proof
	issued, err := h.FactorSelfService.RegenerateRecoveryCodes(ctx, u, in)
	if err != nil {
		return nil, err
	}
	return h.recoveryCodes(ctx, issued)
}

// recoveryCodes answers the Recovery codes just issued and reissues the acting session.
func (h *Handlers) recoveryCodes(ctx context.Context, issued *secondfactors.CodesIssued) (*siteapi.SiteRecoveryCodesHeaders, error) {
	cookie, err := h.Sessions.Issue(issued.User, auth.GetSiteAuth(ctx).Session)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteRecoveryCodesHeaders{SetCookie: cookie.String(), Response: siteapi.SiteRecoveryCodes{Codes: issued.RecoveryCodes}}, nil
}

// SiteSecondFactorDisable removes the Second factor after the password and a
// current code are proven, and reissues the acting session.
func (h *Handlers) SiteSecondFactorDisable(ctx context.Context, req *siteapi.SiteSecondFactorDisableInput) (*siteapi.SiteSecondFactorDisableNoContent, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	in := inputs.SecondFactorDisable(req)
	in.Proof = proof
	saved, err := h.FactorSelfService.Disable(ctx, u, in)
	if err != nil {
		return nil, err
	}
	cookie, err := h.Sessions.Issue(saved, auth.GetSiteAuth(ctx).WithoutSecondFactor())
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteSecondFactorDisableNoContent{SetCookie: cookie.String()}, nil
}

// identityProof is the User of the session and the proof of identity they offer for a step that
// asks for the password (users.Profile.WithinProvenTx, ADR 0020, ADR 0048): the password typed, and
// the times of the session's Sign-in provider login and Passkey check. The step's module proves it.
func (h *Handlers) identityProof(ctx context.Context, password siteapi.OptString) (*ent.User, users.IdentityProof) {
	return auth.GetSiteAuth(ctx).User, sessionProof(ctx, password.Value)
}

// sessionProof is the proof of identity the request's session holds, with the password typed.
func sessionProof(ctx context.Context, password string) users.IdentityProof {
	a := auth.GetSiteAuth(ctx)
	return users.IdentityProof{Password: password, ProviderLoginAt: a.ProviderLoginAt, PasskeyCheckAt: a.PasskeyCheckAt, ProofAt: a.ProofAt}
}

// passwordStanding is whether the User has a password and whether the session's proof of identity
// is fresh enough to stand in for it: what a security screen reads to ask for one or not.
func (h *Handlers) passwordStanding(ctx context.Context, u *ent.User) (passwordSet, proofFresh bool) {
	return sessionProof(ctx, "").StandingOf(u, h.Clock())
}
