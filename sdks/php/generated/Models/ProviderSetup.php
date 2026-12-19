<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProviderSetup extends Enum {
    public const OAUTH = "oauth";
    public const OAUTH_NOT_CONFIGURED = "oauthNotConfigured";
    public const TELEGRAM = "telegram";
    public const SMTP = "smtp";
    public const SES = "ses";
    public const SMS = "sms";
    public const EVENT_SOURCE = "eventSource";
    public const GUIDE_ONLY = "guideOnly";
    public const UNSUPPORTED_PROVIDER = "unsupportedProvider";
    public const UNAVAILABLE = "unavailable";
    public const UPGRADE_REQUIRED = "upgradeRequired";
    public const EXECUTOR_UNAVAILABLE = "executorUnavailable";
    public const EXECUTOR_UNCONFIGURED = "executorUnconfigured";
    public const RESTRICTED = "restricted";
    public const RETIRED = "retired";
    public const AUTHORIZATION_REQUIRED = "authorizationRequired";
    public const SETTINGS_INCOMPATIBLE = "settingsIncompatible";
}
