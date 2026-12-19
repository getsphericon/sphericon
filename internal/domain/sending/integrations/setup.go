package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingsetupsubmission"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsetup"
)

var (
	errSenderConnectionRequired = validation.RefuseField(fieldname.Config, "sender setup requires a Connection", i18n.ErrorsProviderSettingsInvalid)
	errSenderRemotePlanned      = errors.New("sender setup provider change planned")
	errSenderUnconfirmed        = errors.New("sender setup provider change is not confirmed")
	errSenderRemoteHeld         = validation.ConflictField(fieldname.Config, "sender setup already has an unresolved Provider change", i18n.ErrorsProviderSettingsInvalid)
)

type senderSetup struct {
	attempt       connections.SetupAttempt
	repairInput   CreateInput
	outcome       connections.SetupOutcome
	marked        bool
	repair        bool
	planned       bool
	remoteAllowed bool
	remoteRefused bool
}

func (m *Module) CreateSenderSetup(ctx context.Context, s *ent.Scoped, caller connections.SetupCaller, in CreateInput) (connections.SetupOutcome, error) {
	connectionID := senderConnection(&in.Config)
	if connectionID == nil {
		return connections.SetupOutcome{}, errSenderConnectionRequired
	}
	claim, err := m.accounts.ClaimSetup(ctx, s, connections.SetupClaimInput{
		Submission:   caller.Submission(sendingsetup.Sender),
		ConnectionID: connectionID, Input: in, Sender: repairSettings(in),
	})
	if err != nil || claim.Outcome.State != "" {
		return claim.Outcome, err
	}
	return m.saveSenderSetup(ctx, s, claim.Attempt, *connectionID, in)
}

type KnownSenderInput struct {
	Account connections.CreateInput
	Sender  CreateInput
}

func (m *Module) CreateKnownSenderSetup(ctx context.Context, s *ent.Scoped, caller connections.SetupCaller, in KnownSenderInput) (connections.SetupOutcome, error) {
	if id := senderConnection(&in.Sender.Config); id == nil || *id != 0 {
		return connections.SetupOutcome{}, errSenderConnectionRequired
	}
	claim, err := m.accounts.ClaimSetup(ctx, s, connections.SetupClaimInput{
		Submission: caller.Submission(sendingsetup.KnownSender),
		Input:      in, Sender: repairSettings(in.Sender),
	})
	if err != nil || claim.Outcome.State != "" {
		return claim.Outcome, err
	}
	attempt := claim.Attempt
	if attempt.ConnectionID == nil {
		if err := m.checkKnownTelegramSender(ctx, s, in); err != nil {
			return connections.SetupOutcome{}, err
		}
		id, err := m.accounts.SaveSetupAccount(ctx, s, attempt, in.Account)
		if err != nil {
			return connections.SetupOutcome{}, err
		}
		attempt.ConnectionID = &id
	}
	in.Sender.Config = configOnAccount(in.Sender.Config, *attempt.ConnectionID)
	return m.saveSenderSetup(ctx, s, attempt, *attempt.ConnectionID, in.Sender)
}

// Reject a bot already claimed before creating an account. Sender creation
// checks the claim again under the same Provider resource lock.
func (m *Module) checkKnownTelegramSender(ctx context.Context, s *ent.Scoped, in KnownSenderInput) error {
	token := in.Account.Authorization[fieldname.Token]
	if in.Sender.Config.Telegram == nil || !telegram.ValidToken(token) {
		return nil
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		err := m.claimTelegram(ctx, ts, 0, token)
		if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Field() == fieldToken {
			return refusal.On(validation.Nested(fieldname.Authorization, fieldname.Token))
		}
		return err
	})
}

func configOnAccount(config ConfigInput, connectionID int64) ConfigInput {
	switch {
	case config.SMTP != nil:
		sender := *config.SMTP
		sender.ConnectionID = connectionID
		config.SMTP = &sender
	case config.SES != nil:
		sender := *config.SES
		sender.ConnectionID = connectionID
		config.SES = &sender
	case config.SMS != nil:
		sender := *config.SMS
		sender.ConnectionID = connectionID
		config.SMS = &sender
	case config.Telegram != nil:
		sender := *config.Telegram
		sender.ConnectionID = connectionID
		config.Telegram = &sender
	}
	return config
}

