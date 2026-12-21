from enum import Enum

class ProviderCapability(str, Enum):
    EventSource = "eventSource",
    CommerceSync = "commerceSync",
    BusinessEvents = "businessEvents",
    SmsSend = "smsSend",
    DeliveryCallbacks = "deliveryCallbacks",
    HookSetup = "hookSetup",
    TelegramBot = "telegramBot",
    EmailSend = "emailSend",
    HttpApiGuide = "httpApiGuide",

