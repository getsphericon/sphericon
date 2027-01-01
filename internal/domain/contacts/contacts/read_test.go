package contacts_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestCustomFieldsListTheWorkspaceCatalogueAscendingByKey(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)

	fields, err := testhelper.Module[*contacts.Module](env).CustomFields(t.Context(), s)
	require.NoError(t, err)

	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = f.Key
	}
	assert.NotEmpty(t, keys)
	assert.True(t, slices.IsSorted(keys), "keys %v are not ascending", keys)
	assert.NotContains(t, keys, fixtures.CustomFieldGlobexKey)
}

func TestGetLoadsTheContactTagsSortedByName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	c, err := m.Get(t.Context(), s, fixtures.ContactAliceID)
	require.NoError(t, err)

	names := make([]string, len(c.Edges.Tags))
	for i, tg := range c.Edges.Tags {
		names[i] = tg.Name
	}
	assert.Equal(t, []string{fixtures.TagNewsletterName, fixtures.TagVipName}, names)
}

func TestGetReportsAContactOfAnotherWorkspaceAsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	other := scoped.New(env.DB, fixtures.GlobexID)

	_, err := m.Get(t.Context(), other, fixtures.ContactAliceID)
	assert.ErrorIs(t, err, contacts.ErrNotFound)
}
