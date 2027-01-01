package contacts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceContactsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	all, err := m.ListWithStates(t.Context(), s, pagination.Params{Page: 1, PageSize: 100}, contacts.ListInput{})
	require.NoError(t, err)
	contactID := func(c contacts.Listed, _ int) int64 { return c.Contact.ID }
	firstTwo := lo.Slice(lo.Map(all.Items, contactID), 0, 2)
	require.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactBobID}, firstTwo)
	for i := 1; i < len(all.Items); i++ {
		assert.Less(t, all.Items[i-1].Contact.ID, all.Items[i].Contact.ID)
	}

	second, err := m.ListWithStates(t.Context(), s, pagination.Params{Page: 2, PageSize: 1}, contacts.ListInput{})
	require.NoError(t, err)
	secondIDs := lo.Map(second.Items, contactID)
	assert.Equal(t, []int64{fixtures.ContactBobID}, secondIDs)
	assert.Equal(t, all.TotalItems, second.TotalItems)
	assert.Equal(t, all.TotalItems, second.TotalPages)
}
