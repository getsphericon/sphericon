from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_state_channel import ChannelStateChannel
    from .entity_id import EntityId
    from .event_resource_email import EventResource_email
    from .event_resource_phone import EventResource_phone
    from .json_object import JsonObject

@dataclass
class EventResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One Event of the Event log: what happened, to whom and when. What happened never changes. An anonymous Event is linked to its Contact once the person is identified, and an Erasure of the Contact deletes the Event or, for most System events, keeps it without the Contact, the addresses, the references and the personal properties. A Connection records a store's order as the order Events too: `Order Completed`, `Order Updated` for a change of the purchase, `Order Refunded` for each refund and `Order Cancelled`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own
    action: Optional[str] = None
    # The Automation the Event is about: an Enrollment's, or the one whose message it is about; null on every other Event, and once the Contact is erased
    automation_id: Optional[EntityId] = None
    # The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
    broadcast_id: Optional[EntityId] = None
    # The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
    channel: Optional[ChannelStateChannel] = None
    # The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
    contact_id: Optional[EntityId] = None
    # When the Event was recorded
    created_at: Optional[datetime.datetime] = None
    # The email address the Event arrived with; null when it had none, and once the Contact is erased
    email: Optional[EventResource_email] = None
    # Unique identifier
    id: Optional[str] = None
    # Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
    machine: Optional[bool] = None
    # When the Event happened: the time the source gave, or when it was published if it gave none
    occurred_at: Optional[datetime.datetime] = None
    # The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
    phone: Optional[EventResource_phone] = None
    # The Event's properties; null when it has none. A number of more than 15 digits is rounded
    properties: Optional[JsonObject] = None
    # The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
    subject_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state_channel import ChannelStateChannel
        from .entity_id import EntityId
        from .event_resource_email import EventResource_email
        from .event_resource_phone import EventResource_phone
        from .json_object import JsonObject

        from .channel_state_channel import ChannelStateChannel
        from .entity_id import EntityId
        from .event_resource_email import EventResource_email
        from .event_resource_phone import EventResource_phone
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_str_value()),
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(EventResource_email)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "machine": lambda n : setattr(self, 'machine', n.get_bool_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(EventResource_phone)),
            "properties": lambda n : setattr(self, 'properties', n.get_object_value(JsonObject)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_str_value()),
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
        writer.write_str_value("action", self.action)
        writer.write_object_value("automationId", self.automation_id)
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("contactId", self.contact_id)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("email", self.email)
        writer.write_str_value("id", self.id)
        writer.write_bool_value("machine", self.machine)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_object_value("phone", self.phone)
        writer.write_object_value("properties", self.properties)
        writer.write_str_value("subjectId", self.subject_id)
        writer.write_additional_data_value(self.additional_data)
    

