from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_settings import ConnectionSettings
    from .max_per_day import MaxPerDay
    from .max_per_second import MaxPerSecond

@dataclass
class UpdateConnectionInput(BackedModel, Parsable):
    """
    Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Write-only account settings. Field names come from the installed Provider manifest.
    authorization: Optional[ConnectionSettings] = None
    # Provider limit: most messages per rolling 24 hours (1 to 100 000 000) for every Integration through the Connection together; null clears the limit, omit to keep
    max_per_day: Optional[MaxPerDay] = None
    # Provider limit: most messages per second (1 to 10 000) for every Integration through the Connection together; null clears the limit, omit to keep
    max_per_second: Optional[MaxPerSecond] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
    name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateConnectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateConnectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateConnectionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_settings import ConnectionSettings
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        from .connection_settings import ConnectionSettings
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond

        fields: dict[str, Callable[[Any], None]] = {
            "authorization": lambda n : setattr(self, 'authorization', n.get_object_value(ConnectionSettings)),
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
        writer.write_object_value("authorization", self.authorization)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
    

