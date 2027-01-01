// Package organizationprovisioning creates a Workspace with an Organization token (ADR 0412), with
// the first API token of the new Workspace when the request asks for one. It is a use case
// (ADR 0111): the Workspace is the Organization's to create, the API token the Workspace's.
package organizationprovisioning

import (
	"context"
	"errors"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// errPersistentApproval refuses the Persistent approval on the API token of a new Workspace: a
// person gives it, never a token.
var errPersistentApproval = validation.RefuseField(validation.Nested(fieldname.APIToken, fieldname.Scopes),
	"organizationprovisioning: the Persistent approval is given by a person", i18n.ErrorsOrganizationTokenPersistentApproval)

// UseCase creates Workspaces for Organization tokens.
type UseCase struct {
	organizations *organizations.Module
	tokens        *apitokens.Module
}

// New builds the use case.
func New(organizationModule *organizations.Module, tokens *apitokens.Module) *UseCase {
	return &UseCase{organizations: organizationModule, tokens: tokens}
}

// Input is a Workspace to create: its name, the Organization Owner to own it, nil for the default,
// the User who made the Organization token, nil once they are deleted, and the one API token of
// the new Workspace to make, nil for none.
type Input struct {
	Name       string
	OwnerEmail *string
	MadeByID   *int64
	APIToken   *apitokens.Input
}

// Created is a created Workspace, with the API token asked for.
type Created struct {
	Workspace *ent.Workspace
	APIToken  *apitokens.Minted
}

// CreateWorkspace creates a Workspace in the caller's Organization
// (organizations.Module.CreateWorkspaceByToken), in one transaction with the API token asked for,
// which the new Workspace's Audit log records as the caller's. The API token holds any scope but the
// Persistent approval.
func (u *UseCase) CreateWorkspace(ctx context.Context, c organizations.Caller, in Input) (Created, error) {
	if in.APIToken != nil && slices.Contains(in.APIToken.Scopes, string(apitokens.ScopeMcpPersistentApproval)) {
		return Created{}, errPersistentApproval
	}
	var created Created
	ws, err := u.organizations.CreateWorkspaceByToken(ctx, c, organizations.TokenWorkspaceInput{
		Name: in.Name, OwnerEmail: in.OwnerEmail, MadeByID: in.MadeByID,
		Also: func(ctx context.Context, s *scoped.Scoped) error {
			if in.APIToken == nil {
				return nil
			}
			minted, err := u.tokens.Mint(ctx, s, *in.APIToken)
			if err != nil {
				if form, ok := errors.AsType[*validation.FieldsError](validation.Fields(err)); ok {
					return form.Under(fieldname.APIToken)
				}
				return err
			}
			created.APIToken = &minted
			return nil
		}})
	created.Workspace = ws
	return created, err
}
