from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attention_object_type import AttentionObject_type
    from .broadcast_channel import BroadcastChannel

@dataclass
class AttentionObject(AdditionalDataHolder, BackedModel, Parsable):
    """
    The object that needs attention, by `type`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel the Broadcast sends on.
    channel: Optional[BroadcastChannel] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    id: Optional[str] = None
    # The affected input's stable id.
    input_id: Optional[str] = None
    # The affected input's name.
    input_name: Optional[str] = None
    # The platform it receives from.
    platform: Optional[str] = None
    # The type property
    type: Optional[AttentionObject_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionObject:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionObject
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttentionObject()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attention_object_type import AttentionObject_type
        from .broadcast_channel import BroadcastChannel

        from .attention_object_type import AttentionObject_type
        from .broadcast_channel import BroadcastChannel

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(BroadcastChannel)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "inputId": lambda n : setattr(self, 'input_id', n.get_str_value()),
            "inputName": lambda n : setattr(self, 'input_name', n.get_str_value()),
            "platform": lambda n : setattr(self, 'platform', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(AttentionObject_type)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("id", self.id)
        writer.write_str_value("inputId", self.input_id)
        writer.write_str_value("inputName", self.input_name)
        writer.write_str_value("platform", self.platform)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

