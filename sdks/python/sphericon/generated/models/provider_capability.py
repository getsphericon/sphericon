from enum import Enum

class ProviderCapability(str, Enum):
    EventSource = "eventSource",
    CommerceSync = "commerceSync",
    BusinessEvents = "businessEvents",
    SmsSend = "smsSend",
    DeliveryCallbacks = "deliveryCallbacks",
    TelegramBot = "telegramBot",
    EmailSend = "emailSend",

