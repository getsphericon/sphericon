from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .inbox_config_input import InboxConfigInput
    from .ses_compatible_config_input import SesCompatibleConfigInput
    from .ses_config_input import SesConfigInput
    from .sms_http_config_input import SmsHttpConfigInput
    from .smtp_config_input import SmtpConfigInput
    from .telegram_config_input import TelegramConfigInput
    from .twilio_api_key_config_input import TwilioApiKeyConfigInput
    from .twilio_auth_token_config_input import TwilioAuthTokenConfigInput

@dataclass
class IntegrationConfigInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes InboxConfigInput, SesCompatibleConfigInput, SesConfigInput, SmsHttpConfigInput, SmtpConfigInput, TelegramConfigInput, TwilioApiKeyConfigInput, TwilioAuthTokenConfigInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type InboxConfigInput
    inbox_config_input: Optional[InboxConfigInput] = None
    # Composed type representation for type SesCompatibleConfigInput
    ses_compatible_config_input: Optional[SesCompatibleConfigInput] = None
    # Composed type representation for type SesConfigInput
    ses_config_input: Optional[SesConfigInput] = None
    # Composed type representation for type SmsHttpConfigInput
    sms_http_config_input: Optional[SmsHttpConfigInput] = None
    # Composed type representation for type SmtpConfigInput
    smtp_config_input: Optional[SmtpConfigInput] = None
    # Composed type representation for type TelegramConfigInput
    telegram_config_input: Optional[TelegramConfigInput] = None
    # Composed type representation for type TwilioApiKeyConfigInput
    twilio_api_key_config_input: Optional[TwilioApiKeyConfigInput] = None
    # Composed type representation for type TwilioAuthTokenConfigInput
    twilio_auth_token_config_input: Optional[TwilioAuthTokenConfigInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = IntegrationConfigInput()
        if mapping_value and mapping_value.casefold() == "inbox".casefold():
            from .inbox_config_input import InboxConfigInput

            result.inbox_config_input = InboxConfigInput()
        elif mapping_value and mapping_value.casefold() == "sesCompatible".casefold():
            from .ses_compatible_config_input import SesCompatibleConfigInput

            result.ses_compatible_config_input = SesCompatibleConfigInput()
        elif mapping_value and mapping_value.casefold() == "ses".casefold():
            from .ses_config_input import SesConfigInput

            result.ses_config_input = SesConfigInput()
        elif mapping_value and mapping_value.casefold() == "smsHttp".casefold():
            from .sms_http_config_input import SmsHttpConfigInput

            result.sms_http_config_input = SmsHttpConfigInput()
        elif mapping_value and mapping_value.casefold() == "smtp".casefold():
            from .smtp_config_input import SmtpConfigInput

            result.smtp_config_input = SmtpConfigInput()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .telegram_config_input import TelegramConfigInput

            result.telegram_config_input = TelegramConfigInput()
        elif mapping_value and mapping_value.casefold() == "twilioApiKey".casefold():
            from .twilio_api_key_config_input import TwilioApiKeyConfigInput

            result.twilio_api_key_config_input = TwilioApiKeyConfigInput()
        elif mapping_value and mapping_value.casefold() == "twilioAuthToken".casefold():
            from .twilio_auth_token_config_input import TwilioAuthTokenConfigInput

            result.twilio_auth_token_config_input = TwilioAuthTokenConfigInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .inbox_config_input import InboxConfigInput
        from .ses_compatible_config_input import SesCompatibleConfigInput
        from .ses_config_input import SesConfigInput
        from .sms_http_config_input import SmsHttpConfigInput
        from .smtp_config_input import SmtpConfigInput
        from .telegram_config_input import TelegramConfigInput
        from .twilio_api_key_config_input import TwilioApiKeyConfigInput
        from .twilio_auth_token_config_input import TwilioAuthTokenConfigInput

        if self.inbox_config_input:
            return self.inbox_config_input.get_field_deserializers()
        if self.ses_compatible_config_input:
            return self.ses_compatible_config_input.get_field_deserializers()
        if self.ses_config_input:
            return self.ses_config_input.get_field_deserializers()
        if self.sms_http_config_input:
            return self.sms_http_config_input.get_field_deserializers()
        if self.smtp_config_input:
            return self.smtp_config_input.get_field_deserializers()
        if self.telegram_config_input:
            return self.telegram_config_input.get_field_deserializers()
        if self.twilio_api_key_config_input:
            return self.twilio_api_key_config_input.get_field_deserializers()
        if self.twilio_auth_token_config_input:
            return self.twilio_auth_token_config_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.inbox_config_input is not None:
            writer.write_object_value(None, self.inbox_config_input)
        elif self.ses_compatible_config_input is not None:
            writer.write_object_value(None, self.ses_compatible_config_input)
        elif self.ses_config_input is not None:
            writer.write_object_value(None, self.ses_config_input)
        elif self.sms_http_config_input is not None:
            writer.write_object_value(None, self.sms_http_config_input)
        elif self.smtp_config_input is not None:
            writer.write_object_value(None, self.smtp_config_input)
        elif self.telegram_config_input is not None:
            writer.write_object_value(None, self.telegram_config_input)
        elif self.twilio_api_key_config_input is not None:
            writer.write_object_value(None, self.twilio_api_key_config_input)
        elif self.twilio_auth_token_config_input is not None:
            writer.write_object_value(None, self.twilio_auth_token_config_input)
    

