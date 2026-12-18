package orchestrationevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Register adds the orchestration context's event types to r, each name with the constructor of
// its concrete type (internal/app's EventRegistry calls it, ADR 0263).
func Register(r *events.Registry) {
	r.Register(systemevent.OnsiteFormShown, func() events.DomainEvent { return &OnsiteFormObserved{Action: systemevent.OnsiteFormShown} })
	r.Register(systemevent.OnsiteFormClosed, func() events.DomainEvent { return &OnsiteFormObserved{Action: systemevent.OnsiteFormClosed} })
	r.Register(systemevent.OnsiteFormClicked, func() events.DomainEvent { return &OnsiteFormObserved{Action: systemevent.OnsiteFormClicked} })
	r.Register(systemevent.OnsiteFormSubmitted, func() events.DomainEvent { return &OnsiteFormSubmitted{} })
	r.Register(NameAutomationCreated, func() events.DomainEvent { return &AutomationCreated{} })
	r.Register(NameAutomationPublished, func() events.DomainEvent { return &AutomationPublished{} })
	r.Register(NameBroadcastCreated, func() events.DomainEvent { return &BroadcastCreated{} })
	r.Register(NameBroadcastSendingStarted, func() events.DomainEvent { return &BroadcastSendingStarted{} })
	r.Register(systemevent.AutomationEnrolled, func() events.DomainEvent { return &EnrollmentChange{} })
	r.Register(systemevent.AutomationCompleted, func() events.DomainEvent { return &EnrollmentChange{} })
	r.Register(systemevent.AutomationGoalReached, func() events.DomainEvent { return &EnrollmentChange{} })
	r.Register(systemevent.AutomationFailed, func() events.DomainEvent { return &EnrollmentChange{} })
	r.Register(systemevent.AutomationExited, func() events.DomainEvent { return &EnrollmentChange{} })
	r.Register(NameWebhookEndpointDisabled, func() events.DomainEvent { return &WebhookEndpointDisabled{} })
	r.Register(NameNotifyQueued, func() events.DomainEvent { return &NotifyQueued{} })
	r.Register(NameAttentionOpened, func() events.DomainEvent { return &AttentionChange{} })
	r.Register(NameAttentionResolved, func() events.DomainEvent { return &AttentionChange{} })
}
