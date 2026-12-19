package connections

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendingsetupsubmission"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var _ = db.Declare(
	db.Fault("sending_setup_submission_identity", "a submission is claimed with ON CONFLICT DO NOTHING"),
)

type SetupState string

const (
	SetupMissing        SetupState = "missing"
	SetupPending        SetupState = "pending"
	SetupRetryable      SetupState = "retryable"
	SetupSaved          SetupState = "saved"
	SetupRejected       SetupState = "rejected"
	SetupExpired        SetupState = "expired"
	SetupConnected      SetupState = "connected"
	SetupSenderRequired SetupState = "senderRequired"
	SetupUnconfirmed    SetupState = "unconfirmed"
)

type SetupSubmission struct {
	CallerID  int64
	Operation sendingsetupsubmission.Operation
	Key       uuid.UUID
}

type SetupCaller struct {
	CallerID int64
	Key      uuid.UUID
}

func (c SetupCaller) Submission(operation sendingsetupsubmission.Operation) SetupSubmission {
	return SetupSubmission{CallerID: c.CallerID, Key: c.Key, Operation: operation}
}

type SetupOutcome struct {
	State        SetupState
	ConnectionID *int64
	SenderID     *int64
	Errors       map[string][]string
}

func (m *Module) SetupOutcome(ctx context.Context, s *ent.Scoped, identity SetupSubmission) (SetupOutcome, error) {
	row, err := findSubmission(ctx, s, identity)
	if ent.IsNotFound(err) {
		return SetupOutcome{State: SetupMissing}, nil
	}
	if err != nil {
		return SetupOutcome{}, err
	}
	return outcomeOf(row, m.now()), nil
}

func findSubmission(ctx context.Context, s *ent.Scoped, i SetupSubmission) (*ent.SendingSetupSubmission, error) {
	return s.SendingSetupSubmission().Query().Where(
		sendingsetupsubmission.CallerID(i.CallerID),
		sendingsetupsubmission.OperationEQ(i.Operation),
		sendingsetupsubmission.SubmissionKey(i.databaseKey()),
	).Only(ctx)
}

func outcomeOf(row *ent.SendingSetupSubmission, now time.Time) SetupOutcome {
	switch {
	case !now.Before(row.CreatedAt.Add(idempotencykeys.Lifetime)):
		// Keep the identity after expiry so an old ID cannot start a new submission.
		return SetupOutcome{State: SetupExpired}
	case row.SetupState == sendingsetupsubmission.SetupStateConnected:
		return SetupOutcome{State: SetupConnected, ConnectionID: row.ConnectionID, SenderID: row.SenderID}
	case row.SetupState == sendingsetupsubmission.SetupStateRejected && row.ConnectionID != nil:
		return SetupOutcome{State: SetupSenderRequired, ConnectionID: row.ConnectionID, Errors: row.SenderErrors}
	case row.SetupState == sendingsetupsubmission.SetupStateRemotePlanned:
		return SetupOutcome{State: SetupUnconfirmed, ConnectionID: row.ConnectionID}
	case row.Operation == sendingsetupsubmission.OperationAccount && row.SetupState == sendingsetupsubmission.SetupStateAccountSaved:
		return SetupOutcome{State: SetupSaved, ConnectionID: row.ConnectionID}
	case row.SetupState == sendingsetupsubmission.SetupStateRejected:
		return SetupOutcome{State: SetupRejected}
	case !now.Before(row.LeasedAt.Add(idempotencykeys.Lease)):
		return SetupOutcome{State: SetupRetryable, ConnectionID: row.ConnectionID}
	default:
		return SetupOutcome{State: SetupPending, ConnectionID: row.ConnectionID}
	}
}

type SetupAttempt struct {
	id               int64
	generation       int
	ConnectionID     *int64
	RemoteTarget     *int64
	RemoteHookDigest *string
	hookSeed         []byte
	repair           bool
}

func (a SetupAttempt) SubmissionID() int64 { return a.id }

func (a SetupAttempt) HookSeed() []byte { return a.hookSeed }

// pgtype implements the SQL scanner and valuer required by ent's UUID field.
func (i SetupSubmission) databaseKey() pgtype.UUID {
	return pgtype.UUID{Bytes: i.Key, Valid: true}
}

