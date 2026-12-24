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
    from .message_kind import MessageKind
    from .message_resource_destination import MessageResource_destination
    from .message_resource_failure import MessageResource_failure
    from .message_resource_subject import MessageResource_subject
    from .message_resource_undelivered_code import MessageResource_undeliveredCode
    from .skipped_reason import SkippedReason
    from .timestamp import Timestamp

@dataclass
class MessageResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One message the Workspace sent or decided not to send, on any Channel: what asked for it, where itsdelivery is, and why it was skipped or failed. Its `deliveryState` moves as the delivery does:`pending`, then `sent`, then `delivered`, `bounced` or `undelivered`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation that sent the message; null on every other kind
    automation_id: Optional[EntityId] = None
    # When the provider first reported the message bounced
    bounced_at: Optional[Timestamp] = None
    # The Broadcast that sent the message; null on every other kind
    broadcast_id: Optional[EntityId] = None
    # True when a Test inbox took the message: it was captured and reached nobody
    captured: Optional[bool] = None
    # The delivery channel
    channel: Optional[str] = None
    # When the person first clicked a link of the message; a click made by software is not one
    clicked_at: Optional[Timestamp] = None
    # When the provider first reported a spam complaint about the message
    complained_at: Optional[Timestamp] = None
    # The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
    contact_id: Optional[EntityId] = None
    # When the send was claimed, before the provider was called
    created_at: Optional[datetime.datetime] = None
    # When the provider first reported the message delivered
    delivered_at: Optional[Timestamp] = None
    # Where the message is in its delivery
    delivery_state: Optional[MessageDeliveryState] = None
    # The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
    destination: Optional[MessageResource_destination] = None
    # What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state
    failure: Optional[MessageResource_failure] = None
    # Unique identifier
    id: Optional[str] = None
    # What asked for the message
    kind: Optional[MessageKind] = None
    # When the person first opened the message; an open made by software is not one
    opened_at: Optional[Timestamp] = None
    # When the provider accepted the message
    sent_at: Optional[Timestamp] = None
    # Why a `skipped` message was skipped; null on every other delivery state
    skipped_reason: Optional[SkippedReason] = None
    # The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
    subject: Optional[MessageResource_subject] = None
    # The Template the send referenced
    template_id: Optional[EntityId] = None
    # Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
    tracked: Optional[bool] = None
    # When the provider reported the message undelivered (SMS)
    undelivered_at: Optional[Timestamp] = None
    # The provider's error code of the undelivered report; null when it gave none
    undelivered_code: Optional[MessageResource_undeliveredCode] = None
    # When the person first opted out by a link in the message
    unsubscribed_at: Optional[Timestamp] = None
    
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
        from .message_kind import MessageKind
        from .message_resource_destination import MessageResource_destination
        from .message_resource_failure import MessageResource_failure
        from .message_resource_subject import MessageResource_subject
        from .message_resource_undelivered_code import MessageResource_undeliveredCode
        from .skipped_reason import SkippedReason
        from .timestamp import Timestamp

        from .entity_id import EntityId
        from .message_delivery_state import MessageDeliveryState
        from .message_kind import MessageKind
        from .message_resource_destination import MessageResource_destination
        from .message_resource_failure import MessageResource_failure
        from .message_resource_subject import MessageResource_subject
        from .message_resource_undelivered_code import MessageResource_undeliveredCode
        from .skipped_reason import SkippedReason
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "bouncedAt": lambda n : setattr(self, 'bounced_at', n.get_object_value(Timestamp)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_str_value()),
            "clickedAt": lambda n : setattr(self, 'clicked_at', n.get_object_value(Timestamp)),
            "complainedAt": lambda n : setattr(self, 'complained_at', n.get_object_value(Timestamp)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "deliveredAt": lambda n : setattr(self, 'delivered_at', n.get_object_value(Timestamp)),
            "deliveryState": lambda n : setattr(self, 'delivery_state', n.get_enum_value(MessageDeliveryState)),
            "destination": lambda n : setattr(self, 'destination', n.get_object_value(MessageResource_destination)),
            "failure": lambda n : setattr(self, 'failure', n.get_object_value(MessageResource_failure)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(MessageKind)),
            "openedAt": lambda n : setattr(self, 'opened_at', n.get_object_value(Timestamp)),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_object_value(Timestamp)),
            "skippedReason": lambda n : setattr(self, 'skipped_reason', n.get_enum_value(SkippedReason)),
            "subject": lambda n : setattr(self, 'subject', n.get_object_value(MessageResource_subject)),
            "templateId": lambda n : setattr(self, 'template_id', n.get_object_value(EntityId)),
            "tracked": lambda n : setattr(self, 'tracked', n.get_bool_value()),
            "undeliveredAt": lambda n : setattr(self, 'undelivered_at', n.get_object_value(Timestamp)),
            "undeliveredCode": lambda n : setattr(self, 'undelivered_code', n.get_object_value(MessageResource_undeliveredCode)),
            "unsubscribedAt": lambda n : setattr(self, 'unsubscribed_at', n.get_object_value(Timestamp)),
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
        writer.write_object_value("bouncedAt", self.bounced_at)
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_bool_value("captured", self.captured)
        writer.write_str_value("channel", self.channel)
        writer.write_object_value("clickedAt", self.clicked_at)
        writer.write_object_value("complainedAt", self.complained_at)
        writer.write_object_value("contactId", self.contact_id)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("deliveredAt", self.delivered_at)
        writer.write_enum_value("deliveryState", self.delivery_state)
        writer.write_object_value("destination", self.destination)
        writer.write_object_value("failure", self.failure)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("openedAt", self.opened_at)
        writer.write_object_value("sentAt", self.sent_at)
        writer.write_enum_value("skippedReason", self.skipped_reason)
        writer.write_object_value("subject", self.subject)
        writer.write_object_value("templateId", self.template_id)
        writer.write_bool_value("tracked", self.tracked)
        writer.write_object_value("undeliveredAt", self.undelivered_at)
        writer.write_object_value("undeliveredCode", self.undelivered_code)
        writer.write_object_value("unsubscribedAt", self.unsubscribed_at)
        writer.write_additional_data_value(self.additional_data)
    

