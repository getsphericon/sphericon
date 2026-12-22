<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class AttentionKind extends Enum {
    public const SENDING_DOMAIN_VERIFICATION_LOST = "sendingDomainVerificationLost";
    public const SENDING_DOMAIN_ENVELOPE_BROKEN = "sendingDomainEnvelopeBroken";
    public const CONNECTION_PROVIDER_STOPPED = "connectionProviderStopped";
    public const CONNECTION_PROVIDER_REFUSED = "connectionProviderRefused";
    public const CONNECTION_SETTINGS_UNUSABLE = "connectionSettingsUnusable";
    public const CONNECTION_IMPORT_STREAM_NOT_OFFERED = "connectionImportStreamNotOffered";
    public const CONNECTION_TOPIC_NOT_OFFERED = "connectionTopicNotOffered";
    public const BROADCAST_HELD = "broadcastHeld";
    public const AUTOMATION_CANNOT_SEND = "automationCannotSend";
    public const DELIVERABILITY_WARNING = "deliverabilityWarning";
    public const SEND_CAP_SPENT = "sendCapSpent";
    public const PROVIDER_LIMIT_SPENT = "providerLimitSpent";
    public const SCHEDULED_BROADCAST_OVER_SEND_CAP = "scheduledBroadcastOverSendCap";
    public const CONNECTION_PROVIDER_PROBATION = "connectionProviderProbation";
    public const CONNECTION_PROVIDER_SANDBOX = "connectionProviderSandbox";
    public const ENROLLMENTS_FAILED = "enrollmentsFailed";
    public const BROADCAST_FAILED = "broadcastFailed";
    public const WEBHOOK_DISABLED = "webhookDisabled";
    public const SENDING_DOMAIN_NOT_BULK_READY = "sendingDomainNotBulkReady";
    public const INTEGRATION_NO_INBOUND_ADAPTER = "integrationNoInboundAdapter";
    public const INTEGRATION_SILENT_INGEST_HOOK = "integrationSilentIngestHook";
    public const POSTAL_ADDRESS_MISSING = "postalAddressMissing";
    public const CONSENT_STATEMENT_MISSING = "consentStatementMissing";
    public const NOTIFY_CAP_REACHED = "notifyCapReached";
    public const MAILBOX_PROVIDER_REJECTS_SENDING_DOMAIN = "mailboxProviderRejectsSendingDomain";
    public const EVENT_SOURCE_QUIET = "eventSourceQuiet";
    public const AUTOMATION_TRIGGER_QUIET = "automationTriggerQuiet";
}
