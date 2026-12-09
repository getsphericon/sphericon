from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .telegram_broadcast_content_input import TelegramBroadcastContentInput

@dataclass
class UpdateTelegramBroadcastInput(BackedModel, Parsable):
    """
    Request body for updating a draft Telegram broadcast: an omitted field keeps its value, null clears it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content.
    content: Optional[TelegramBroadcastContentInput] = None
    # Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 422; the stored one written again is kept.
    integration_id: Optional[str] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The broadcast's `revision` the edit was made on (ADR 0119): the one it was read with
    revision: Optional[int] = None
    # The segment the broadcast goes to. A change to an archived segment is refused with 422; the stored one written again is kept, archived or not.
    segment_id: Optional[str] = None
    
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
        from .telegram_broadcast_content_input import TelegramBroadcastContentInput

        from .telegram_broadcast_content_input import TelegramBroadcastContentInput

        fields: dict[str, Callable[[Any], None]] = {
            "content": lambda n : setattr(self, 'content', n.get_object_value(TelegramBroadcastContentInput)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_str_value()),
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
        writer.write_object_value("content", self.content)
        writer.write_str_value("integrationId", self.integration_id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_str_value("segmentId", self.segment_id)
    

