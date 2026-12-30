package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Contact's page reads how and when the address was verified (ADR 0428). A Member who edits
// another field leaves that as it is, and one who changes the address leaves the new one not verified.
func TestAMemberReadsHowAnAddressWasVerifiedAndANewOneIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.ContactExportSubjectID)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(id)}
	renaming := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateContactInput) { in.FirstName = "Renamed" })

	renamed, err := c.SiteContactsUpdate(ctx, renaming, params)
	require.NoError(t, err)
	moving := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateContactInput) { in.Email = "moved.subject@example.com" })
	moved, err := c.SiteContactsUpdate(ctx, moving, params)
	require.NoError(t, err)

	assert.Equal(t, siteapi.EmailVerifiedViaServer, renamed.EmailVerification.Value.Via)
	assert.Equal(t, time.Date(2026, time.February, 2, 0, 0, 0, 0, time.UTC), time.Time(renamed.EmailVerification.Value.VerifiedAt).UTC())
	assert.Equal(t, "moved.subject@example.com", moved.Email)
	assert.True(t, moved.EmailVerification.Null)
}

func TestAContactMadeByHandIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("by.hand@example.com")},
		siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	assert.True(t, created.EmailVerification.Null)
}
