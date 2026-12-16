from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .telegram_broadcast_content_input import TelegramBroadcastContentInput
    from .update_telegram_broadcast_input_channel import UpdateTelegramBroadcastInput_channel

@dataclass
class UpdateTelegramBroadcastInput(BackedModel, Parsable):
    """
    Request body for updating a draft Telegram broadcast
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The broadcast's Channel, which an update cannot change: another is refused with 400
    channel: Optional[UpdateTelegramBroadcastInput_channel] = None
    # What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
    content: Optional[TelegramBroadcastContentInput] = None
    # Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept.
    integration_id: Optional[EntityId] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not.
    segment_id: Optional[str] = None
    # The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept.
    topic_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateTelegramBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateTelegramBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateTelegramBroadcastInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .telegram_broadcast_content_input import TelegramBroadcastContentInput
        from .update_telegram_broadcast_input_channel import UpdateTelegramBroadcastInput_channel

        from .entity_id import EntityId
        from .telegram_broadcast_content_input import TelegramBroadcastContentInput
        from .update_telegram_broadcast_input_channel import UpdateTelegramBroadcastInput_channel

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(UpdateTelegramBroadcastInput_channel)),
            "content": lambda n : setattr(self, 'content', n.get_object_value(TelegramBroadcastContentInput)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_str_value()),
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
        writer.write_object_value("content", self.content)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_str_value("name", self.name)
        writer.write_str_value("segmentId", self.segment_id)
        writer.write_object_value("topicId", self.topic_id)
    

