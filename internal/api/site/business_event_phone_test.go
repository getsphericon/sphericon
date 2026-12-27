package site_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// typedPhoneDesk names a person by email and names, with a phone as they typed it.
type typedPhoneDesk struct {
	integrationstest.ReferenceSupportDesk
}

func (d typedPhoneDesk) Provider() providerexec.Provider {
	provider := d.ReferenceSupportDesk.Provider()
	provider.Notifications = d
	return provider
}

func (d typedPhoneDesk) ResolveNotification(ctx context.Context, req *v1.ResolveNotificationRequest) (*v1.ResolveNotificationResponse, error) {
	reply, err := d.ReferenceSupportDesk.ResolveNotification(ctx, req)
	for _, item := range reply.GetOperations().GetItems() {
		if identify := item.GetIdentify(); identify != nil {
			identify.TraitsJson = []byte(`{"email":"typed-phone@example.com","firstName":"Ada","lastName":"Byron","phone":"call me"}`)
		}
	}
	return reply, err
}

func TestABusinessEventKeepsThePersonWhosePhoneCannotBeRead(t *testing.T) {
	desk := typedPhoneDesk{integrationstest.ReferenceSupportDesk{OccurredAt: time.Now().UTC().Truncate(time.Second).Add(-time.Minute)}}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	_, _, deliver := notifiedDesk(t, env)
	deliver("stored")
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	person, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email("typed-phone@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new("Ada"), person.FirstName)
	assert.Equal(t, new("Byron"), person.LastName)
	assert.Nil(t, person.Phone)
}
