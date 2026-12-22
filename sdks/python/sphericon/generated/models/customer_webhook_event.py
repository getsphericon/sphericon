from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .customer_event_webhook_data import CustomerEventWebhookData
    from .customer_webhook_event_subject import CustomerWebhookEvent_subject
    from .entity_id import EntityId

@dataclass
class CustomerWebhookEvent(AdditionalDataHolder, BackedModel, Parsable):
    """
    A customer's own Event: its `type` is the action the customer sent, never one of a System event's namespaces
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Contact the event is about; null for an anonymous Event and for an event about no Contact
    contact_id: Optional[EntityId] = None
    # What happened, shaped by `type`
    data: Optional[CustomerEventWebhookData] = None
    # The delivery's id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
    id: Optional[str] = None
    # When the event happened
    occurred_at: Optional[datetime.datetime] = None
    # The subject the Event names (an email address or the customer's subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
    subject: Optional[CustomerWebhookEvent_subject] = None
    # The event type: a System event's action, an operational subscription, or a customer's own action
    type: Optional[str] = None
    # The Workspace the event belongs to
    workspace_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomerWebhookEvent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomerWebhookEvent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CustomerWebhookEvent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .customer_event_webhook_data import CustomerEventWebhookData
        from .customer_webhook_event_subject import CustomerWebhookEvent_subject
        from .entity_id import EntityId

        from .customer_event_webhook_data import CustomerEventWebhookData
        from .customer_webhook_event_subject import CustomerWebhookEvent_subject
        from .entity_id import EntityId

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "data": lambda n : setattr(self, 'data', n.get_object_value(CustomerEventWebhookData)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "subject": lambda n : setattr(self, 'subject', n.get_object_value(CustomerWebhookEvent_subject)),
            "type": lambda n : setattr(self, 'type', n.get_str_value()),
            "workspaceId": lambda n : setattr(self, 'workspace_id', n.get_str_value()),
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
        writer.write_object_value("contactId", self.contact_id)
        writer.write_object_value("data", self.data)
        writer.write_str_value("id", self.id)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_object_value("subject", self.subject)
        writer.write_str_value("type", self.type)
        writer.write_str_value("workspaceId", self.workspace_id)
        writer.write_additional_data_value(self.additional_data)
    

