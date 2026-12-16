from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_ses_compatible_config_input import CreateSesCompatibleConfigInput
    from .create_ses_config_input import CreateSesConfigInput
    from .create_sms_http_config_input import CreateSmsHttpConfigInput
    from .create_telegram_config_input import CreateTelegramConfigInput
    from .create_twilio_api_key_config_input import CreateTwilioApiKeyConfigInput
    from .create_twilio_auth_token_config_input import CreateTwilioAuthTokenConfigInput
    from .inbox_config_input import InboxConfigInput
    from .smtp_config_input import SmtpConfigInput

@dataclass
class CreateIntegrationConfigInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CreateSesCompatibleConfigInput, CreateSesConfigInput, CreateSmsHttpConfigInput, CreateTelegramConfigInput, CreateTwilioApiKeyConfigInput, CreateTwilioAuthTokenConfigInput, InboxConfigInput, SmtpConfigInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CreateSesCompatibleConfigInput
    create_ses_compatible_config_input: Optional[CreateSesCompatibleConfigInput] = None
    # Composed type representation for type CreateSesConfigInput
    create_ses_config_input: Optional[CreateSesConfigInput] = None
    # Composed type representation for type CreateSmsHttpConfigInput
    create_sms_http_config_input: Optional[CreateSmsHttpConfigInput] = None
    # Composed type representation for type CreateTelegramConfigInput
    create_telegram_config_input: Optional[CreateTelegramConfigInput] = None
    # Composed type representation for type CreateTwilioApiKeyConfigInput
    create_twilio_api_key_config_input: Optional[CreateTwilioApiKeyConfigInput] = None
    # Composed type representation for type CreateTwilioAuthTokenConfigInput
    create_twilio_auth_token_config_input: Optional[CreateTwilioAuthTokenConfigInput] = None
    # Composed type representation for type InboxConfigInput
    inbox_config_input: Optional[InboxConfigInput] = None
    # Composed type representation for type SmtpConfigInput
    smtp_config_input: Optional[SmtpConfigInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateIntegrationConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateIntegrationConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = CreateIntegrationConfigInput()
        if mapping_value and mapping_value.casefold() == "sesCompatible".casefold():
            from .create_ses_compatible_config_input import CreateSesCompatibleConfigInput

            result.create_ses_compatible_config_input = CreateSesCompatibleConfigInput()
        elif mapping_value and mapping_value.casefold() == "ses".casefold():
            from .create_ses_config_input import CreateSesConfigInput

            result.create_ses_config_input = CreateSesConfigInput()
        elif mapping_value and mapping_value.casefold() == "smsHttp".casefold():
            from .create_sms_http_config_input import CreateSmsHttpConfigInput

            result.create_sms_http_config_input = CreateSmsHttpConfigInput()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .create_telegram_config_input import CreateTelegramConfigInput

            result.create_telegram_config_input = CreateTelegramConfigInput()
        elif mapping_value and mapping_value.casefold() == "twilioApiKey".casefold():
            from .create_twilio_api_key_config_input import CreateTwilioApiKeyConfigInput

            result.create_twilio_api_key_config_input = CreateTwilioApiKeyConfigInput()
        elif mapping_value and mapping_value.casefold() == "twilioAuthToken".casefold():
            from .create_twilio_auth_token_config_input import CreateTwilioAuthTokenConfigInput

            result.create_twilio_auth_token_config_input = CreateTwilioAuthTokenConfigInput()
        elif mapping_value and mapping_value.casefold() == "inbox".casefold():
            from .inbox_config_input import InboxConfigInput

            result.inbox_config_input = InboxConfigInput()
        elif mapping_value and mapping_value.casefold() == "smtp".casefold():
            from .smtp_config_input import SmtpConfigInput

            result.smtp_config_input = SmtpConfigInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_ses_compatible_config_input import CreateSesCompatibleConfigInput
        from .create_ses_config_input import CreateSesConfigInput
        from .create_sms_http_config_input import CreateSmsHttpConfigInput
        from .create_telegram_config_input import CreateTelegramConfigInput
        from .create_twilio_api_key_config_input import CreateTwilioApiKeyConfigInput
        from .create_twilio_auth_token_config_input import CreateTwilioAuthTokenConfigInput
        from .inbox_config_input import InboxConfigInput
        from .smtp_config_input import SmtpConfigInput

        if self.create_ses_compatible_config_input:
            return self.create_ses_compatible_config_input.get_field_deserializers()
        if self.create_ses_config_input:
            return self.create_ses_config_input.get_field_deserializers()
        if self.create_sms_http_config_input:
            return self.create_sms_http_config_input.get_field_deserializers()
        if self.create_telegram_config_input:
            return self.create_telegram_config_input.get_field_deserializers()
        if self.create_twilio_api_key_config_input:
            return self.create_twilio_api_key_config_input.get_field_deserializers()
        if self.create_twilio_auth_token_config_input:
            return self.create_twilio_auth_token_config_input.get_field_deserializers()
        if self.inbox_config_input:
            return self.inbox_config_input.get_field_deserializers()
        if self.smtp_config_input:
            return self.smtp_config_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.create_ses_compatible_config_input is not None:
            writer.write_object_value(None, self.create_ses_compatible_config_input)
        elif self.create_ses_config_input is not None:
            writer.write_object_value(None, self.create_ses_config_input)
        elif self.create_sms_http_config_input is not None:
            writer.write_object_value(None, self.create_sms_http_config_input)
        elif self.create_telegram_config_input is not None:
            writer.write_object_value(None, self.create_telegram_config_input)
        elif self.create_twilio_api_key_config_input is not None:
            writer.write_object_value(None, self.create_twilio_api_key_config_input)
        elif self.create_twilio_auth_token_config_input is not None:
            writer.write_object_value(None, self.create_twilio_auth_token_config_input)
        elif self.inbox_config_input is not None:
            writer.write_object_value(None, self.inbox_config_input)
        elif self.smtp_config_input is not None:
            writer.write_object_value(None, self.smtp_config_input)
    