func (i SetupSubmission) fingerprintPurpose(workspaceID int64) string {
	return fmt.Sprintf("sending-setup:%d:%d:%s:%s", workspaceID, i.CallerID, i.Operation, i.Key)
}

func setupAttemptOf(row *ent.SendingSetupSubmission, seed []byte) SetupAttempt {
	return SetupAttempt{id: row.ID, generation: row.Generation, ConnectionID: row.ConnectionID, RemoteTarget: row.RemoteTarget, RemoteHookDigest: row.RemoteHookDigest, hookSeed: seed}
}

func (m *Module) openSetupFingerprint(s *ent.Scoped, row *ent.SendingSetupSubmission) ([]byte, error) {
	identity := SetupSubmission{CallerID: row.CallerID, Operation: row.Operation, Key: uuid.UUID(row.SubmissionKey.Bytes)}
	stored, err := m.cipher.OpenToken(row.SealedFingerprint, identity.fingerprintPurpose(s.WorkspaceID()))
	if err != nil {
		return nil, err
	}
	if len(stored) != 3*sha256.Size {
		return nil, secrets.ErrCiphertext
	}
	return stored, nil
}

func (m *Module) CreateAccountSetup(ctx context.Context, s *ent.Scoped, caller SetupCaller, input CreateInput) (SetupOutcome, error) {
	claim, err := m.ClaimSetup(ctx, s, SetupClaimInput{
		Submission: caller.Submission(sendingsetupsubmission.OperationAccount),
		Input:      input,
	})
	if err != nil || claim.Outcome.State != "" {
		return claim.Outcome, err
	}
	connectionID, err := m.SaveSetupAccount(ctx, s, claim.Attempt, input)
	if err != nil {
		return SetupOutcome{}, err
	}
	return SetupOutcome{State: SetupSaved, ConnectionID: &connectionID}, nil
}

// SaveSetupAccount checks authorization outside the transaction and records the Connection ID
// in the same transaction that creates the account.
func (m *Module) SaveSetupAccount(ctx context.Context, s *ent.Scoped, attempt SetupAttempt, input CreateInput) (int64, error) {
	prepared, err := m.prepareCreate(ctx, input)
	if errors.Is(err, errAuthorizationRejected) {
		if settleErr := m.finishSetup(ctx, s, attempt, nil); settleErr != nil {
			return 0, settleErr
		}
	}
	if err != nil {
		return 0, err
	}
	var connectionID int64
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		row, err := prepared.save(ctx, ts)
		if err != nil {
			return err
		}
		connectionID = row.ID
		return m.finishSetup(ctx, ts, attempt, &connectionID)
	})
	return connectionID, err
}

type SetupClaimInput struct {
	Submission   SetupSubmission
	ConnectionID *int64
	Input        any
	Sender       any
}

type SetupClaim struct {
	Attempt SetupAttempt
	Outcome SetupOutcome
}

