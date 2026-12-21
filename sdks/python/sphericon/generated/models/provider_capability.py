from enum import Enum

class ProviderCapability(str, Enum):
    SmsSend = "smsSend",
    DeliveryCallbacks = "deliveryCallbacks",
    HookSetup = "hookSetup",
    TelegramBot = "telegramBot",
    EmailSend = "emailSend",

