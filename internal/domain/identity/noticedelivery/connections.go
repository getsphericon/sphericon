package noticedelivery

import (
	"context"
	"fmt"
	"strconv"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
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

// senderStopCopy is the wording of a refusal of one Integration alone (ADR 0403).
var senderStopCopy = stopCopy{i18n.EmailConnectionStoppedReasonSenderRefused, i18n.EmailConnectionStoppedActionSenderRefused}

// connectionChanged tells the Owners what ev, a change of a Connection's sending, says.
func (u *Module) connectionChanged(ctx context.Context, ev events.DomainEvent) ([]Notice, error) {
	switch e := ev.(type) {
	case *sendingevents.ConnectionSendingStopped:
		return u.connectionStopped(ctx, e)
	case *sendingevents.ConnectionProbationStarted:
		return u.connectionOnProbation(ctx, e)
	case *sendingevents.ConnectionSendingResumed:
		return u.connectionResumed(ctx, e)
	default:
		return nil, fmt.Errorf("notice: %q is no change of a Connection's sending", ev.EventName())
	}
}

// connectionStopped tells the Owners that sending through a Connection, or through one of its
// Integrations, stopped, why and what to do (ADR 0327).
func (u *Module) connectionStopped(ctx context.Context, e *sendingevents.ConnectionSendingStopped) ([]Notice, error) {
	if stands, err := u.stands(ctx, e.WorkspaceID, e); err != nil || !stands {
		return nil, err
	}
	subject := i18n.EmailConnectionStoppedSubject
	words, worded := stopCopyOf(e.Reason)
	if e.IntegrationID != 0 {
		subject, words, worded = i18n.EmailConnectionStoppedSenderSubject, senderStopCopy, true
	}
	if !worded {
		return nil, fmt.Errorf("notice: no wording for a Connection stopped for %q", e.Reason)
	}
	data := map[string]any{"Integration": e.IntegrationName, "Connection": e.ConnectionName}
	data["Reason"], data["Action"] = i18n.T(words.reason, data), i18n.T(words.action, data)
	return u.ofConnection(ctx, e.Connection, subject, i18n.EmailConnectionStoppedBody, data)
}

// connectionOnProbation tells the Owners that a provider put a Connection's account on probation,
// while its mail still goes.
func (u *Module) connectionOnProbation(ctx context.Context, e *sendingevents.ConnectionProbationStarted) ([]Notice, error) {
	if stands, err := u.stands(ctx, e.WorkspaceID, e); err != nil || !stands {
		return nil, err
	}
	return u.ofConnection(ctx, e.Connection, i18n.EmailConnectionProbationSubject, i18n.EmailConnectionProbationBody, map[string]any{})
}

// connectionResumed tells the Owners that sending through a Connection resumed without them.
func (u *Module) connectionResumed(ctx context.Context, e *sendingevents.ConnectionSendingResumed) ([]Notice, error) {
	if stands, err := u.stands(ctx, e.WorkspaceID, e); err != nil || !stands {
		return nil, err
	}
	return u.ofConnection(ctx, e.Connection, i18n.EmailConnectionResumedSubject, i18n.EmailConnectionResumedBody,
		map[string]any{"Probation": e.Probation})
}

// ofConnection is the Notice of a change of a Connection's sending, to the Owners, with a link to the
// Connection's page.
func (u *Module) ofConnection(ctx context.Context, c sendingevents.Connection, subject, body i18n.ID, data map[string]any) ([]Notice, error) {
	ws, err := u.workspace(ctx, c.WorkspaceID)
	if err != nil {
		return nil, err
	}
	data[workspaceKey], data["Connection"] = ws.Name, c.ConnectionName
	data["Link"] = pagelinks.WorkspacesWorkspaceIdSettingsSendingProvidersProviderIdAccountsAccountId(
		strconv.FormatInt(ws.ID, 10), string(c.ProviderID), strconv.FormatInt(c.ConnectionID, 10)).On(u.cfg.AppURL)
	return u.toOwners(ctx, ws.ID, subject, body, data)
}

// stands reports whether what ev says of a Connection of the Workspace still holds, read now: a
// change undone before its Notice is issued is not told.
func (u *Module) stands(ctx context.Context, workspaceID int64, ev events.DomainEvent) (bool, error) {
	stands, err := u.connections.Stands(ctx, u.client.Scoped(workspaceID), ev)
	if err != nil {
		return false, fmt.Errorf("notice: read what %q says of a connection: %w", ev.EventName(), err)
	}
	return stands, nil
}
