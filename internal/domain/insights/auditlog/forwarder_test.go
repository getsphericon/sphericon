package auditlog_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type dispatched struct{ names []string }

func (d *dispatched) Dispatch(_ context.Context, _ *scoped.Scoped, w events.WebhookDelivery) error {
	d.names = append(d.names, w.Name)
	return nil
}

// licensedReader is a Reader whose License includes the Audit log.
type licensedReader struct{ auditlog.Reader }

func (licensedReader) Licensed() bool { return true }

func TestTheForwarderDeliversAuditEntriesOnlyWhereTheAuditLogIsLicensed(t *testing.T) {
	for name, tc := range map[string]struct {
		log  *auditlog.Log
		want []string
	}{
		"no audit log": {log: auditlog.New(nil, nil), want: []string{systemevent.ContactCreated}},
		"licensed":     {log: auditlog.New(licensedReader{}, nil), want: []string{events.NameAuditEntry, systemevent.ContactCreated}},
	} {
		t.Run(name, func(t *testing.T) {
			next := &dispatched{}
			forwarder := auditlog.Forwarder(next, tc.log)

			require.NoError(t, forwarder.Dispatch(t.Context(), nil, events.WebhookDelivery{Name: events.NameAuditEntry, ID: "d1"}))
			require.NoError(t, forwarder.Dispatch(t.Context(), nil, events.WebhookDelivery{Name: systemevent.ContactCreated, ID: "d2"}))

			assert.Equal(t, tc.want, next.names)
		})
	}
}
