from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_channel import BroadcastChannel
    from .entity_id import EntityId
    from .segment_condition_input import SegmentConditionInput

@dataclass
class PreviewSegmentInput(BackedModel, Parsable):
    """
    Request body for previewing a condition's segment
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result alsocounts the recipients the Broadcast would take now.
    channel: Optional[BroadcastChannel] = None
    # Condition; absent means all contacts
    condition: Optional[SegmentConditionInput] = None
    # The Integration the Broadcast routes through; null or absent is the Channel's default. Only read with a channel
    integration_id: Optional[EntityId] = None
    # The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on emailand Telegram the recipients leave out the contacts who left the Topic, as the Broadcast's ownaudience does, and SMS is Channel-wide, so the Topic changes nothing there.
    topic_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PreviewSegmentInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PreviewSegmentInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PreviewSegmentInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_channel import BroadcastChannel
        from .entity_id import EntityId
        from .segment_condition_input import SegmentConditionInput

        from .broadcast_channel import BroadcastChannel
        from .entity_id import EntityId
        from .segment_condition_input import SegmentConditionInput

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(BroadcastChannel)),
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(SegmentConditionInput)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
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
        writer.write_object_value("condition", self.condition)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_object_value("topicId", self.topic_id)
    

