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
	// issuedParam is the salt parameter with the challenge's issue time in Unix milliseconds. The
	// salt is signed, so the server keeps no state for the minimum fill time.
	issuedParam = "issued"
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

// Challenge is the signed proof-of-work of one filling and how long it lives.
type Challenge struct {
	Signed    altcha.Challenge
	ExpiresIn int64 // seconds
}

func (m *Submissions) Challenge(_ context.Context, s *ent.Scoped, f Filling) (Challenge, error) {
	f.FillingID = strings.TrimSpace(f.FillingID)
	if !f.valid() {
		return Challenge{}, ErrProof
	}
	now := m.now()
	// The challenge is asked for when the form is shown, so it lives as long as a filling may take.
	expires := now.Add(completionWindow)
	signed, err := altcha.CreateChallenge(altcha.ChallengeOptions{
		Algorithm: altcha.SHA256, MaxNumber: formProofMax, Expires: &expires,
		HMACKey: f.proofBinding(m.proofSecret, s.WorkspaceID()),
		Params:  url.Values{issuedParam: {strconv.FormatInt(now.UnixMilli(), 10)}},
	})
	return Challenge{Signed: signed, ExpiresIn: int64(completionWindow / time.Second)}, err
}

// verifyProof reports whether the proof holds for the filling, and when its challenge was issued.
func (m *Submissions) verifyProof(s *ent.Scoped, f Filling, proof altcha.Payload) (time.Time, bool) {
	if !f.valid() || proof.Algorithm != string(altcha.SHA256) || proof.Number < 0 || proof.Number > formProofMax {
		return time.Time{}, false
	}
	_, query, hasQuery := strings.Cut(proof.Salt, "?")
	params, err := url.ParseQuery(query)
	if !hasQuery || err != nil {
		return time.Time{}, false
	}
	expires, err := strconv.ParseInt(params.Get("expires"), 10, 64)
	if err != nil || !m.now().Before(time.Unix(expires, 0)) {
		return time.Time{}, false
	}
	issued, err := strconv.ParseInt(params.Get(issuedParam), 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	// Use the Instance clock for expiry. ALTCHA checks the signed challenge in constant time.
	valid, err := altcha.VerifySolutionSafe(proof, f.proofBinding(m.proofSecret, s.WorkspaceID()), false)
	return time.UnixMilli(issued), err == nil && valid
}
