package staff

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) StaffInvitationsList(ctx context.Context) (*staffapi.StaffInvitationList, error) {
	invitations, err := h.module.ListInvitations(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.StaffInvitationsListPage(pagination.Whole(invitations)), nil
}

func (h *Handlers) StaffInvitationsCreate(ctx context.Context, req *staffapi.StaffInvitationInput) (*staffapi.StaffInvitationIssued, error) {
	result, err := h.module.IssueInvitation(ctx, auth.StaffSession(ctx), inputs.StaffInvitationCreate(req))
	if err != nil {
		return nil, err
	}
	response := mapper.IssuedInvitationToResource(result)
	return &response, nil
}

func (h *Handlers) StaffInvitationsReissue(ctx context.Context, params staffapi.StaffInvitationsReissueParams) (*staffapi.StaffInvitationIssued, error) {
	result, err := h.module.ReissueInvitation(ctx, auth.StaffSession(ctx), resources.EntityKey(params.InvitationID))
	if err != nil {
		return nil, err
	}
	response := mapper.IssuedInvitationToResource(result)
	return &response, nil
}

func (h *Handlers) StaffInvitationsCancel(ctx context.Context, params staffapi.StaffInvitationsCancelParams) error {
	return h.module.CancelInvitation(ctx, auth.StaffSession(ctx), resources.EntityKey(params.InvitationID))
}

func (h *Handlers) StaffActivationLookupCreate(ctx context.Context, req *staffapi.StaffInvitationLinkInput) (*staffapi.StaffInvitationRecipient, error) {
	email, err := h.module.InvitationRecipient(ctx, req.Token)
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffInvitationRecipient{Email: staffapi.EmailAddress(email)}, nil
}

func (h *Handlers) StaffActivationCreate(ctx context.Context, req *staffapi.StaffActivationStartInput) (*staffapi.StaffActivationStartResult, error) {
	result, err := h.module.StartActivation(ctx, inputs.StaffActivationCreate(req))
	if err != nil {
		return nil, err
	}
	response := mapper.ActivationStartToResource(result)
	return &response, nil
}

func (h *Handlers) StaffActivationConfirmationCreate(ctx context.Context, req *staffapi.StaffActivationConfirmInput) (*staffapi.StaffResourceHeaders, error) {
	member, err := h.module.ConfirmActivation(ctx, req.Challenge, req.Code)
	if err != nil {
		return nil, err
	}
	cookie, err := h.sessions.Issue(member)
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffResourceHeaders{SetCookie: cookie.String(), Response: mapper.StaffMemberToResource(member)}, nil
}
