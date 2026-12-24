<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ApiTokenScope extends Enum {
    public const ANALYTICS_READ = "analytics:read";
    public const ATTENTION_READ = "attention:read";
    public const CONTACTS_READ = "contacts:read";
    public const CONTACTS_WRITE = "contacts:write";
    public const CONTACTS_EXPORT = "contacts:export";
    public const SUPPRESSIONS_WRITE = "suppressions:write";
    public const EVENTS_READ = "events:read";
    public const EVENTS_WRITE = "events:write";
    public const SEGMENTS_READ = "segments:read";
    public const SEGMENTS_WRITE = "segments:write";
    public const TOPICS_READ = "topics:read";
    public const TOPICS_WRITE = "topics:write";
    public const BROADCASTS_READ = "broadcasts:read";
    public const BROADCASTS_WRITE = "broadcasts:write";
    public const AUTOMATIONS_READ = "automations:read";
    public const AUTOMATIONS_WRITE = "automations:write";
    public const ENROLLMENTS_READ = "enrollments:read";
    public const MESSAGES_READ = "messages:read";
    public const TEMPLATES_READ = "templates:read";
    public const TEMPLATES_WRITE = "templates:write";
    public const WEBHOOKS_READ = "webhooks:read";
    public const WEBHOOKS_ROTATE = "webhooks:rotate";
    public const WEBHOOKS_TEST = "webhooks:test";
    public const CUSTOM_FIELDS_READ = "custom_fields:read";
    public const CUSTOM_FIELDS_WRITE = "custom_fields:write";
    public const SENDING_DOMAINS_READ = "sending_domains:read";
    public const TRACKING_DOMAINS_READ = "tracking_domains:read";
    public const INTEGRATIONS_READ = "integrations:read";
    public const EMAILS_SEND = "emails:send";
    public const BROADCASTS_SEND = "broadcasts:send";
    public const AUTOMATIONS_PUBLISH = "automations:publish";
    public const CONFIRMATIONS_SEND = "confirmations:send";
    public const MCP_SEND = "mcp:send";
    public const MCP_PERSISTENT_APPROVAL = "mcp:persistent_approval";
    public const CONTACTS_IMPORT = "contacts:import";
    public const SENDING_DOMAINS_WRITE = "sending_domains:write";
    public const TRACKING_DOMAINS_WRITE = "tracking_domains:write";
    public const INTEGRATIONS_WRITE = "integrations:write";
    public const WEBHOOKS_WRITE = "webhooks:write";
    public const CONTACTS_ERASE = "contacts:erase";
    public const CAPTURED_MESSAGES_READ = "captured_messages:read";
    public const CAPTURED_MESSAGES_WRITE = "captured_messages:write";
    public const TOKENS_READ = "tokens:read";
    public const TOKENS_WRITE = "tokens:write";
    public const AUDIT_READ = "audit:read";
}
