package workspaces

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// ConsentAsked is whether the Instance asks a Workspace for a Consent statement before its
// marketing email is armed (ADR 0268): the saas Mode does, a self-hosted Instance never. The
// container decides it once, from the Mode, and hands this one value to every module that decides
// whether the statement is required.
type ConsentAsked bool

// HasConsentStatement reports whether a person has stated for ws that the people it mails agreed to
// receive its marketing (ADR 0268).
func HasConsentStatement(ws *ent.Workspace) bool {
	return ws.ConsentStatedAt != nil
}

// Required is the one rule of whether ws must state its list consented before marketing email is
// armed (ADR 0268): the Instance asks for it, the Workspace does not require confirmed opt-in (every
// recipient then holds a Confirmation) and has no statement. Every caller that arms marketing email,
// shows the gap or reports it asks this, never the parts.
func (a ConsentAsked) Required(ws *ent.Workspace) bool {
	return !ws.RequireConfirmedOptIn && a.RequiredWithoutConfirmedOptIn(ws)
}

// RequiredWithoutConfirmedOptIn is Required as it would read with confirmed opt-in off: whether
// turning the policy off makes the statement required (ADR 0268), so the same request asks for it.
func (a ConsentAsked) RequiredWithoutConfirmedOptIn(ws *ent.Workspace) bool {
	return bool(a) && !HasConsentStatement(ws)
}

// StateConsent records that userID stated, for the scoped Workspace, that the people it mails agreed
// to receive its marketing (ADR 0268), and returns the Workspace as it reads now. It is stated once
// and never withdrawn: a Workspace that has a statement keeps its first moment and User, and
// stating again writes nothing and records no Audit entry. The write is conditioned on no statement,
// so of two made at once the second changes nothing. It records no Confirmation and changes no
// Contact. The first statement is the Workspace's `workspace.update` Audit entry.
func (m *Module) StateConsent(ctx context.Context, s *ent.Scoped, userID int64) (*ent.Workspace, error) {
	now := m.now()
	var after *ent.Workspace
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		var err error
		after, err = s.UpdateWorkspace().
			Where(workspace.ConsentStatedAtIsNil()).
			SetConsentStatedAt(now).SetConsentStatedBy(userID).
			Save(ctx)
		if ent.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	})
	switch {
	case errors.Is(err, lifecycle.ErrInvalidTransition):
		return s.Workspace(ctx) // already stated: the first record stands
	case err != nil:
		return nil, err
	}
	return after, nil
}