// ClaimSetup never treats a forgotten reply as a new submission. Only a new identity or a
// successful lease takeover gives the caller permission to attempt a write.
func (m *Module) ClaimSetup(ctx context.Context, s *ent.Scoped, in SetupClaimInput) (SetupClaim, error) {
	identity := in.Submission
	digest, err := setupDigest(in.Input)
	if err != nil {
		return SetupClaim{}, err
	}
	senderDigest, err := setupDigest(in.Sender)
	if err != nil {
		return SetupClaim{}, err
	}
	now := m.now()
	// The encrypted fingerprint also carries a random seed for deriving the
	// Telegram callback identity. The callback key itself is never stored here.
	fingerprint := [3 * sha256.Size]byte{}
	copy(fingerprint[:sha256.Size], digest[:])
	copy(fingerprint[sha256.Size:2*sha256.Size], senderDigest[:])
	_, _ = rand.Read(fingerprint[2*sha256.Size:])
	sealed, err := m.cipher.SealToken(fingerprint[:], identity.fingerprintPurpose(s.WorkspaceID()))
	if err != nil {
		return SetupClaim{}, err
	}
	id, err := s.SendingSetupSubmission().Create().
		SetCallerID(identity.CallerID).SetOperation(identity.Operation).SetSubmissionKey(identity.databaseKey()).
		SetNillableConnectionID(in.ConnectionID).SetSetupState(sendingsetupsubmission.SetupStateClaimed).
		SetSealedFingerprint(sealed).SetGeneration(1).SetLeasedAt(now).SetCreatedAt(now).
		OnConflictColumns(sendingsetupsubmission.FieldWorkspaceID, sendingsetupsubmission.FieldCallerID,
			sendingsetupsubmission.FieldOperation, sendingsetupsubmission.FieldSubmissionKey).
		DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	if err != nil {
		return SetupClaim{}, err
	}
	if inserted {
		return SetupClaim{Attempt: SetupAttempt{id: id, generation: 1, ConnectionID: in.ConnectionID, hookSeed: fingerprint[2*sha256.Size:]}}, nil
	}
	row, err := findSubmission(ctx, s, identity)
	if err != nil {
		return SetupClaim{}, err
	}
	now = m.now()
	outcome := outcomeOf(row, now)
	if outcome.State == SetupExpired {
		return SetupClaim{Outcome: outcome}, nil
	}
	stored, err := m.openSetupFingerprint(s, row)
	if err != nil {
		return SetupClaim{}, err
	}
	if subtle.ConstantTimeCompare(stored[:sha256.Size], digest[:]) != 1 {
		return SetupClaim{}, errSetupReused
	}
	if outcome.State == SetupRejected {
		return SetupClaim{}, errAuthorizationRejected
	}
	if outcome.State == SetupPending || (outcome.State == SetupUnconfirmed && now.Before(row.LeasedAt.Add(idempotencykeys.Lease))) {
		return SetupClaim{}, errSetupInUse
	}
	if outcome.State != SetupRetryable && outcome.State != SetupUnconfirmed {
		return SetupClaim{Outcome: outcome}, nil
	}
	attempt := setupAttemptOf(row, stored[2*sha256.Size:])
	n, err := attempt.update(s, now).Where(sendingsetupsubmission.LeasedAtLTE(now.Add(-idempotencykeys.Lease))).
		AddGeneration(1).SetLeasedAt(now).Save(ctx)
	if err != nil {
		return SetupClaim{}, err
	}
	if n != 1 {
		return SetupClaim{}, errSetupInUse
	}
	attempt.generation++
	return SetupClaim{Attempt: attempt}, nil
}

func (a SetupAttempt) update(s *ent.Scoped, now time.Time) *ent.SendingSetupSubmissionScopedUpdate {
	return s.SendingSetupSubmission().Update().Where(a.owned(now)...)
}

func (a SetupAttempt) owned(now time.Time) []predicate.SendingSetupSubmission {
	owned := []predicate.SendingSetupSubmission{
		sendingsetupsubmission.ID(a.id), sendingsetupsubmission.Generation(a.generation),
		sendingsetupsubmission.SetupStateNotIn(sendingsetupsubmission.SetupStateConnected, sendingsetupsubmission.SetupStateRejected),
		sendingsetupsubmission.Or(sendingsetupsubmission.OperationNEQ(sendingsetupsubmission.OperationAccount), sendingsetupsubmission.ConnectionIDIsNil()),
	}
	if !a.repair {
		owned = append(owned, sendingsetupsubmission.CreatedAtGT(now.Add(-idempotencykeys.Lifetime)))
	}
	return owned
}

type FinishSenderSetupInput struct {
	SenderID *int64
	Errors   map[string][]string
}

// FinishSenderSetup commits with the new sender, or records a definite refusal.
func (m *Module) FinishSenderSetup(ctx context.Context, s *ent.Scoped, attempt SetupAttempt, in FinishSenderSetupInput) error {
	trigger := rejectSetup
	if in.SenderID != nil {
		trigger = connectSetupSender
	}
	return m.moveSetup(ctx, s, attempt, trigger, func(update *ent.SendingSetupSubmissionScopedUpdate) {
		update.SetNillableSenderID(in.SenderID).SetSenderErrors(in.Errors).ClearRemoteTarget().ClearRemoteHookDigest()
	})
}

type SetupRemoteIntent struct {
	Target     int64
	HookDigest string
}

// RecordSetupRemote persists only the claim identity and the digest of the intended hook.
// The caller commits it under the Provider resource lock before making the change.
func (m *Module) RecordSetupRemote(ctx context.Context, s *ent.Scoped, attempt SetupAttempt, intent SetupRemoteIntent) error {
	return m.moveSetup(ctx, s, attempt, planSetupRemote, func(update *ent.SendingSetupSubmissionScopedUpdate) {
		update.SetRemoteTarget(intent.Target).SetRemoteHookDigest(intent.HookDigest)
	})
}

