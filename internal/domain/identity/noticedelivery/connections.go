package noticedelivery

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// stopCopy words one reason a Connection stopped: what happened and what to do about it.
type stopCopy struct{ reason, action i18n.ID }

// stopCopyOf words reason; false for one that does not stop a whole Connection, whose Notice has no
// wording.
func stopCopyOf(reason holdreason.Reason) (stopCopy, bool) {
	switch reason {
	case holdreason.ProviderStopped:
		return stopCopy{i18n.EmailConnectionStoppedReasonProviderStopped, i18n.EmailConnectionStoppedActionProviderStopped}, true
	case holdreason.ProviderRefused:
		return stopCopy{i18n.EmailConnectionStoppedReasonProviderRefused, i18n.EmailConnectionStoppedActionProviderRefused}, true
	case holdreason.SettingsUnusable:
		return stopCopy{i18n.EmailConnectionStoppedReasonSettingsUnusable, i18n.EmailConnectionStoppedActionSettingsUnusable}, true
	case holdreason.WorkspaceSuspended, holdreason.WorkspacePendingDeletion, holdreason.StaffHold, holdreason.NoIntegration,
		holdreason.NoConnection, holdreason.UnverifiedDomain, holdreason.TemplateUnavailable, holdreason.HighBounces,
		holdreason.ContentRefused:
		return stopCopy{}, false
	}
	return stopCopy{}, false
}

// connectionStopped tells the Owners that sending through a Connection, or through one of its
// Integrations, stopped, why and what to do (ADR 0327). A Connection nothing sends through has
// stopped no sending: it needs attention.
func (u *Module) connectionStopped(ctx context.Context, e *sendingevents.ConnectionSendingStopped) ([]Notice, error) {
	now, err := u.readConnection(ctx, e.WorkspaceID, e)
	if err != nil || now == nil {
		return nil, err
	}
	data := map[string]any{"Integration": e.IntegrationName, "Connection": e.ConnectionName}
	if e.IntegrationID != 0 {
		data["Action"] = i18n.T(i18n.EmailConnectionStoppedActionSenderRefused, data)
		return u.ofConnection(ctx, e.Connection, now, i18n.EmailConnectionStoppedSenderSubject, i18n.EmailConnectionStoppedSenderBody, data)
	}
	words, worded := stopCopyOf(e.Reason)
	if !worded {
		return nil, fmt.Errorf("notice: no wording for a Connection stopped for %q", e.Reason)
	}
	subject, body := i18n.EmailConnectionStoppedSubject, i18n.EmailConnectionStoppedBody
	if now.SendsNothing {
		subject, body = i18n.EmailConnectionStoppedIdleSubject, i18n.EmailConnectionStoppedIdleBody
		if e.Reason == holdreason.SettingsUnusable {
			words.reason = i18n.EmailConnectionStoppedReasonSettingsUnusableIdle
		}
	}
	// What asks for credentials is the operator's to do where the Workspace cannot save them.
	if e.AuthorizationLocked && e.Reason != holdreason.ProviderStopped {
		words.action = i18n.EmailConnectionStoppedActionManaged
	}
	data["Reason"], data["Action"] = i18n.T(words.reason, data), i18n.T(words.action, data)
	return u.ofConnection(ctx, e.Connection, now, subject, body, data)
}

// connectionOnProbation tells the Owners that a provider put a Connection's account on probation,
// while its mail still goes.
func (u *Module) connectionOnProbation(ctx context.Context, e *sendingevents.ConnectionProbationStarted) ([]Notice, error) {
	now, err := u.readConnection(ctx, e.WorkspaceID, e)
	if err != nil || now == nil {
		return nil, err
	}
	return u.ofConnection(ctx, e.Connection, now, i18n.EmailConnectionProbationSubject, i18n.EmailConnectionProbationBody, map[string]any{})
}

// connectionResumed tells the Owners that sending through a Connection resumed without them.
func (u *Module) connectionResumed(ctx context.Context, e *sendingevents.ConnectionSendingResumed) ([]Notice, error) {
	now, err := u.readConnection(ctx, e.WorkspaceID, e)
	if err != nil || now == nil {
		return nil, err
	}
	subject, body := i18n.EmailConnectionResumedSubject, i18n.EmailConnectionResumedBody
	if now.SendsNothing {
		subject, body = i18n.EmailConnectionResumedIdleSubject, i18n.EmailConnectionResumedIdleBody
	}
	return u.ofConnection(ctx, e.Connection, now, subject, body, map[string]any{"Probation": e.Probation})
}

// connectionSilent tells the Owners that a provider has not answered a Connection's account for an
// hour.
func (u *Module) connectionSilent(ctx context.Context, e *sendingevents.ConnectionProviderSilent) ([]Notice, error) {
	now, err := u.readConnection(ctx, e.WorkspaceID, e)
	if err != nil || now == nil {
		return nil, err
	}
	return u.ofConnection(ctx, e.Connection, now, i18n.EmailConnectionSilentSubject, i18n.EmailConnectionSilentBody, map[string]any{})
}

// connectionAnswered tells the Owners who were told of a silence that the provider answers again.
func (u *Module) connectionAnswered(ctx context.Context, e *sendingevents.ConnectionProviderAnswered) ([]Notice, error) {
	now, err := u.readConnection(ctx, e.WorkspaceID, e)
	if err != nil || now == nil {
		return nil, err
	}
	return u.ofConnection(ctx, e.Connection, now, i18n.EmailConnectionAnsweredSubject, i18n.EmailConnectionAnsweredBody,
		map[string]any{"Sends": !now.SendsNothing && !now.Held})
}

// toldOf is the Workspace of a change whose end is told to those told of it, told false for any
// other event.
func toldOf(ev events.DomainEvent) (workspaceID int64, told bool) {
	switch e := ev.(type) {
	case *sendingevents.ConnectionSendingStopped:
		return e.WorkspaceID, true
	case *sendingevents.ConnectionProviderSilent:
		return e.WorkspaceID, true
	default:
		return 0, false
	}
}

// ofConnection is the Notice of a change of a Connection's sending, to the Owners, with a link to the
// Connection's page.
func (u *Module) ofConnection(ctx context.Context, c sendingevents.Connection, now *ConnectionNow, subject, body i18n.ID, data map[string]any) ([]Notice, error) {
	ws, err := u.workspace(ctx, c.WorkspaceID)
	if err != nil {
		return nil, err
	}
	data[workspaceKey], data["Connection"] = ws.Name, c.ConnectionName
	data["Link"] = now.Page.On(u.cfg.AppURL)
	return u.toOwners(ctx, ws.ID, subject, body, data)
}

// readConnection reads the Connection of ev in the Workspace as it is now, nil when the change is
// not to be told: one undone before its Notice is issued is not.
func (u *Module) readConnection(ctx context.Context, workspaceID int64, ev events.DomainEvent) (*ConnectionNow, error) {
	now, err := u.connections.Tell(ctx, scoped.New(u.client, workspaceID), ev)
	if err != nil {
		return nil, fmt.Errorf("notice: read what %q says of a connection: %w", ev.EventName(), err)
	}
	return now, nil
}
