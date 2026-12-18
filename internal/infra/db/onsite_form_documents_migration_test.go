package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

func TestOnsiteFormDocumentsMigrationPreservesPublishedContentAndDrafts(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "onsite_form_documents", "testdata/onsite_form_documents")
	ctx := t.Context()
	_, err := db.Migrate(ctx, sqlDB)
	require.NoError(t, err)

	scope := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	const theme = `"theme":{"background":"#ffffff","text":"#172b4d","accent":"#1459c7","accentText":"#ffffff"}`
	for _, test := range []struct {
		id      int64
		popup   bool
		capture string
		success string
	}{
		{1, true, `
			{"type":"Heading","props":{"id":"heading","text":"Subscribe"}},
			{"type":"Text","props":{"id":"description","text":"News every month."}},
			{"type":"FirstName","props":{"id":"first-name","label":"First name"}},
			{"type":"Email","props":{"id":"email","label":"Email"}},
			{"type":"Permission","props":{"id":"permission","label":"Track email engagement"}},
			{"type":"Button","props":{"id":"submit","label":"Submit","action":"submit"}}`,
			`{"type":"Text","props":{"id":"success","text":"Thank you."}}`},
		{2, true, `
			{"type":"Heading","props":{"id":"heading","text":"New wording"}},
			{"type":"Email","props":{"id":"email","label":"Email"}},
			{"type":"Button","props":{"id":"submit","label":"Submit","action":"submit"}}`,
			`{"type":"Text","props":{"id":"success","text":"Thank you."}}`},
		{3, false, `
			{"type":"Heading","props":{"id":"heading","text":"Site maintenance"}},
			{"type":"Text","props":{"id":"description","text":"Back in an hour."}}`, ""},
		{4, false, `{"type":"Heading","props":{"id":"same","text":"Already converted"}}`, ""},
	} {
		version, err := scope.OnsiteFormVersion().Get(ctx, test.id)
		require.NoError(t, err)
		issue, err := version.Content.Check(test.popup)
		require.NoError(t, err)
		assert.Nil(t, issue)
		assert.JSONEq(t, `{"root":{"props":{`+theme+`,"capture":[`+test.capture+`],"success":[`+test.success+`]}},"content":[]}`,
			string(onsiteformdef.ContentJSON(version.Content)))
	}
}
