package workspaceresults_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

func TestAResultDoesNotTakeAListedName(t *testing.T) {
	env := testhelper.Setup(t)
	results := testhelper.Module[*workspaceresults.Module](env)

	// test writes: the create is the operation under test
	_, err := results.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), workspaceresults.CreateInput{
		Name:    fixtures.WorkspaceResultAcmeName,
		Matcher: eventmatcher.Matcher{Kind: eventmatcher.SelectionCustomer, Action: "Trial Started"},
	})

	require.ErrorIs(t, err, workspaceresults.ErrNameTaken)
}
