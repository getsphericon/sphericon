package events

// Register adds every event type to r: each bus name with the constructor of its concrete type, all
// variants ours and finite (no catch-all). The bus names no event type but these two (ADR 0263): a
// context's types live in its <context>events package, whose Register internal/app's EventRegistry
// calls.
func Register(r *Registry) {
	r.Register(NameCollected, func() DomainEvent { return &CollectedEvent{} })
	r.Register(NameAuditEntry, func() DomainEvent { return &AuditEntry{} })
}
