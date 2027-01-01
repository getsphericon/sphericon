package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// A Contact is sent again for its Sources, and nobody edited it: an editor that has it open saves over no change, and
// a sync by updated_at has nothing to take. Neither person of the fixtures has a visit, and one has Sources to lose.
func TestAChangeOfTheSourcesIsNoEditOfTheContact(t *testing.T) {
	for name, tc := range map[string]struct {
		contact   int64
		sentAgain bool
	}{
		"Sources that change":    {fixtures.ContactFeedlabNoraID, true},
		"Sources that stay same": {fixtures.ContactFeedlabTheoID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			before, err := env.Unscoped.Contact.Get(t.Context(), tc.contact)
			require.NoError(t, err)
			env.EnqueueJob(t, contactsources.FindArgs{WorkspaceID: fixtures.FeedlabID, ContactIDs: []int64{tc.contact}})

			env.PerformEnqueuedJobs(t, contactsources.FindArgs{})

			after, err := env.Unscoped.Contact.Get(t.Context(), tc.contact)
			require.NoError(t, err)
			assert.Equal(t, tc.sentAgain, after.WrittenXid > before.WrittenXid)
			assert.Equal(t, before.Revision, after.Revision)
			assert.Equal(t, before.UpdatedAt, after.UpdatedAt)
		})
	}
}
