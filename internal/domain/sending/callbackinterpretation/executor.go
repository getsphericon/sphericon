package callbackinterpretation

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// receiveDeliveryCallback reads a callback of an SMS Integration on a Connection: it has no Inbound
// adapter, and the Connection's account verifies it.
func (m *Receiver) receiveDeliveryCallback(ctx context.Context, row *ent.Integration, in inboundfacts.Callback, receivedAt time.Time) (Answer, error) {
	// The secret hook key has already established the Workspace and the Sending integration.
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	setup, err := m.integ.PhoneCallbackVerification(ctx, s, row)
	if err != nil {
		return Answer{}, m.refused(ctx, row, "", err)
	}
	if setup.Credentials == nil {
		return Answer{}, inboundfacts.ErrNoHook
	}
	result, err := m.phoneCallback(ctx, row.Channel, smscallback.Provider{
		ID: string(setup.Provider), Version: setup.Version, Credentials: setup.Credentials, Settings: setup.Settings, Headers: setup.Headers, Address: setup.Address,
	}, inbound.Request{URL: in.URL, Method: in.Method, Header: in.Header, Body: in.Body})
	if err != nil {
		return Answer{}, m.refused(ctx, row, "", err)
	}
	if result.Incomplete {
		// The Provider is answered as if all of it was taken: the log is what is left of the lost part.
		slog.ErrorContext(ctx, "ingest hook: part of a verified callback could not be read and is lost",
			"workspace_id", row.WorkspaceID, "integration_id", row.ID, "channel", row.Channel)
	}
	if err := m.interpretation.interpret(ctx, s, InterpretInput{Integration: row, Result: result, Body: in.Body}, receivedAt, 0); err != nil {
		if errors.Is(err, inboundfacts.ErrUnauthentic) {
			return Answer{}, m.refused(ctx, row, "", err)
		}
		return Answer{}, err
	}
	return lo.FromPtr(result.Answer), nil
}

// phoneCallback has the adapter verify a callback of a sender on a phone number, and reads its reply
// by the sender's Channel.
func (m *Receiver) phoneCallback(ctx context.Context, channel channels.Channel, p smscallback.Provider, in inbound.Request) (inboundfacts.Result, error) {
	switch channel {
	case channels.SMS:
		return m.sms.Handle(ctx, p, in)
	case channels.WhatsApp:
		return m.whatsapp.Handle(ctx, p, in)
	case channels.Email, channels.Telegram:
	}
	return inboundfacts.Result{}, inboundfacts.ErrNoHook
}
