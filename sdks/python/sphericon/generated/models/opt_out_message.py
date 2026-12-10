from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId

@dataclass
class OptOutMessage(AdditionalDataHolder, BackedModel, Parsable):
    """
    The message an opt-out answered, by its Broadcast or its Automation
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation whose message the person answered; null when the message was a Broadcast's
    automation_id: Optional[EntityId] = None
    # The Broadcast whose message the person answered; null when the message was an Automation's
    broadcast_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OptOutMessage:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OptOutMessage
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OptOutMessage()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId

        from .entity_id import EntityId

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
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
        writer.write_object_value("automationId", self.automation_id)
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_additional_data_value(self.additional_data)
    