// Repair identifies the account through the scoped intent. Compare the sender
// settings independently of whether the original request supplied that account.
func repairSettings(in CreateInput) CreateInput {
	in.Config = configOnAccount(in.Config, 0)
	return in
}

// saveSenderSetup continues the sender phase of a claimed submission.
func (m *Module) saveSenderSetup(ctx context.Context, s *ent.Scoped, attempt connections.SetupAttempt, connectionID int64, in CreateInput) (connections.SetupOutcome, error) {
	setup := &senderSetup{attempt: attempt, marked: attempt.RemoteTarget != nil, outcome: connections.SetupOutcome{ConnectionID: &connectionID}}
	_, err := m.create(ctx, s, in, nil, setup)
	if setup.outcome.State == connections.SetupConnected {
		return setup.outcome, nil
	}
	if setup.marked && !setup.remoteRefused {
		setup.outcome.State = connections.SetupUnconfirmed
		return setup.outcome, nil
	}
	fields := safeSenderRefusal(err)
	if fields == nil {
		return connections.SetupOutcome{}, err
	}
	if err := m.accounts.FinishSenderSetup(ctx, s, attempt, connections.FinishSenderSetupInput{Errors: fields}); err != nil {
		return connections.SetupOutcome{}, err
	}
	setup.outcome.State = connections.SetupSenderRequired
	setup.outcome.Errors = fields
	return setup.outcome, nil
}

func safeSenderRefusal(err error) map[string][]string {
	fields := validation.Fields(err)
	if form, ok := errors.AsType[*validation.FieldsError](fields); ok {
		return form.Messages()
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
		switch refusal.Kind() {
		case validation.KindRefused, validation.KindConflict, validation.KindNotFound, validation.KindInvalidReference:
			field := refusal.Field()
			if field == "" {
				field = fieldname.Config
			}
			return map[string][]string{field: {validation.Message(refusal)}}
		case validation.KindDenied, validation.KindUnauthorized, validation.KindIncomplete, validation.KindUnlicensed, validation.KindUnprocessable, validation.KindUnavailable, validation.KindGone:
			return nil
		}
	}
	return nil
}

// otherSetupHoldsRemote runs inside the Provider resource lock, across Workspaces.
func otherSetupHoldsRemote(ctx context.Context, client *ent.Unscoped, attempt connections.SetupAttempt, target int64) (bool, error) {
	return client.SendingSetupSubmission.Query().Where(sendingsetupsubmission.RemoteTarget(target),
		sendingsetupsubmission.IDNEQ(attempt.SubmissionID())).Exist(ctx)
}

// beginSenderRemote runs under the existing resource lock. A competing submission, including
// one in another Workspace, cannot start a write while the result for this resource is unknown.
func (m *Module) beginSenderRemote(ctx context.Context, ts *ent.Scoped, setup *senderSetup, target int64, key string) error {
	var attempt connections.SetupAttempt
	if setup != nil {
		attempt = setup.attempt
	}
	client, err := m.bus.UnscopedIn(ts)
	if err != nil {
		return err
	}
	held, err := otherSetupHoldsRemote(ctx, client, attempt, target)
	if err != nil {
		return err
	}
	if held {
		return errSenderRemoteHeld
	}
	if setup == nil {
		return nil
	}
	digest := credentials.HashSecret(key)
	if setup.marked {
		if !setup.planned || *attempt.RemoteTarget != target || *attempt.RemoteHookDigest != digest {
			return errSenderUnconfirmed
		}
		setup.planned = false
		if err := m.accounts.CheckSetupOwner(ctx, ts, attempt); err != nil {
			return err
		}
		setup.remoteAllowed = true
		return nil
	}
	if err := m.accounts.RecordSetupRemote(ctx, ts, attempt, connections.SetupRemoteIntent{Target: target, HookDigest: digest}); err != nil {
		return err
	}
	setup.attempt.RemoteTarget = &target
	setup.attempt.RemoteHookDigest = &digest
	setup.planned = true
	return errSenderRemotePlanned
}
