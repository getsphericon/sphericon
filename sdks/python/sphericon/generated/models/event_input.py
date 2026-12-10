from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_input_properties import EventInput_properties

@dataclass
class EventInput(BackedModel, Parsable):
    """
    Event payload
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Customer Event action. System events and Instance activity actions are reserved.
    action: Optional[str] = None
    # Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by order_id, and an Order Refunded with arefund_id matches by order_id and refund_id, even without a clientEventId. A repeatedfinancial identity must agree on the Order, action, amount, currency and any refund_id.An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
    client_event_id: Optional[str] = None
    # Email address associated with the event
    email: Optional[str] = None
    # Event occurrence timestamp
    occurred_at: Optional[str] = None
    # Phone number associated with the event
    phone: Optional[str] = None
    # Event properties
    properties: Optional[EventInput_properties] = None
    # Canonical subject identifier
    subject_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EventInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_input_properties import EventInput_properties

        from .event_input_properties import EventInput_properties

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_str_value()),
            "clientEventId": lambda n : setattr(self, 'client_event_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_str_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
            "properties": lambda n : setattr(self, 'properties', n.get_object_value(EventInput_properties)),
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
        writer.write_str_value("clientEventId", self.client_event_id)
        writer.write_str_value("email", self.email)
        writer.write_str_value("occurredAt", self.occurred_at)
        writer.write_str_value("phone", self.phone)
        writer.write_object_value("properties", self.properties)
        writer.write_str_value("subjectId", self.subject_id)
    

