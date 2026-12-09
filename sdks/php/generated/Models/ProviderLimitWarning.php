<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProviderLimitWarning extends Enum {
    public const UNLIMITED = "unlimited";
    public const PROVIDER_QUOTA_UNAVAILABLE = "providerQuotaUnavailable";
    public const PROVIDER_STOPPED = "providerStopped";
    public const PROVIDER_PROBATION = "providerProbation";
    public const PROVIDER_SANDBOX = "providerSandbox";
}
