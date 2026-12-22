<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class AttentionWebhookObjectType extends Enum {
    public const SENDING_DOMAIN = "sendingDomain";
    public const SENDING_DOMAIN_ENVELOPE = "sendingDomainEnvelope";
    public const INTEGRATION = "integration";
    public const CONNECTION = "connection";
    public const BROADCAST = "broadcast";
    public const AUTOMATION = "automation";
    public const WEBHOOK_ENDPOINT = "webhookEndpoint";
    public const EVENT_SOURCE = "eventSource";
    public const WORKSPACE = "workspace";
}
