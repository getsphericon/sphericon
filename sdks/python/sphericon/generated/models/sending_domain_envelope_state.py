from enum import Enum

class SendingDomainEnvelopeState(str, Enum):
    Provider_default = "provider_default",
    Custom = "custom",
    Unknown = "unknown",
    Set_at_provider = "set_at_provider",

