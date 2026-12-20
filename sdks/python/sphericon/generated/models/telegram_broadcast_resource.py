from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_schedule import BroadcastSchedule
    from .broadcast_send_state import BroadcastSendState
    from .entity_id import EntityId
    from .telegram_broadcast_content import TelegramBroadcastContent
    from .telegram_broadcast_resource_channel import TelegramBroadcastResource_channel
    from .timestamp import Timestamp
    from .version_number import VersionNumber

@dataclass
class TelegramBroadcastResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Telegram broadcast
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
    archived_at: Optional[Timestamp] = None
    # The Channel the broadcast sends on, fixed when it was created
    channel: Optional[TelegramBroadcastResource_channel] = None
    # What the broadcast says, in the shape of its Channel
    content: Optional[TelegramBroadcastContent] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the broadcast failed
    failed_at: Optional[Timestamp] = None
    # Unique identifier
    id: Optional[str] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
    revision: Optional[int] = None
    # When the broadcast is scheduled to send, or null while it is not scheduled
    schedule: Optional[BroadcastSchedule] = None
    # Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from.
    segment_id: Optional[EntityId] = None
    # The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
    segment_version: Optional[VersionNumber] = None
    # Where the broadcast is in its sending. Broadcasts created here are always drafts.
    send_state: Optional[BroadcastSendState] = None
    # When the broadcast finished sending
    sent_at: Optional[Timestamp] = None
    # The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
    topic_id: Optional[EntityId] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramBroadcastResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramBroadcastResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramBroadcastResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_schedule import BroadcastSchedule
        from .broadcast_send_state import BroadcastSendState
        from .entity_id import EntityId
        from .telegram_broadcast_content import TelegramBroadcastContent
        from .telegram_broadcast_resource_channel import TelegramBroadcastResource_channel
        from .timestamp import Timestamp
        from .version_number import VersionNumber

        from .broadcast_schedule import BroadcastSchedule
        from .broadcast_send_state import BroadcastSendState
        from .entity_id import EntityId
        from .telegram_broadcast_content import TelegramBroadcastContent
        from .telegram_broadcast_resource_channel import TelegramBroadcastResource_channel
        from .timestamp import Timestamp
        from .version_number import VersionNumber

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_object_value(Timestamp)),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(TelegramBroadcastResource_channel)),
            "content": lambda n : setattr(self, 'content', n.get_object_value(TelegramBroadcastContent)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "failedAt": lambda n : setattr(self, 'failed_at', n.get_object_value(Timestamp)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "schedule": lambda n : setattr(self, 'schedule', n.get_object_value(BroadcastSchedule)),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_object_value(EntityId)),
            "segmentVersion": lambda n : setattr(self, 'segment_version', n.get_object_value(VersionNumber)),
            "sendState": lambda n : setattr(self, 'send_state', n.get_enum_value(BroadcastSendState)),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_object_value(Timestamp)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_object_value("archivedAt", self.archived_at)
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("content", self.content)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("failedAt", self.failed_at)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("schedule", self.schedule)
        writer.write_object_value("segmentId", self.segment_id)
        writer.write_object_value("segmentVersion", self.segment_version)
        writer.write_enum_value("sendState", self.send_state)
        writer.write_object_value("sentAt", self.sent_at)
        writer.write_object_value("topicId", self.topic_id)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

