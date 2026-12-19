<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProviderCapability extends Enum {
    public const EVENT_SOURCE = "eventSource";
    public const COMMERCE_SYNC = "commerceSync";
    public const BUSINESS_EVENTS = "businessEvents";
    public const SMS_SEND = "smsSend";
    public const DELIVERY_CALLBACKS = "deliveryCallbacks";
    public const SMS_CALLBACK_SETUP = "smsCallbackSetup";
    public const TELEGRAM_BOT = "telegramBot";
    public const EMAIL_SEND = "emailSend";
    public const HTTP_API_GUIDE = "httpApiGuide";
}
