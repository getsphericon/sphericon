<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class MessageOutcomeReason extends Enum {
    public const SUPPRESSED = "suppressed";
    public const UNSUBSCRIBED_EVERYTHING = "unsubscribed_everything";
    public const UNSUBSCRIBED_SOURCE = "unsubscribed_source";
    public const CONTROL_GROUP = "control_group";
    public const UNCONFIRMED = "unconfirmed";
    public const NO_DESTINATION = "no_destination";
    public const CONTACT_ERASED = "contact_erased";
    public const NO_LOCAL_TIME = "no_local_time";
    public const FREQUENCY_CAP = "frequency_cap";
    public const INVALID_CONTENT = "invalid_content";
    public const PROVIDER_REFUSED = "provider_refused";
    public const SETTINGS_UNUSABLE = "settings_unusable";
    public const RETRIES_EXHAUSTED = "retries_exhausted";
    public const RECIPIENT_FAILED = "recipient_failed";
    public const PROVIDER_ANSWER_UNKNOWN = "provider_answer_unknown";
    public const LEASE_EXPIRED = "lease_expired";
}
