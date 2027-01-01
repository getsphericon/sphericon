package eventlogpage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Two of Acme's four purchases cost 49 and one 39; the oldest has no properties.
func TestPropertiesOfGiveTheValuesThatRepeatAsExamples(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := eventlogpage.PropertiesOf(t.Context(), scoped.New(env.DB, fixtures.AcmeID), "purchase")
	require.NoError(t, err)

	assert.Equal(t, eventlogpage.Properties{SampledEvents: 4, Items: []eventlogpage.Property{
		{Key: "amount", Types: []eventlogpage.PropertyType{eventlogpage.PropertyNumber}, Events: 3, Examples: []any{49.0}},
		{Key: "currency", Types: []eventlogpage.PropertyType{eventlogpage.PropertyText}, Events: 3, Examples: []any{"USD"}},
	}}, got)
}

func TestPropertiesOfNameEveryTypeAPropertyHadTheMostFrequentPropertyFirst(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := eventlogpage.PropertiesOf(t.Context(), scoped.New(env.DB, fixtures.SxCursorID), fixtures.SxCursorEventAAction)
	require.NoError(t, err)

	assert.Equal(t, eventlogpage.Properties{SampledEvents: 2, Items: []eventlogpage.Property{
		{Key: "items", Types: []eventlogpage.PropertyType{eventlogpage.PropertyNull, eventlogpage.PropertyList}, Events: 2, Examples: []any{}},
		{Key: "plan", Types: []eventlogpage.PropertyType{eventlogpage.PropertyText}, Events: 2, Examples: []any{"Team"}},
		{Key: "seats", Types: []eventlogpage.PropertyType{eventlogpage.PropertyText, eventlogpage.PropertyNumber}, Events: 2, Examples: []any{}},
		{Key: "trial", Types: []eventlogpage.PropertyType{eventlogpage.PropertyBoolean}, Events: 2, Examples: []any{true}},
		{Key: "note", Types: []eventlogpage.PropertyType{eventlogpage.PropertyText}, Events: 1, Examples: []any{}},
		{Key: "owner", Types: []eventlogpage.PropertyType{eventlogpage.PropertyObject}, Events: 1, Examples: []any{}},
	}}, got)
}

func TestPropertiesOfAnActionTheWorkspaceNeverRecordedAreNone(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := eventlogpage.PropertiesOf(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.EventGlobexAction)
	require.NoError(t, err)

	assert.Equal(t, eventlogpage.Properties{Items: []eventlogpage.Property{}}, got)
}
