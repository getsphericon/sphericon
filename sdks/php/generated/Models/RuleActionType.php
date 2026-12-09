<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class RuleActionType extends Enum {
    public const APPLY_TAG = "apply_tag";
    public const REMOVE_TAG = "remove_tag";
    public const ENROLL_AUTOMATION = "enroll_automation";
    public const HTTP = "http";
}
