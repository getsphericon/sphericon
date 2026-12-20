from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_first_sender_config_input import ConnectionFirstSenderConfigInput
    from .max_per_day import MaxPerDay
    from .max_per_second import MaxPerSecond

@dataclass
class ConnectionFirstSenderInput(BackedModel, Parsable):
    """
    The first sender of a new account: a sender whose Connection is the account the request creates.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # A sender whose Connection is the one being created with it.
    config: Optional[ConnectionFirstSenderConfigInput] = None
    # The enabled property
    enabled: Optional[bool] = None
    # Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Built-in provider's sender such as the Test inbox
    is_default: Optional[bool] = None
    # Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit
    max_per_day: Optional[MaxPerDay] = None
    # Provider limit: most messages per second (1 to 10 000); omit or null for no limit
    max_per_second: Optional[MaxPerSecond] = None
    # Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
    name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionFirstSenderInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionFirstSenderInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionFirstSenderInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_first_sender_config_input import ConnectionFirstSenderConfigInput
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        from .connection_first_sender_config_input import ConnectionFirstSenderConfigInput
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        fields: dict[str, Callable[[Any], None]] = {
            "config": lambda n : setattr(self, 'config', n.get_object_value(ConnectionFirstSenderConfigInput)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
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
        writer.write_bool_value("isDefault", self.is_default)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
    

