package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// SeedSharedVisitorID gives the export-subject Contact of Acme two Visitors of one anonymousId, the
// tracker's and the RudderStack Event source's, and an Event on each ("Tracker Viewed" and
// "Platform Viewed"). It returns the anonymousId they share.
func SeedSharedVisitorID(tb testing.TB, env *TestEnv) string {
	tb.Helper()
	ctx := tb.Context()
	scoped := env.DB.Scoped(fixtures.AcmeID)
	rudder := int64(fixtures.EventSourceAcmeRudderStackID)
	const sameID = "same-anonymous-id"
	shop := Module[*visitors.Module](env)
	for _, ref := range []visitors.Ref{{VisitorID: sameID}, {EventSourceID: &rudder, VisitorID: sameID}} {
		_, err := shop.BindIn(ctx, scoped, visitors.BindInput{Visitor: ref, ContactID: fixtures.ContactExportSubjectID})
		require.NoError(tb, err)
	}
	require.NoError(tb, shop.Collect(ctx, scoped, []visitors.CollectEventInput{{VisitorID: sameID, Action: "Tracker Viewed"}}))
	require.NoError(tb, Module[*eventrecording.Module](env).RecordAnonymous(ctx, scoped, eventrecording.AnonymousInput{
		EventSourceID: rudder, VisitorID: sameID, Action: "Platform Viewed"}))
	return sameID
}
