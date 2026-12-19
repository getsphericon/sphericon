from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connected_ses_config import ConnectedSesConfig
    from .connected_sms_config import ConnectedSmsConfig
    from .connected_smtp_config import ConnectedSmtpConfig
    from .connected_telegram_config import ConnectedTelegramConfig
    from .generic_config import GenericConfig
    from .ses_compatible_config import SesCompatibleConfig
    from .ses_config import SesConfig
    from .smtp_config import SmtpConfig
    from .telegram_config import TelegramConfig

@dataclass
class IntegrationConfig(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ConnectedSesConfig, ConnectedSmsConfig, ConnectedSmtpConfig, ConnectedTelegramConfig, GenericConfig, SesCompatibleConfig, SesConfig, SmtpConfig, TelegramConfig
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ConnectedSesConfig
    connected_ses_config: Optional[ConnectedSesConfig] = None
    # Composed type representation for type ConnectedSmsConfig
    connected_sms_config: Optional[ConnectedSmsConfig] = None
    # Composed type representation for type ConnectedSmtpConfig
    connected_smtp_config: Optional[ConnectedSmtpConfig] = None
    # Composed type representation for type ConnectedTelegramConfig
    connected_telegram_config: Optional[ConnectedTelegramConfig] = None
    # Composed type representation for type GenericConfig
    generic_config: Optional[GenericConfig] = None
    # Composed type representation for type SesCompatibleConfig
    ses_compatible_config: Optional[SesCompatibleConfig] = None
    # Composed type representation for type SesConfig
    ses_config: Optional[SesConfig] = None
    # Composed type representation for type SmtpConfig
    smtp_config: Optional[SmtpConfig] = None
    # Composed type representation for type TelegramConfig
    telegram_config: Optional[TelegramConfig] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = IntegrationConfig()
        if mapping_value and mapping_value.casefold() == "connectedSes".casefold():
            from .connected_ses_config import ConnectedSesConfig

            result.connected_ses_config = ConnectedSesConfig()
        elif mapping_value and mapping_value.casefold() == "connectedSms".casefold():
            from .connected_sms_config import ConnectedSmsConfig

            result.connected_sms_config = ConnectedSmsConfig()
        elif mapping_value and mapping_value.casefold() == "connectedSmtp".casefold():
            from .connected_smtp_config import ConnectedSmtpConfig

            result.connected_smtp_config = ConnectedSmtpConfig()
        elif mapping_value and mapping_value.casefold() == "connectedTelegram".casefold():
            from .connected_telegram_config import ConnectedTelegramConfig

            result.connected_telegram_config = ConnectedTelegramConfig()
        elif mapping_value and mapping_value.casefold() == "generic".casefold():
            from .generic_config import GenericConfig

            result.generic_config = GenericConfig()
        elif mapping_value and mapping_value.casefold() == "sesCompatible".casefold():
            from .ses_compatible_config import SesCompatibleConfig

            result.ses_compatible_config = SesCompatibleConfig()
        elif mapping_value and mapping_value.casefold() == "ses".casefold():
            from .ses_config import SesConfig

            result.ses_config = SesConfig()
        elif mapping_value and mapping_value.casefold() == "smtp".casefold():
            from .smtp_config import SmtpConfig

            result.smtp_config = SmtpConfig()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .telegram_config import TelegramConfig

            result.telegram_config = TelegramConfig()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connected_ses_config import ConnectedSesConfig
        from .connected_sms_config import ConnectedSmsConfig
        from .connected_smtp_config import ConnectedSmtpConfig
        from .connected_telegram_config import ConnectedTelegramConfig
        from .generic_config import GenericConfig
        from .ses_compatible_config import SesCompatibleConfig
        from .ses_config import SesConfig
        from .smtp_config import SmtpConfig
        from .telegram_config import TelegramConfig

        if self.connected_ses_config:
            return self.connected_ses_config.get_field_deserializers()
        if self.connected_sms_config:
            return self.connected_sms_config.get_field_deserializers()
        if self.connected_smtp_config:
            return self.connected_smtp_config.get_field_deserializers()
        if self.connected_telegram_config:
            return self.connected_telegram_config.get_field_deserializers()
        if self.generic_config:
            return self.generic_config.get_field_deserializers()
        if self.ses_compatible_config:
            return self.ses_compatible_config.get_field_deserializers()
        if self.ses_config:
            return self.ses_config.get_field_deserializers()
        if self.smtp_config:
            return self.smtp_config.get_field_deserializers()
        if self.telegram_config:
            return self.telegram_config.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.connected_ses_config is not None:
            writer.write_object_value(None, self.connected_ses_config)
        elif self.connected_sms_config is not None:
            writer.write_object_value(None, self.connected_sms_config)
        elif self.connected_smtp_config is not None:
            writer.write_object_value(None, self.connected_smtp_config)
        elif self.connected_telegram_config is not None:
            writer.write_object_value(None, self.connected_telegram_config)
        elif self.generic_config is not None:
            writer.write_object_value(None, self.generic_config)
        elif self.ses_compatible_config is not None:
            writer.write_object_value(None, self.ses_compatible_config)
        elif self.ses_config is not None:
            writer.write_object_value(None, self.ses_config)
        elif self.smtp_config is not None:
            writer.write_object_value(None, self.smtp_config)
        elif self.telegram_config is not None:
            writer.write_object_value(None, self.telegram_config)
    

