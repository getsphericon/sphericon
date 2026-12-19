package site

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
)

// SitePasskeysList lists the session User's Passkeys, oldest first (ADR 0052).
func (h *Handlers) SitePasskeysList(ctx context.Context) (*siteapi.SitePasskeyList, error) {
	u := auth.GetSiteAuth(ctx).User
	rows, err := h.Passkeys.List(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	passwordSet, proofFresh := h.passwordStanding(ctx, u)
	return new(mapper.PasskeyListToResource(resources.PasskeyList{Rows: rows, Available: h.Passkeys.Available(), Standing: resources.Standing{PasswordSet: passwordSet, IdentityProofFresh: proofFresh}})), nil
}

// SitePasskeysBeginRegistration answers the creation options for the browser and sets the
// ceremony cookie. It writes nothing.
func (h *Handlers) SitePasskeysBeginRegistration(ctx context.Context) (*siteapi.SitePasskeyRegistrationBegunHeaders, error) {
	u := auth.GetSiteAuth(ctx).User
	begun, err := h.Passkeys.BeginRegistration(ctx, u)
	if err != nil {
		return nil, err
	}
	options, err := decodeOptions[siteapi.SitePasskeyCreationOptions](begun.Options)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePasskeyRegistrationBegunHeaders{
		SetCookie: h.ceremonyCookie(auth.PasskeyRegistrationPath, begun.Ceremony),
		Response:  siteapi.SitePasskeyRegistrationBegun{Options: options},
	}, nil
}

// SitePasskeysFinishRegistration stores the Passkey once the User proves their identity (the
// password, or a fresh provider login) and the authenticator's response checks out; the owner
// is told by mail. Every session of the User goes on.
func (h *Handlers) SitePasskeysFinishRegistration(ctx context.Context, req *siteapi.SitePasskeyRegistrationInput, params siteapi.SitePasskeysFinishRegistrationParams) (*siteapi.SitePasskey, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	response, err := req.Credential.MarshalJSON()
	if err != nil {
		return nil, err
	}
	row, err := h.Passkeys.FinishRegistration(ctx, u, passkeys.Registration{Proof: proof, Ceremony: params.PASSKEY.Or(""), Response: response, Name: string(req.Name)})
	if err != nil {
		return nil, err
	}
	return new(mapper.PasskeyToResource(row)), nil
}

// SitePasskeysBeginCheck answers the request options of a fresh Passkey check of the session
// User, who holds at least one Passkey, and sets the ceremony cookie.
func (h *Handlers) SitePasskeysBeginCheck(ctx context.Context) (*siteapi.SitePasskeyCheckBegunHeaders, error) {
	u := auth.GetSiteAuth(ctx).User
	begun, err := h.Passkeys.BeginCheck(ctx, u)
	if err != nil {
		return nil, err
	}
	options, err := decodeOptions[siteapi.SitePasskeyRequestOptions](begun.Options)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePasskeyCheckBegunHeaders{
		SetCookie: h.ceremonyCookie(auth.PasskeyCheckPath, begun.Ceremony),
		Response:  siteapi.SitePasskeyCheckBegun{Options: options},
	}, nil
}

// SitePasskeysFinishCheck verifies a fresh Passkey check of the session's own User (the
// passkeys module's Check, whose every refusal is the one 403). The acting session is reissued
// with the time of the check, which stands in for the password for a few minutes
// (users.IdentityProof.FreshAt).
func (h *Handlers) SitePasskeysFinishCheck(ctx context.Context, req *siteapi.SitePasskeyCheckInput, params siteapi.SitePasskeysFinishCheckParams) (*siteapi.SitePasskeysFinishCheckNoContent, error) {
	siteAuth := auth.GetSiteAuth(ctx)
	u := siteAuth.User
	response, err := req.Credential.MarshalJSON()
	if err != nil {
		return nil, err
	}
	ceremony := params.PASSKEY.Or("")
	assertion := login.PasskeyAssertion{Ceremony: ceremony, Response: response}
	if err := h.Passkeys.Check(ctx, u, assertion); err != nil {
		return nil, err
	}
	checkedAt := h.Clock()
	checked := siteAuth.Session.WithPasskeyCheck(checkedAt)
	cookie, err := h.Sessions.Issue(u, checked)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePasskeysFinishCheckNoContent{SetCookie: cookie.String()}, nil
}

// decodeOptions reads the browser options a ceremony's begin step produced into the
// contract's type.
func decodeOptions[T any](raw []byte) (T, error) {
	var options T
	err := json.Unmarshal(raw, &options)
	return options, err
}

// ceremonyCookie is the Set-Cookie value that carries a begun ceremony to its finish step.
func (h *Handlers) ceremonyCookie(path, ceremony string) string {
	return h.Sessions.PasskeyCeremony(path, ceremony, passkeys.CeremonyTTL).String()
}

// SitePasskeysRename renames a Passkey of the session User.
func (h *Handlers) SitePasskeysRename(ctx context.Context, req *siteapi.SitePasskeyRenameInput, params siteapi.SitePasskeysRenameParams) (*siteapi.SitePasskey, error) {
	userID := auth.GetSiteAuth(ctx).User.ID
	in := inputs.PasskeyRename(req)
	in.ID = resources.EntityKey(params.ID)
	row, err := h.Passkeys.Rename(ctx, userID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.PasskeyToResource(row)), nil
}

// SitePasskeysRemove removes a Passkey of the session User once they prove their identity (the
// password, or a fresh provider login). It ends the other sessions, reissues the acting one and
// mails the owner.
func (h *Handlers) SitePasskeysRemove(ctx context.Context, req *siteapi.SitePasskeyRemoveInput, params siteapi.SitePasskeysRemoveParams) (*siteapi.SitePasskeysRemoveNoContent, error) {
	u, proof := h.identityProof(ctx, req.CurrentPassword)
	in := inputs.PasskeyRemove(params)
	in.Proof = proof
	removal, err := h.Passkeys.Remove(ctx, u, in)
	if err != nil {
		return nil, err
	}
	siteAuth := auth.GetSiteAuth(ctx)
	reissued := removal.Session(siteAuth.Session)
	cookie, err := h.Sessions.Issue(removal.User, reissued)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePasskeysRemoveNoContent{SetCookie: cookie.String()}, nil
}
