from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .message_delivery_state import MessageDeliveryState
    from .message_resource_destination import MessageResource_destination
    from .message_resource_failure import MessageResource_failure
    from .skipped_reason import SkippedReason
    from .timestamp import Timestamp

@dataclass
class MessageResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One email the Workspace sent or tried to send: the record of a transactional send, which`POST /emails` answers and `GET /messages/{messageId}` reads again. Its `deliveryState` moves as the deliverydoes: `pending`, then `sent`, then `delivered` or `bounced`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the provider first reported the message bounced
    bounced_at: Optional[Timestamp] = None
    # The delivery channel
    channel: Optional[str] = None
    # When the send was claimed, before the provider was called
    created_at: Optional[datetime.datetime] = None
    # When the provider first reported the message delivered
    delivered_at: Optional[Timestamp] = None
    # Where the message is in its delivery
    delivery_state: Optional[MessageDeliveryState] = None
    # The normalized destination address; null once an Erasure anonymized the message
    destination: Optional[MessageResource_destination] = None
    # What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state
    failure: Optional[MessageResource_failure] = None
    # Unique identifier
    id: Optional[str] = None
    # When the provider accepted the message
    sent_at: Optional[Timestamp] = None
    # Why a `skipped` message was skipped; null on every other delivery state
    skipped_reason: Optional[SkippedReason] = None
    # The Template the send referenced
    template_id: Optional[EntityId] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MessageResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MessageResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MessageResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .message_delivery_state import MessageDeliveryState
        from .message_resource_destination import MessageResource_destination
        from .message_resource_failure import MessageResource_failure
        from .skipped_reason import SkippedReason
        from .timestamp import Timestamp

        from .entity_id import EntityId
        from .message_delivery_state import MessageDeliveryState
        from .message_resource_destination import MessageResource_destination
        from .message_resource_failure import MessageResource_failure
        from .skipped_reason import SkippedReason
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "bouncedAt": lambda n : setattr(self, 'bounced_at', n.get_object_value(Timestamp)),
            "channel": lambda n : setattr(self, 'channel', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "deliveredAt": lambda n : setattr(self, 'delivered_at', n.get_object_value(Timestamp)),
            "deliveryState": lambda n : setattr(self, 'delivery_state', n.get_enum_value(MessageDeliveryState)),
            "destination": lambda n : setattr(self, 'destination', n.get_object_value(MessageResource_destination)),
            "failure": lambda n : setattr(self, 'failure', n.get_object_value(MessageResource_failure)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_object_value(Timestamp)),
            "skippedReason": lambda n : setattr(self, 'skipped_reason', n.get_enum_value(SkippedReason)),
            "templateId": lambda n : setattr(self, 'template_id', n.get_object_value(EntityId)),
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
        writer.write_object_value("bouncedAt", self.bounced_at)
        writer.write_str_value("channel", self.channel)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("deliveredAt", self.delivered_at)
        writer.write_enum_value("deliveryState", self.delivery_state)
        writer.write_object_value("destination", self.destination)
        writer.write_object_value("failure", self.failure)
        writer.write_str_value("id", self.id)
        writer.write_object_value("sentAt", self.sent_at)
        writer.write_enum_value("skippedReason", self.skipped_reason)
        writer.write_object_value("templateId", self.template_id)
        writer.write_additional_data_value(self.additional_data)
    