// CheckSetupOwner prevents an attempt that lost its lease from applying a planned change.
func (m *Module) CheckSetupOwner(ctx context.Context, s *ent.Scoped, attempt SetupAttempt) error {
	owned, err := s.SendingSetupSubmission().Query().Where(attempt.owned(m.now())...).Exist(ctx)
	if err != nil {
		return err
	}
	if !owned {
		return errSetupInUse
	}
	return nil
}

func (m *Module) finishSetup(ctx context.Context, s *ent.Scoped, attempt SetupAttempt, connectionID *int64) error {
	trigger := saveSetupAccount
	if connectionID == nil {
		trigger = rejectSetup
	}
	return m.moveSetup(ctx, s, attempt, trigger, func(update *ent.SendingSetupSubmissionScopedUpdate) {
		update.SetNillableConnectionID(connectionID)
	})
}

func setupUpdated(n int, err error) error {
	if err != nil {
		return err
	}
	if n != 1 {
		return errSetupInUse
	}
	return nil
}

// SetupRepairPending reports whether this exact, scoped Provider account has a pending sender setup.
func (m *Module) SetupRepairPending(ctx context.Context, s *ent.Scoped, connectionID int64, provider providers.ID) (bool, error) {
	row, err := m.Get(ctx, s, connectionID)
	if err != nil || row.ProviderID != provider || row.Paused {
		return false, err
	}
	return hasRemoteSetup(ctx, s, connectionID)
}

func hasRemoteSetup(ctx context.Context, s *ent.Scoped, connectionID int64) (bool, error) {
	return s.SendingSetupSubmission().Query().Where(
		sendingsetupsubmission.ConnectionID(connectionID), sendingsetupsubmission.RemoteTargetNotNil(),
	).Exist(ctx)
}

type SetupRepairInput struct {
	ConnectionID int64
	Target       int64
	Sender       any
}

// ClaimSetupRepair transfers an unresolved attempt for this exact Connection to
// an explicit repair inside the same transaction and Provider resource lock as sender creation.
func (m *Module) ClaimSetupRepair(ctx context.Context, s *ent.Scoped, in SetupRepairInput) (SetupAttempt, error) {
	row, err := s.SendingSetupSubmission().Query().Where(
		sendingsetupsubmission.ConnectionID(in.ConnectionID), sendingsetupsubmission.RemoteTarget(in.Target),
	).Only(ctx)
	if err != nil {
		return SetupAttempt{}, db.NotFoundAs(err, ErrNotFound)
	}
	fingerprint, err := m.openSetupFingerprint(s, row)
	if err != nil {
		return SetupAttempt{}, err
	}
	digest, err := setupDigest(in.Sender)
	if err != nil {
		return SetupAttempt{}, err
	}
	if subtle.ConstantTimeCompare(fingerprint[sha256.Size:2*sha256.Size], digest[:]) != 1 {
		return SetupAttempt{}, errSetupRepairMismatch
	}
	attempt := setupAttemptOf(row, fingerprint[2*sha256.Size:])
	attempt.repair = true
	n, err := attempt.update(s, m.now()).AddGeneration(1).SetLeasedAt(m.now()).Save(ctx)
	if err := setupUpdated(n, err); err != nil {
		return SetupAttempt{}, err
	}
	attempt.generation++
	return attempt, nil
}

var errSetupRepairMismatch = validation.RefuseField(fieldname.Config, "sender repair settings differ from the original submission", i18n.ErrorsSenderSetupRepairMismatch)

func setupDigest(input any) ([sha256.Size]byte, error) {
	encoded, err := json.Marshal(input)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(encoded), nil
}

var (
	errSetupReused = validation.Unprocessable("sender setup submission was used for different input", i18n.ErrorsIdempotencyKeyReused).
			Coded(validation.CodeIdempotencyKeyReused)
	errSetupInUse = validation.Conflict("sender setup submission is in progress", i18n.ErrorsIdempotencyKeyInUse).
			Coded(validation.CodeIdempotencyKeyInUse)
)
