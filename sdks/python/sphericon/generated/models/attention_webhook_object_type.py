from enum import Enum

class AttentionWebhookObjectType(str, Enum):
    SendingDomain = "sendingDomain",
    SendingDomainEnvelope = "sendingDomainEnvelope",
    Integration = "integration",
    Connection = "connection",
    Broadcast = "broadcast",
    Automation = "automation",
    WebhookEndpoint = "webhookEndpoint",
    EventSource = "eventSource",
    Workspace = "workspace",

