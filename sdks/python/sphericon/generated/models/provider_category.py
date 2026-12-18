from enum import Enum

class ProviderCategory(str, Enum):
    Messaging = "messaging",
    Sms = "sms",
    Email = "email",
    Chat = "chat",
    Commerce = "commerce",
    EventSources = "eventSources",

