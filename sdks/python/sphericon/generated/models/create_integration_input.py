from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_inbound_input import CreateInboundInput
    from .create_integration_config_input import CreateIntegrationConfigInput
    from .max_per_day import MaxPerDay
    from .max_per_second import MaxPerSecond

@dataclass
class CreateIntegrationInput(BackedModel, Parsable):
    """
    Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 400
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
    config: Optional[CreateIntegrationConfigInput] = None
    # The enabled property
    enabled: Optional[bool] = None
    # The Inbound adapter to read provider callbacks with, and its settings.
    inbound: Optional[CreateInboundInput] = None
    # Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox
    is_default: Optional[bool] = None
    # Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
    max_per_day: Optional[MaxPerDay] = None
    # Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
    max_per_second: Optional[MaxPerSecond] = None
    # Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
    name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateIntegrationInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateIntegrationInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateIntegrationInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_inbound_input import CreateInboundInput
        from .create_integration_config_input import CreateIntegrationConfigInput
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        from .create_inbound_input import CreateInboundInput
        from .create_integration_config_input import CreateIntegrationConfigInput
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        fields: dict[str, Callable[[Any], None]] = {
            "config": lambda n : setattr(self, 'config', n.get_object_value(CreateIntegrationConfigInput)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "inbound": lambda n : setattr(self, 'inbound', n.get_object_value(CreateInboundInput)),
            "isDefault": lambda n : setattr(self, 'is_default', n.get_bool_value()),
            "maxPerDay": lambda n : setattr(self, 'max_per_day', n.get_object_value(MaxPerDay)),
            "maxPerSecond": lambda n : setattr(self, 'max_per_second', n.get_object_value(MaxPerSecond)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
        }
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        writer.write_object_value("config", self.config)
        writer.write_bool_value("enabled", self.enabled)
        writer.write_object_value("inbound", self.inbound)
        writer.write_bool_value("isDefault", self.is_default)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
    

