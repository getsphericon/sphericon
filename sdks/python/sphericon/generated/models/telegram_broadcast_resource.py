from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_status import BroadcastStatus
    from .telegram_broadcast_content import TelegramBroadcastContent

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
    archived_at: Optional[str] = None
    # What the broadcast says, in the shape of its Channel
    content: Optional[TelegramBroadcastContent] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the broadcast failed
    failed_at: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
    revision: Optional[int] = None
    # When the broadcast is scheduled to send
    scheduled_at: Optional[str] = None
    # Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it holds a copy of the segment's condition taken then, and this names the segment only as where its audience came from.
    segment_id: Optional[str] = None
    # When the broadcast finished sending
    sent_at: Optional[str] = None
    # Lifecycle status. Broadcasts created here are always drafts.
    status: Optional[BroadcastStatus] = None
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
        from .broadcast_status import BroadcastStatus
        from .telegram_broadcast_content import TelegramBroadcastContent

        from .broadcast_status import BroadcastStatus
        from .telegram_broadcast_content import TelegramBroadcastContent

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_str_value()),
            "content": lambda n : setattr(self, 'content', n.get_object_value(TelegramBroadcastContent)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "failedAt": lambda n : setattr(self, 'failed_at', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "scheduledAt": lambda n : setattr(self, 'scheduled_at', n.get_str_value()),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_str_value()),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_str_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(BroadcastStatus)),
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
        writer.write_str_value("archivedAt", self.archived_at)
        writer.write_object_value("content", self.content)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("failedAt", self.failed_at)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_str_value("scheduledAt", self.scheduled_at)
        writer.write_str_value("segmentId", self.segment_id)
        writer.write_str_value("sentAt", self.sent_at)
        writer.write_enum_value("status", self.status)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

