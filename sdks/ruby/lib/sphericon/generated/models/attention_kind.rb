# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a Needs attention item is about
      AttentionKind = {
        SendingDomainVerificationLost: "sendingDomainVerificationLost",
        SendingDomainEnvelopeBroken: "sendingDomainEnvelopeBroken",
        ConnectionProviderStopped: "connectionProviderStopped",
        ConnectionProviderRefused: "connectionProviderRefused",
        ConnectionSettingsUnusable: "connectionSettingsUnusable",
        ConnectionImportStreamNotOffered: "connectionImportStreamNotOffered",
        ConnectionTopicNotOffered: "connectionTopicNotOffered",
        BroadcastHeld: "broadcastHeld",
        AutomationCannotSend: "automationCannotSend",
        DeliverabilityWarning: "deliverabilityWarning",
        SendCapSpent: "sendCapSpent",
        ProviderLimitSpent: "providerLimitSpent",
        ScheduledBroadcastOverSendCap: "scheduledBroadcastOverSendCap",
        ConnectionProviderProbation: "connectionProviderProbation",
        ConnectionProviderSandbox: "connectionProviderSandbox",
        EnrollmentsFailed: "enrollmentsFailed",
        BroadcastFailed: "broadcastFailed",
        WebhookDisabled: "webhookDisabled",
        SendingDomainNotBulkReady: "sendingDomainNotBulkReady",
        IntegrationNoInboundAdapter: "integrationNoInboundAdapter",
        IntegrationSilentIngestHook: "integrationSilentIngestHook",
        PostalAddressMissing: "postalAddressMissing",
        ConsentStatementMissing: "consentStatementMissing",
        NotifyCapReached: "notifyCapReached",
        MailboxProviderRejectsSendingDomain: "mailboxProviderRejectsSendingDomain",
        EventSourceQuiet: "eventSourceQuiet",
        AutomationTriggerQuiet: "automationTriggerQuiet"
      }.freeze
    end
  end
end
