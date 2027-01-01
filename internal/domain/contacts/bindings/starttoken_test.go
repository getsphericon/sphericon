package bindings_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAStartTokenRequiresExactlyOneOwner(t *testing.T) {
	for name, owner := range map[string]bindings.Owner{
		"neither": {},
		"both":    {ContactID: new(int64(fixtures.ContactGlobexID)), VisitorID: new(int64(fixtures.VisitorGlobexID))},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			chats := testhelper.Module[*bindings.Chats](env)
			_, err := chats.StoreStartToken(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.IntegrationGlobexTelegramID, owner)
			require.EqualError(t, err, "start token requires exactly one contact or visitor")
		})
	}
}
