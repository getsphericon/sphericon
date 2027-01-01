package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// The Unheld and Initech stores hold waiting deliveries that identify and track people, as an
// adapter of any service may send them (ADR 0337).

// keptDelivery reads a delivery with the operations it keeps.
func keptDelivery(t *testing.T, env *testhelper.TestEnv, id int64) (*ent.BusinessEventDelivery, []*integrationv1.EventSourceResult) {
	t.Helper()
	row, err := env.Unscoped.BusinessEventDelivery.Get(t.Context(), id)
	require.NoError(t, err)
	var kept integrationv1.BusinessEvents
	require.NoError(t, proto.Unmarshal(row.NormalizedDelivery, &kept))
	return row, kept.GetOperations()
}

// ignoredAsErased is an operation as an Erasure leaves it: nothing of the person, and nothing to do.
func ignoredAsErased(kind businesseventprocessing.OperationKind) businesseventprocessing.Operation {
	return businesseventprocessing.Operation{Kind: kind, Outcome: businesseventprocessing.OperationIgnored, Reason: new("erased")}
}

// An Erasure drops what identifies and tracks the person, a Track that relies on the Identify before it
// included, and leaves another person's Track in the delivery to be recorded.
func TestAnErasureDropsThePersonsOperationsFromAWaitingDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	_, before := keptDelivery(t, env, fixtures.BusinessEventDeliveryUnheldIdentifyID)
	require.Equal(t, "other@unheld.test", before[2].GetEmail())

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	row, after := keptDelivery(t, env, fixtures.BusinessEventDeliveryUnheldIdentifyID)
	gone := &integrationv1.EventSourceResult{Operation: &integrationv1.EventSourceResult_Ignore{Ignore: &integrationv1.EventSourceIgnore{Reason: "erased"}}}
	identifyGone := proto.Equal(gone, after[0])
	trackGone := proto.Equal(gone, after[1])
	otherKept := proto.Equal(before[2], after[2])
	assert.True(t, identifyGone, "the Identify: %v", after[0])
	assert.True(t, trackGone, "the Track of the identified person: %v", after[1])
	assert.True(t, otherKept, "another person's Track: %v", after[2])
	assert.Equal(t, businesseventprocessing.Pending, row.ProcessingState)
	assert.Equal(t, []businesseventprocessing.Operation{
		ignoredAsErased(businesseventprocessing.Identify), ignoredAsErased(businesseventprocessing.Track),
		{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationPending},
	}, row.Operations)
	// The digest of other@unheld.test in Unheld.
	assert.Equal(t, []string{"6c3b7e6a5cf63b48cd709a455299dfc932ab51a6558b317b3a3e75d188c540cf"}, row.PersonDigests)
}

// What a Contact did when it had the erased address stays the Contact's and loses the address with
// whatever repeats it.
func TestAnErasureOfAFormerAddressLeavesTheContactItsWaitingOperations(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	row, operations := keptDelivery(t, env, fixtures.BusinessEventDeliveryUnheldMonaID)
	operation := operations[0]
	track := operation.GetTrack()
	properties := string(track.GetPropertiesJson())
	assert.Equal(t, "mona-1", operation.GetUserId())
	assert.Empty(t, operation.GetEmail())
	assert.Equal(t, "Plan Changed", track.GetAction())
	assert.JSONEq(t, `{"plan":"silver"}`, properties)
	assert.Equal(t, []businesseventprocessing.Operation{{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationPending}}, row.Operations)
	// The digest of mona-1 in Unheld.
	assert.Equal(t, []string{"097f2a2219e7e78104cf02964fdd31fec4c39a357f6e366e9649833edf8933da"}, row.PersonDigests)
}

// A delivery that names a Contact by its subject_id or its phone alone is found too, and does not bring
// the person back once its store resumes.
func TestAWaitingDeliveryDoesNotBringAnErasedContactBack(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.InitechID)

	eraseErasable(t, env)

	erased, _ := keptDelivery(t, env, fixtures.BusinessEventDeliveryErasableIdentifyID)
	assert.Equal(t, []businesseventprocessing.Operation{
		ignoredAsErased(businesseventprocessing.Identify), ignoredAsErased(businesseventprocessing.Track),
	}, erased.Operations)
	assert.Nil(t, erased.PersonDigests)

	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	// test writes: resuming the store queues the waiting deliveries, whose processing is what the test checks.
	_, err := owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.InitechID),
		ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionInitechStoreID),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})

	settled, _ := keptDelivery(t, env, fixtures.BusinessEventDeliveryErasableIdentifyID)
	assert.Equal(t, businesseventprocessing.Ignored, settled.ProcessingState)
	recreated, err := scope.Contact().Query().
		Where(contact.Or(contact.SubjectID("user-erin-300"), contact.Phone("+14155550300"))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, recreated)
}

// The Privacy request lookup counts every waiting delivery that names the address, whatever it reports.
func TestTheLookupCountsTheWaitingDeliveriesThatIdentifyOrTrackTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	unheld := scoped.New(env.DB, fixtures.UnheldID)

	held, err := erasure.Lookup(t.Context(), unheld, unheldAddress)
	require.NoError(t, err)
	err = erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)
	erased, err := erasure.Lookup(t.Context(), unheld, unheldAddress)
	require.NoError(t, err)

	assert.Equal(t, 2, held.UnsettledDeliveries)
	assert.Equal(t, 0, erased.UnsettledDeliveries)
}
