package onsiteforms

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go"

	"github.com/getsphericon/sphericon/ent"
)

const (
	formProofMax = 20_000
	formProofTTL = 5 * time.Minute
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

func (m *Submissions) Challenge(_ context.Context, s *ent.Scoped, f Filling) (altcha.Challenge, error) {
	f.FillingID = strings.TrimSpace(f.FillingID)
	if !f.valid() {
		return altcha.Challenge{}, ErrProof
	}
	expires := m.now().Add(formProofTTL)
	return altcha.CreateChallenge(altcha.ChallengeOptions{
		Algorithm: altcha.SHA256, MaxNumber: formProofMax, Expires: &expires,
		HMACKey: f.proofBinding(m.proofSecret, s.WorkspaceID()),
	})
}

func (m *Submissions) verifyProof(s *ent.Scoped, f Filling, proof altcha.Payload) bool {
	if !f.valid() || proof.Algorithm != string(altcha.SHA256) || proof.Number < 0 || proof.Number > formProofMax {
		return false
	}
	_, query, hasQuery := strings.Cut(proof.Salt, "?")
	params, err := url.ParseQuery(query)
	if !hasQuery || err != nil {
		return false
	}
	expires, err := strconv.ParseInt(params.Get("expires"), 10, 64)
	if err != nil || !m.now().Before(time.Unix(expires, 0)) {
		return false
	}
	// Use the Instance clock for expiry. ALTCHA checks the signed challenge in constant time.
	valid, err := altcha.VerifySolutionSafe(proof, f.proofBinding(m.proofSecret, s.WorkspaceID()), false)
	return err == nil && valid
}
