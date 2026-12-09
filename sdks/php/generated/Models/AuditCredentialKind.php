<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class AuditCredentialKind extends Enum {
    public const SESSION = "session";
    public const PERSONAL_TOKEN = "personal_token";
    public const AGENT_CONNECTION = "agent_connection";
    public const API_TOKEN = "api_token";
}
