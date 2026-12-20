from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connected_ses_config_input import ConnectedSesConfigInput
    from .connected_sms_config_input import ConnectedSmsConfigInput
    from .connected_smtp_config_input import ConnectedSmtpConfigInput
    from .connected_telegram_config_input import ConnectedTelegramConfigInput
    from .generic_config_input import GenericConfigInput

@dataclass
class CreateIntegrationConfigInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ConnectedSesConfigInput, ConnectedSmsConfigInput, ConnectedSmtpConfigInput, ConnectedTelegramConfigInput, GenericConfigInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ConnectedSesConfigInput
    connected_ses_config_input: Optional[ConnectedSesConfigInput] = None
    # Composed type representation for type ConnectedSmsConfigInput
    connected_sms_config_input: Optional[ConnectedSmsConfigInput] = None
    # Composed type representation for type ConnectedSmtpConfigInput
    connected_smtp_config_input: Optional[ConnectedSmtpConfigInput] = None
    # Composed type representation for type ConnectedTelegramConfigInput
    connected_telegram_config_input: Optional[ConnectedTelegramConfigInput] = None
    # Composed type representation for type GenericConfigInput
    generic_config_input: Optional[GenericConfigInput] = None
    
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
        if mapping_value and mapping_value.casefold() == "connectedSes".casefold():
            from .connected_ses_config_input import ConnectedSesConfigInput

            result.connected_ses_config_input = ConnectedSesConfigInput()
        elif mapping_value and mapping_value.casefold() == "connectedSms".casefold():
            from .connected_sms_config_input import ConnectedSmsConfigInput

            result.connected_sms_config_input = ConnectedSmsConfigInput()
        elif mapping_value and mapping_value.casefold() == "connectedSmtp".casefold():
            from .connected_smtp_config_input import ConnectedSmtpConfigInput

            result.connected_smtp_config_input = ConnectedSmtpConfigInput()
        elif mapping_value and mapping_value.casefold() == "connectedTelegram".casefold():
            from .connected_telegram_config_input import ConnectedTelegramConfigInput

            result.connected_telegram_config_input = ConnectedTelegramConfigInput()
        elif mapping_value and mapping_value.casefold() == "generic".casefold():
            from .generic_config_input import GenericConfigInput

            result.generic_config_input = GenericConfigInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connected_ses_config_input import ConnectedSesConfigInput
        from .connected_sms_config_input import ConnectedSmsConfigInput
        from .connected_smtp_config_input import ConnectedSmtpConfigInput
        from .connected_telegram_config_input import ConnectedTelegramConfigInput
        from .generic_config_input import GenericConfigInput

        if self.connected_ses_config_input:
            return self.connected_ses_config_input.get_field_deserializers()
        if self.connected_sms_config_input:
            return self.connected_sms_config_input.get_field_deserializers()
        if self.connected_smtp_config_input:
            return self.connected_smtp_config_input.get_field_deserializers()
        if self.connected_telegram_config_input:
            return self.connected_telegram_config_input.get_field_deserializers()
        if self.generic_config_input:
            return self.generic_config_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.connected_ses_config_input is not None:
            writer.write_object_value(None, self.connected_ses_config_input)
        elif self.connected_sms_config_input is not None:
            writer.write_object_value(None, self.connected_sms_config_input)
        elif self.connected_smtp_config_input is not None:
            writer.write_object_value(None, self.connected_smtp_config_input)
        elif self.connected_telegram_config_input is not None:
            writer.write_object_value(None, self.connected_telegram_config_input)
        elif self.generic_config_input is not None:
            writer.write_object_value(None, self.generic_config_input)
    

