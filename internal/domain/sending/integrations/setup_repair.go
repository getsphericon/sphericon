package integrations

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
)

// RepairSetup repairs an unconfirmed sender setup on the Connection. The sender's Channel
// picks the path: the input carries the sender's own create settings.
func (m *Module) RepairSetup(ctx context.Context, s *ent.Scoped, connectionID int64, in CreateInput) (connections.SetupOutcome, error) {
	sms := in.Config.SMS != nil && in.Config.SMS.ConnectionID == connectionID
	telegram := in.Config.Telegram != nil && in.Config.Telegram.ConnectionID == connectionID
	if !sms && !telegram {
		return connections.SetupOutcome{}, ErrNotFound
	}
	setup := &senderSetup{marked: true, repair: true, repairInput: repairSettings(in), outcome: connections.SetupOutcome{ConnectionID: &connectionID}}
	_, err := m.create(ctx, s, in, nil, setup)
	if errors.Is(err, errSenderUnconfirmed) {
		setup.outcome.State = connections.SetupUnconfirmed
		return setup.outcome, nil
	}
	return setup.outcome, err
}

// hookKey derives the hook key of a setup attempt by HKDF over the attempt's seed and the info
// naming what the key is for, so a retry derives the same key without the clear key being kept.
func hookKey(seed []byte, info string) (string, error) {
	raw, err := hkdf.Key(sha256.New, seed, nil, info, 30)
	if err != nil {
		return "", err
	}
	return "omik_" + base64.RawURLEncoding.EncodeToString(raw), nil
}
