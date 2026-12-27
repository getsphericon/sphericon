package connections

import (
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ReceivesNotificationReferences reports whether the direct receiver declares account-bound reads.
func (m *Module) ReceivesNotificationReferences(ctx context.Context, provider providers.ID) (bool, error) {
	reception, err := m.catalog.DirectReception(ctx, provider)
	return reception.GetNotificationReferences(), err
}

// ResolveNotification opens the Connection's access for an already-verified reference.
func (m *Module) ResolveNotification(ctx context.Context, s *ent.Scoped, id int64, ref *v1.NotificationReference) (*v1.ResolveNotificationResponse, error) {
	binding, err := m.GetAccountBinding(ctx, s, id, false)
	if errors.Is(err, errOAuthRequired) {
		return &v1.ResolveNotificationResponse{Result: &v1.ResolveNotificationResponse_Ignored{
			Ignored: v1.NotificationIgnoreReason_NOTIFICATION_IGNORE_REASON_ACCESS_DENIED,
		}}, nil
	}
	if err != nil {
		return nil, err
	}
	resolver, ok := m.executor.(providerexec.NotificationResolver)
	if !ok || binding.accountFree || !binding.definition.GetReceiveEvents().GetNotificationReferences() {
		return nil, ErrVerificationUnavailable
	}
	reply, err := resolver.ResolveNotification(ctx, &v1.ResolveNotificationRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, Reference: ref,
	})
	if issue := reply.GetIssue(); err == nil && issue.GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		// A throttled read is put off instead of being counted as a failed one.
		return nil, providerexecutor.Throttle(issue, ErrVerificationUnavailable)
	}
	return reply, err
}
