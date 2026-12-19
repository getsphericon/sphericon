package integrations

import (
	"context"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
)

// callbackVerdict is what the app concludes from the Provider's read of a sender's callback
// (ADR 0308); the adapter only reports what it holds.
type callbackVerdict int

const (
	// verdictUnknown is a failed read: no evidence.
	verdictUnknown callbackVerdict = iota
	// verdictOurs is the Integration's hook URL with nothing else holding the route.
	verdictOurs
	// verdictFree is no address with nothing else holding the route.
	verdictFree
	// verdictHeld is any other answer: another address, or something else holding the route.
	verdictHeld
	// verdictNone is a sender with no callback (`UNSUPPORTED`).
	verdictNone
)

// readSMSCallback asks the adapter what the Provider holds for the sender and judges it against
// the hook URL of key.
func (m *Module) readSMSCallback(ctx context.Context, account connections.SMSAccount, cfg smsroute.Config, key string) callbackVerdict {
	reply, err := smsCallbackCall(ctx, m, func(ctx context.Context, c providerexec.SMSCallbackConfigurer) (*v1.ReadSMSCallbackResponse, error) {
		return c.ReadSMSCallback(ctx, &v1.ReadSMSCallbackRequest{
			ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(), Settings: cfg.Settings,
		})
	})
	if err != nil {
		return verdictUnknown
	}
	switch reply.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
	case v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return verdictNone
	default:
		return verdictUnknown
	}
	switch {
	case reply.GetHeldElsewhere():
		return verdictHeld
	case reply.GetUrl() == m.hookURL(key):
		return verdictOurs
	case reply.GetUrl() == "":
		return verdictFree
	}
	return verdictHeld
}

// attemptHookKey derives the hook key of a setup attempt by HKDF over the attempt's seed, the
// Provider id, the values of the account schema's `x-identity` fields (ADR 0307) and the sender,
// so a retry derives the same key without the clear key being kept and without the app naming
// any Provider's field.
func attemptHookKey(seed []byte, account connections.SMSAccount, from string) (string, error) {
	parts := make([]string, 0, len(account.Setup.Account.Identity)+2)
	parts = append(parts, string(account.Provider))
	for _, field := range account.Setup.Account.Identity {
		parts = append(parts, account.Authorization[field])
	}
	parts = append(parts, from)
	return hookKey(seed, "sending-setup/callback/"+strings.Join(parts, "\x00"))
}

// checkCallbackSetup runs under the exclusive sender lock for any Provider that declares Callback
// setup. It derives the attempt's hook key, and for a retry reads what the Provider holds instead
// of writing again: a state when the read settles the sender, apply when the repair may set the
// address on a free sender, and errSenderUnconfirmed when nothing is established.
func (m *Module) checkCallbackSetup(ctx context.Context, s *ent.Scoped, account connections.SMSAccount, cfg smsroute.Config, key *string, setup *senderSetup, target int64) (state smsroute.CallbackSetup, apply bool, err error) {
	if setup.repair {
		setup.attempt, err = m.accounts.ClaimSetupRepair(ctx, s, connections.SetupRepairInput{ConnectionID: account.ID, Target: target, Sender: setup.repairInput})
		if err != nil {
			return "", false, err
		}
	}
	if *key, err = attemptHookKey(setup.attempt.HookSeed(), account, cfg.From()); err != nil {
		return "", false, err
	}
	if !setup.marked || setup.planned {
		return "", true, m.beginSenderRemote(ctx, s, setup, target, *key)
	}
	attempt := setup.attempt
	if attempt.RemoteTarget == nil || *attempt.RemoteTarget != target || attempt.RemoteHookDigest == nil ||
		!credentials.VerifySecret(*key, *attempt.RemoteHookDigest) {
		return "", false, errSenderUnconfirmed
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return "", false, err
	}
	held, err := otherSetupHoldsRemote(ctx, client, attempt, target)
	if err != nil {
		return "", false, err
	}
	if held {
		return "", false, errSenderUnconfirmed
	}
	switch m.readSMSCallback(ctx, account, cfg, *key) {
	case verdictOurs:
		state = smsroute.CallbacksRegistered
	case verdictNone:
		state = smsroute.CallbacksNone
	case verdictFree:
		if !setup.repair {
			return "", false, errSenderUnconfirmed
		}
		apply = true
	case verdictUnknown, verdictHeld:
		return "", false, errSenderUnconfirmed
	}
	if err := m.accounts.CheckSetupOwner(ctx, s, attempt); err != nil {
		return "", false, err
	}
	setup.remoteAllowed = true
	return state, apply, nil
}
