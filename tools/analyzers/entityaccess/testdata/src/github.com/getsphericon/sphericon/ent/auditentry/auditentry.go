package auditentry

const Table = "audit_entries"

func IDIn(...int64) bool { return true }

type ActorKind string

func (ActorKind) Values() []string { return []string{"person"} }

type OrderOption func()
