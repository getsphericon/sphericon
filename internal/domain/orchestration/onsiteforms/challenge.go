package onsiteforms

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go/v2"

	"github.com/getsphericon/sphericon/ent"
)

// The work of a proof: the solver hashes each counter from zero up to the one the challenge was made
// from, drawn below formProofMax. SHA-256 once per counter keeps a submit quick on a visitor's phone;
// it slows a bot, and the collect limits do the rest (ADR 0088).
const (
	formProofAlgorithm = "SHA-256"
	formProofCost      = 1
	formProofMax       = 20_000
)

var ErrProof = errors.New("onsiteforms: invalid proof for this filling")

type Filling struct {
	ID, Version int64
	FillingID   string
}

func (f Filling) valid() bool {
	return f.ID > 0 && f.Version > 0 && len(f.FillingID) >= 16 && len(f.FillingID) <= 64
}

// proofBinding scopes a challenge to one Workspace, Form version and filling. The Event receipt
// consumes that filling without a separate table of challenges.
func (f Filling) proofBinding(secret string, workspaceID int64) string {
	return "sphericon/form/v1:" + strconv.FormatInt(workspaceID, 10) + ":" +
		strconv.FormatInt(f.ID, 10) + ":" + strconv.FormatInt(f.Version, 10) + ":" + f.FillingID + ":" + secret
}

// SignedChallenge is the proof-of-work of one filling: ALTCHA's parameters with the times a Form's
// proof is judged by, and the signature over all of them.
type SignedChallenge struct {
	Algorithm, Nonce, Salt, KeyPrefix string
	Cost, KeyLength                   int
	// Unix milliseconds. The server keeps no state for the minimum fill time and the expiry.
	IssuedAt, ExpiresAt int64
	Signature           string
}

// Challenge is a filling's challenge as it is issued, and how long it lives.
type Challenge struct {
	SignedChallenge

	ExpiresIn int64 // seconds
}

// Proof is a solved challenge: what was issued, and the solver's answer.
type Proof struct {
	SignedChallenge

	Counter    int
	DerivedKey string
}

// proofTimes is the signed data of a challenge. The library has an expiry of its own, but reads the
// process clock for it, and a Form's proof expires by the Instance's.
func proofTimes(issuedAt, expiresAt int64) map[string]any {
	return map[string]any{"issuedAt": issuedAt, "expiresAt": expiresAt}
}

// altcha is the challenge as the library signed it.
func (c SignedChallenge) altcha() altcha.Challenge {
	return altcha.Challenge{
		Parameters: altcha.ChallengeParameters{
			Algorithm: c.Algorithm, Nonce: c.Nonce, Salt: c.Salt, KeyPrefix: c.KeyPrefix,
			Cost: c.Cost, KeyLength: c.KeyLength, Data: proofTimes(c.IssuedAt, c.ExpiresAt),
		},
		Signature: c.Signature,
	}
}

func (m *Submissions) Challenge(_ context.Context, s *ent.Scoped, f Filling) (Challenge, error) {
	f.FillingID = strings.TrimSpace(f.FillingID)
	if !f.valid() {
		return Challenge{}, ErrProof
	}
	counter, err := rand.Int(rand.Reader, big.NewInt(formProofMax))
	if err != nil {
		return Challenge{}, fmt.Errorf("onsiteforms: draw the proof's counter: %w", err)
	}
	now := m.now()
	// The challenge is asked for when the form is shown, so it lives as long as a filling may take.
	issuedAt, expiresAt := now.UnixMilli(), now.Add(completionWindow).UnixMilli()
	signed, err := altcha.CreateChallenge(altcha.CreateChallengeOptions{
		Algorithm: formProofAlgorithm, Cost: formProofCost, DeriveKey: altcha.DeriveKeySHA(),
		Counter: new(int(counter.Int64())), Data: proofTimes(issuedAt, expiresAt),
		HMACSignatureSecret: f.proofBinding(m.proofSecret, s.WorkspaceID()),
	})
	if err != nil {
		return Challenge{}, fmt.Errorf("onsiteforms: sign the challenge: %w", err)
	}
	p := signed.Parameters
	return Challenge{
		SignedChallenge: SignedChallenge{
			Algorithm: p.Algorithm, Nonce: p.Nonce, Salt: p.Salt, KeyPrefix: p.KeyPrefix,
			Cost: p.Cost, KeyLength: p.KeyLength, IssuedAt: issuedAt, ExpiresAt: expiresAt,
			Signature: signed.Signature,
		},
		ExpiresIn: int64(completionWindow / time.Second),
	}, nil
}

// verifyProof reports whether the proof holds for the filling, and when its challenge was issued.
func (m *Submissions) verifyProof(s *ent.Scoped, f Filling, proof Proof) (time.Time, bool) {
	if !f.valid() || !m.now().Before(time.UnixMilli(proof.ExpiresAt)) {
		return time.Time{}, false
	}
	// The signature covers the parameters and the times, and is checked before any hashing.
	result, err := altcha.VerifySolution(altcha.VerifySolutionOptions{
		Challenge: proof.altcha(), Solution: altcha.Solution{Counter: proof.Counter, DerivedKey: proof.DerivedKey},
		DeriveKey: altcha.DeriveKeySHA(), HMACSignatureSecret: f.proofBinding(m.proofSecret, s.WorkspaceID()),
	})
	return time.UnixMilli(proof.IssuedAt), err == nil && result.Verified
}
