from enum import Enum

class AttentionKind(str, Enum):
    SendingDomainVerificationLost = "sendingDomainVerificationLost",
    SendingDomainEnvelopeBroken = "sendingDomainEnvelopeBroken",
    IntegrationProviderStopped = "integrationProviderStopped",
    IntegrationProviderRefused = "integrationProviderRefused",
    BroadcastHeld = "broadcastHeld",
    AutomationCannotSend = "automationCannotSend",
    DeliverabilityWarning = "deliverabilityWarning",
    SendCapSpent = "sendCapSpent",
    ProviderLimitSpent = "providerLimitSpent",
    ScheduledBroadcastOverSendCap = "scheduledBroadcastOverSendCap",
    IntegrationProviderProbation = "integrationProviderProbation",
    IntegrationProviderSandbox = "integrationProviderSandbox",
    EnrollmentsFailed = "enrollmentsFailed",
    BroadcastFailed = "broadcastFailed",
    WebhookDisabled = "webhookDisabled",
    SendingDomainNotBulkReady = "sendingDomainNotBulkReady",
    IntegrationNoInboundAdapter = "integrationNoInboundAdapter",
    PostalAddressMissing = "postalAddressMissing",
    NotifyCapReached = "notifyCapReached",
    MailboxProviderRejectsSendingDomain = "mailboxProviderRejectsSendingDomain",

