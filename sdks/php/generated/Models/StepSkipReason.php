<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class StepSkipReason extends Enum {
    public const SUPPRESSED = "suppressed";
    public const UNSUBSCRIBED_EVERYTHING = "unsubscribed_everything";
    public const UNSUBSCRIBED_SOURCE = "unsubscribed_source";
    public const CONTROL_GROUP = "control_group";
    public const UNCONFIRMED = "unconfirmed";
    public const NO_DESTINATION = "no_destination";
    public const CONTACT_ERASED = "contact_erased";
    public const NO_LOCAL_TIME = "no_local_time";
    public const FREQUENCY_CAP = "frequency_cap";
    public const NO_ENROLLMENT_KEY = "no_enrollment_key";
    public const CYCLE = "cycle";
    public const ACTIVE_ENROLLMENT = "active_enrollment";
    public const ONCE = "once";
    public const COOLDOWN = "cooldown";
    public const ENROLLMENT_CEILING = "enrollment_ceiling";
    public const INACTIVE_TARGET = "inactive_target";
    public const DATE_TRIGGER = "date_trigger";
    public const NO_PROPERTY = "no_property";
    public const TYPE_MISMATCH = "type_mismatch";
    public const NO_FIELD = "no_field";
    public const NO_MEMBERS = "no_members";
    public const NO_SYSTEM_SENDER = "no_system_sender";
    public const NOTIFY_CAP = "notify_cap";
    public const RENDER_FAILED = "render_failed";
}
