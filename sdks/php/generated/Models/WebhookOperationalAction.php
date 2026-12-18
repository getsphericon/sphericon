<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class WebhookOperationalAction extends Enum {
    public const AUDIT_ENTRY = "audit.entry";
    public const NEEDS_ATTENTION_OPENED = "needs_attention.opened";
    public const NEEDS_ATTENTION_RESOLVED = "needs_attention.resolved";
    public const SUPPRESSION_ADDED = "suppression.added";
    public const SUPPRESSION_LIFTED = "suppression.lifted";
}
