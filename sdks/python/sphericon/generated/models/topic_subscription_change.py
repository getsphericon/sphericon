from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_settings import ConnectionSettings

@dataclass
class TopicSubscriptionChange(BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The active property
    active: Optional[bool] = None
    # Write-only account settings. Field names come from the installed Provider manifest.
    parameters: Optional[ConnectionSettings] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TopicSubscriptionChange:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TopicSubscriptionChange
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TopicSubscriptionChange()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_settings import ConnectionSettings

        from .connection_settings import ConnectionSettings

        fields: dict[str, Callable[[Any], None]] = {
            "active": lambda n : setattr(self, 'active', n.get_bool_value()),
            "parameters": lambda n : setattr(self, 'parameters', n.get_object_value(ConnectionSettings)),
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
        writer.write_bool_value("active", self.active)
        writer.write_object_value("parameters", self.parameters)
    

