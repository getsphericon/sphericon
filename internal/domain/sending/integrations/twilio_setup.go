package integrations

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func (m *Module) RepairTwilioSetup(ctx context.Context, s *ent.Scoped, connectionID int64, in CreateInput) (connections.SetupOutcome, error) {
	if in.Config.SMS == nil || in.Config.SMS.ConnectionID != connectionID {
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

func (m *Module) prepareTwilioCallback(ctx context.Context, s *ent.Scoped, account connections.SMSAccount, cfg smsroute.Config, key *string, setup *senderSetup) (bool, error) {
	target := smsClaimKey(account.Provider, cfg.From())
	kind, _ := twilio.FromKind(cfg.From())
	if setup != nil && kind == messaging.SMSFromNumber {
		registered, apply, err := m.checkTwilioSetup(ctx, s, account, cfg, key, setup, target)
		if err != nil || !apply {
			return registered, err
		}
	} else {
		intent := setup
		// Alphanumeric senders have no callback to register.
		if kind == messaging.SMSFromAlphanumeric {
			intent = nil
		}
		if err := m.beginSenderRemote(ctx, s, intent, target, *key); err != nil {
			return false, err
		}
	}
	registered, err := m.configureTwilioCallback(ctx, account.Version, account.SendCredentials(), cfg.Settings, *key)
	if setup != nil && setup.marked && !registered {
		setup.remoteRefused = errors.Is(err, messaging.ErrSMSUnauthorized) || errors.Is(err, messaging.ErrSMSSenderNotFound)
		if !setup.remoteRefused {
			// A lost reply can follow a successful remote update. Read while the number
			// claim is still held and commit the sender if the intended assignment holds.
			if m.twilioCallbackMatches(ctx, account, cfg, *key) {
				return true, nil
			}
			return false, errSenderUnconfirmed
		}
	}
	if err != nil {
		return false, twilioRefusal(err, cfg.From())
	}
	return registered, nil
}

// checkTwilioSetup runs under the exclusive number lock. The derived callback key binds
// the intent to the original Twilio account and number without retaining a clear hook key.
func (m *Module) checkTwilioSetup(ctx context.Context, s *ent.Scoped, account connections.SMSAccount, cfg smsroute.Config, key *string, setup *senderSetup, target int64) (registered, apply bool, err error) {
	if setup.repair {
		setup.attempt, err = m.accounts.ClaimSetupRepair(ctx, s, connections.SetupRepairInput{ConnectionID: account.ID, Target: target, Sender: setup.repairInput})
		if err != nil {
			return false, false, err
		}
	}
	auth := account.SendCredentials()
	raw, err := hkdf.Key(sha256.New, setup.attempt.HookSeed(), nil, "sending-setup/twilio/callback/"+auth["accountSid"]+"/"+cfg.From(), 30)
	if err != nil {
		return false, false, err
	}
	*key = "omik_" + base64.RawURLEncoding.EncodeToString(raw)
	if !setup.marked || setup.planned {
		return false, true, m.beginSenderRemote(ctx, s, setup, target, *key)
	}
	attempt := setup.attempt
	if attempt.RemoteTarget == nil || *attempt.RemoteTarget != target || attempt.RemoteHookDigest == nil ||
		!credentials.VerifySecret(*key, *attempt.RemoteHookDigest) || m.twilioNumbers == nil {
		return false, false, errSenderUnconfirmed
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return false, false, err
	}
	held, err := otherSetupHoldsRemote(ctx, client, attempt, target)
	if err != nil {
		return false, false, err
	}
	if held {
		return false, false, errSenderUnconfirmed
	}
	callback, ok := m.twilioNumbers.Read(ctx, auth, cfg.From())
	if !ok || callback.ApplicationSID != "" || callback.MessagingService != "" {
		return false, false, errSenderUnconfirmed
	}
	registered = m.matchesTwilioCallback(callback, *key)
	apply = setup.repair && callback.URL == "" && callback.FallbackURL == ""
	if !registered && !apply {
		return false, false, errSenderUnconfirmed
	}
	if err := m.accounts.CheckSetupOwner(ctx, s, attempt); err != nil {
		return false, false, err
	}
	setup.remoteAllowed = true
	return registered, apply, nil
}

func twilioNumberRepair(account connections.SMSAccount, cfg smsroute.Config) bool {
	kind, _ := twilio.FromKind(cfg.From())
	return account.Provider == providers.Twilio.ID() && kind == messaging.SMSFromNumber && len(account.CallbackCredentials()) != 0
}

func (m *Module) matchesTwilioCallback(callback twilio.NumberCallback, key string) bool {
	return callback.URL == m.hookURL(key) && callback.Method == http.MethodPost &&
		callback.ApplicationSID == "" && callback.MessagingService == ""
}

func (m *Module) twilioCallbackMatches(ctx context.Context, account connections.SMSAccount, cfg smsroute.Config, key string) bool {
	if m.twilioNumbers == nil {
		return false
	}
	callback, ok := m.twilioNumbers.Read(ctx, account.SendCredentials(), cfg.From())
	return ok && m.matchesTwilioCallback(callback, key)
}
