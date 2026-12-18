from enum import Enum

class WebhookOperationalAction(str, Enum):
    AuditEntry = "audit.entry",
    Needs_attentionOpened = "needs_attention.opened",
    Needs_attentionResolved = "needs_attention.resolved",

