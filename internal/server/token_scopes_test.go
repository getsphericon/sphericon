package server_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The external API checks the scopes each operation declares in the contract before the handler
// runs (ADR 0061): a valid token without one is refused 403, naming what it lacks, and the
// operation does nothing.
func TestATokenWithoutTheScopeOfItsOperationAnswers403(t *testing.T) {
	env := testhelper.Setup(t)
	var got answer
	reader := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsRead), extCapture(&got))

	// test writes: the call is the request the token scope refuses
	_, err := reader.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("scopeless@example.com"),
	}, externalapi.ContactsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, http.StatusForbidden, got.status)
	assert.JSONEq(t, `{"code":"forbidden","status":403,"title":"Forbidden","detail":"the API token lacks a scope this operation needs: contacts:write"}`, got.body)
	created := env.Unscoped.Contact.Query().Where(contact.Email("scopeless@example.com")).ExistX(t.Context())
	assert.False(t, created, "the refused call created nothing")
}

// An operation that declares two scopes needs both, and the refusal names each one missing.
func TestATokenWithoutEveryScopeOfItsOperationAnswers403NamingThem(t *testing.T) {
	env := testhelper.Setup(t)
	var got answer
	bare := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead), extCapture(&got))

	// test writes: the call is the request the token scope refuses
	_, err := bare.AutomationsPreviewHTTPStep(t.Context(), &externalapi.DryRunHTTPStepInput{
		Body: `{}`, ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactAliceID),
	})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.JSONEq(t, `{"code":"forbidden","status":403,"title":"Forbidden","detail":"the API token lacks a scope this operation needs: automations:write, contacts:read"}`, got.body)
}

// 401 is only for a credential that is no valid token: missing, malformed, unknown, revoked or
// expired.
func TestAnUnusableTokenAnswers401WhateverItsScopes(t *testing.T) {
	env := testhelper.Setup(t)
	for name, bearer := range map[string]string{
		"missing":      "",
		"malformed":    "not-a-token",
		"wrong secret": credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.ContractTokenSecret),
		"revoked":      credentials.APIToken.Value(fixtures.RevokedTokenPrefix, fixtures.RevokedTokenSecret),
		"expired":      credentials.APIToken.Value(fixtures.ExpiredTokenPrefix, fixtures.ExpiredTokenSecret),
	} {
		var got answer
		c := env.ExternalVia(t, bearer, extCapture(&got))

		_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{})

		testhelper.ExternalRefusal(t, err, http.StatusUnauthorized, name)
		assert.Equal(t, http.StatusUnauthorized, got.status, name)
	}
}
