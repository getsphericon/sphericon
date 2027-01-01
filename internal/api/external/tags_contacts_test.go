package external_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalTagsRemoveForAnUnknownOrForeignContactIsNotFound(t *testing.T) {
	for name, id := range map[string]int64{"unknown": 999999, "of another Workspace": fixtures.ContactGlobexID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.TagsRemoveParams{ContactID: entityIDString(id), TagID: testhelper.EID[externalapi.EntityID](fixtures.TagVipID)}

			err := api.TagsRemove(t.Context(), params)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			kept := contactTagNames(t, env, fixtures.ContactAliceID)
			assert.Equal(t, []string{"newsletter", "vip"}, kept)
		})
	}
}

func TestExternalContactsCreatePersistsCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	form := &externalapi.CreateContactInput{
		Email:        externalapi.NewOptNilEmailAddress("fields@example.com"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
	}

	created, err := api.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	stored, err := env.Unscoped.Contact.Get(t.Context(), testhelper.Key(created.Response.ID))
	require.NoError(t, err)
	assert.Equal(t, "pro", stored.CustomFields["plan"])
}
