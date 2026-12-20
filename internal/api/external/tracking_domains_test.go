package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A token creates, lists, verifies and removes the Workspace's Tracking domain (ADR 0071), with the
// CNAME to publish at the Instance's edge host.
func TestExternalTrackingDomainLifecycle(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsRead, apitokens.ScopeTrackingDomainsWrite)
	ctx := t.Context()

	created, err := c.TrackingDomainsCreate(ctx, &externalapi.SetTrackingDomainInput{Host: "links.acme.com"}, externalapi.TrackingDomainsCreateParams{})
	require.NoError(t, err)
	set := created.Response
	assert.Equal(t, externalapi.TrackingDomainRotationStateCurrent, set.RotationState)
	assert.Equal(t, externalapi.TrackingDomainServingStatePending, set.ServingState)
	assert.Equal(t, externalapi.CnameRecordTypeCNAME, set.Record.Type)
	assert.Equal(t, testhelper.TrackingCNAMETarget, set.Record.Target)
	assert.Equal(t, externalapi.DnsRecordTypeTXT, set.OwnershipRecord.Type)
	assert.Equal(t, "_sphericon-tracking.links.acme.com", set.OwnershipRecord.Host)
	assert.Regexp(t, `^sphericon-tracking=[a-z2-7]{32}$`, set.OwnershipRecord.Value, "a token of its own, made with the row")

	list, err := c.TrackingDomainsList(ctx)
	require.NoError(t, err)
	hosts := lo.Map(list.Items, func(d externalapi.TrackingDomainResource, _ int) string { return d.Host })
	require.Equal(t, []string{"links.acme.com"}, hosts)

	read, err := c.TrackingDomainsGet(ctx, externalapi.TrackingDomainsGetParams{TrackingDomainId: set.ID})
	require.NoError(t, err)
	assert.Equal(t, "links.acme.com", read.Host)
	_, err = c.TrackingDomainsGet(ctx, externalapi.TrackingDomainsGetParams{TrackingDomainId: testhelper.EID[externalapi.EntityId](999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.TrackingDomainsVerify(ctx, externalapi.TrackingDomainsVerifyParams{TrackingDomainId: set.ID})
	require.NoError(t, err)

	err = c.TrackingDomainsRemove(ctx, externalapi.TrackingDomainsRemoveParams{TrackingDomainId: set.ID})
	require.NoError(t, err)
}

func TestExternalTrackingDomainsNeedTheirScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	reader := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsRead)
	_, err := reader.TrackingDomainsCreate(ctx, &externalapi.SetTrackingDomainInput{Host: "links.acme.com"}, externalapi.TrackingDomainsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writer := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsWrite)
	_, err = writer.TrackingDomainsList(ctx)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")
}
