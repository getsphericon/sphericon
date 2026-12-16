from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_email_broadcast_input_channel import CreateEmailBroadcastInput_channel
    from .email_broadcast_content_input import EmailBroadcastContentInput
    from .entity_id import EntityId

@dataclass
class CreateEmailBroadcastInput(BackedModel, Parsable):
    """
    Request body for creating an email broadcast: an omitted field takes its default
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel the broadcast sends on: `content` is email's
    channel: Optional[CreateEmailBroadcastInput_channel] = None
    # What the broadcast says; omitted is an empty subject and body from the integration's default sender
    content: Optional[EmailBroadcastContentInput] = None
    # Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400.
    integration_id: Optional[EntityId] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400.
    segment_id: Optional[str] = None
    # The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400.
    topic_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateEmailBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateEmailBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateEmailBroadcastInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_email_broadcast_input_channel import CreateEmailBroadcastInput_channel
        from .email_broadcast_content_input import EmailBroadcastContentInput
        from .entity_id import EntityId

        from .create_email_broadcast_input_channel import CreateEmailBroadcastInput_channel
        from .email_broadcast_content_input import EmailBroadcastContentInput
        from .entity_id import EntityId

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(CreateEmailBroadcastInput_channel)),
            "content": lambda n : setattr(self, 'content', n.get_object_value(EmailBroadcastContentInput)),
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
    

