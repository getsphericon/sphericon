package callbackinterpretation

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// receiveDeliveryCallback reads a callback of an SMS Integration on a Connection: it has no Inbound
// adapter, and the Connection's account verifies it.
func (m *Receiver) receiveDeliveryCallback(ctx context.Context, row *ent.Integration, in inboundfacts.Callback, receivedAt time.Time) (Answer, error) {
	// The secret hook key has already established the Workspace and the Sending integration.
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	setup, err := m.integ.SMSCallbackVerification(ctx, s, row)
	if err != nil {
		return Answer{}, m.refused(ctx, row, "", err)
	}
	if setup.Credentials == nil {
		return Answer{}, inboundfacts.ErrNoHook
	}
	result, err := m.sms.Handle(ctx, smscallback.Provider{
		ID: string(setup.Provider), Version: setup.Version, Credentials: setup.Credentials, Settings: setup.Settings, Headers: setup.Headers,
	}, inbound.Request{URL: in.URL, Method: in.Method, Header: in.Header, Body: in.Body})
	if err != nil {
		return Answer{}, m.refused(ctx, row, "", err)
	}
	if err := m.interpretation.interpret(ctx, s, InterpretInput{Integration: row, Result: result, Body: in.Body}, receivedAt, 0); err != nil {
		if errors.Is(err, inboundfacts.ErrUnauthentic) {
			return Answer{}, m.refused(ctx, row, "", err)
		}
		return Answer{}, err
	}
	return lo.FromPtr(result.Answer), nil
}
