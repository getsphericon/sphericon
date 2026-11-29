package workspace

const (
	ReadsOf_HasAuditEntries          = "AuditEntry"
	ReadsOf_HasAuditEntriesWith      = "AuditEntry"
	ReadsOf_ByAuditEntriesCount      = "AuditEntry"
	ReadsOf_ByAuditEntries           = "AuditEntry"
	ReadsOf_ByDefaultAuditEntryField = "AuditEntry"
)

func HasAuditEntries()          {}
func HasAuditEntriesWith()      {}
func ByAuditEntriesCount()      {}
func ByAuditEntries()           {}
func HasDefaultAuditEntry()     {}
func ByDefaultAuditEntryField() {}
