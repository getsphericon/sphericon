package commandline_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

const ownerEmail = "ada@example.com"

func TestReportOwnerCreatedShowsTheFirstWorkspaceAndTheOneTimePassword(t *testing.T) {
	var out bytes.Buffer

	owner := signup.CreatedOwner{Password: "one-time-pw", Organization: "Acme", Workspace: "acme.com"}

	err := commandline.ReportOwnerCreated(&out, ownerEmail, owner, nil)

	require.NoError(t, err)
	assert.Contains(t, out.String(), `its first workspace "acme.com" in the organization "Acme"`)
	assert.Contains(t, out.String(), "password (shown once): one-time-pw")
}

func TestReportOwnerCreatedOfATakenEmailSaysNothingChanged(t *testing.T) {
	var out bytes.Buffer

	err := commandline.ReportOwnerCreated(&out, ownerEmail, signup.CreatedOwner{}, users.ErrEmailTaken)

	require.ErrorContains(t, err, "already exists; nothing changed")
	assert.Empty(t, out.String())
}

func TestReportOwnerCreatedOfAnOrganizationNameThatCannotBeGivenSaysNothingChanged(t *testing.T) {
	var out bytes.Buffer

	err := commandline.ReportOwnerCreated(&out, ownerEmail, signup.CreatedOwner{}, signup.ErrOrganizationExists)

	require.ErrorContains(t, err, "--organization cannot name it; nothing changed")
	assert.Empty(t, out.String())
}
