package events

// Register adds every event type to r: each bus name with the constructor of its concrete type, all
// variants ours and finite (no catch-all). internal/app's EventRegistry is the one caller that
// builds the registry the composition root and the test harness share (ADR 0263); a context's
// types move to a <context>events package with a Register of its own that the app function calls.
func Register(r *Registry) {
	r.Register(NameWorkspaceCreated, func() DomainEvent { return &WorkspaceCreated{} })
	r.Register(NameCollected, func() DomainEvent { return &CollectedEvent{} })
	r.Register(NameAttentionOpened, func() DomainEvent { return &AttentionChange{} })
	r.Register(NameAttentionResolved, func() DomainEvent { return &AttentionChange{} })
	r.Register(NameAuditEntry, func() DomainEvent { return &AuditEntry{} })

	r.Register(NameWebhookEndpointDisabled, func() DomainEvent { return &WebhookEndpointDisabled{} })
	r.Register(NameNotifyQueued, func() DomainEvent { return &NotifyQueued{} })
}
