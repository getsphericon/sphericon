from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .customer_event_webhook_data_email import CustomerEventWebhookData_email
    from .customer_event_webhook_data_phone import CustomerEventWebhookData_phone
    from .customer_event_webhook_data_subject_id import CustomerEventWebhookData_subjectId
    from .customer_event_webhook_data_visitor_id import CustomerEventWebhookData_visitorId
    from .customer_event_webhook_data_visitor_namespace import CustomerEventWebhookData_visitorNamespace
    from .entity_id import EntityId
    from .json_object import JsonObject

@dataclass
class CustomerEventWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of a customer's own Event, whose `type` is its action
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Contact the Event resolved to; null for an anonymous Event
    contact_id: Optional[EntityId] = None
    # The email property
    email: Optional[CustomerEventWebhookData_email] = None
    # The phone property
    phone: Optional[CustomerEventWebhookData_phone] = None
    # The Event's properties, as they were sent
    properties: Optional[JsonObject] = None
    # The subject id the Event named
    subject_id: Optional[CustomerEventWebhookData_subjectId] = None
    # The anonymous device the Event came from
    visitor_id: Optional[CustomerEventWebhookData_visitorId] = None
    # The namespace of that visitor id; null when the Event has no visitor
    visitor_namespace: Optional[CustomerEventWebhookData_visitorNamespace] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomerEventWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomerEventWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CustomerEventWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .customer_event_webhook_data_email import CustomerEventWebhookData_email
        from .customer_event_webhook_data_phone import CustomerEventWebhookData_phone
        from .customer_event_webhook_data_subject_id import CustomerEventWebhookData_subjectId
        from .customer_event_webhook_data_visitor_id import CustomerEventWebhookData_visitorId
        from .customer_event_webhook_data_visitor_namespace import CustomerEventWebhookData_visitorNamespace
        from .entity_id import EntityId
        from .json_object import JsonObject

        from .customer_event_webhook_data_email import CustomerEventWebhookData_email
        from .customer_event_webhook_data_phone import CustomerEventWebhookData_phone
        from .customer_event_webhook_data_subject_id import CustomerEventWebhookData_subjectId
        from .customer_event_webhook_data_visitor_id import CustomerEventWebhookData_visitorId
        from .customer_event_webhook_data_visitor_namespace import CustomerEventWebhookData_visitorNamespace
        from .entity_id import EntityId
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(CustomerEventWebhookData_email)),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(CustomerEventWebhookData_phone)),
            "properties": lambda n : setattr(self, 'properties', n.get_object_value(JsonObject)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_object_value(CustomerEventWebhookData_subjectId)),
            "visitorId": lambda n : setattr(self, 'visitor_id', n.get_object_value(CustomerEventWebhookData_visitorId)),
            "visitorNamespace": lambda n : setattr(self, 'visitor_namespace', n.get_object_value(CustomerEventWebhookData_visitorNamespace)),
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
        writer.write_object_value("email", self.email)
        writer.write_object_value("phone", self.phone)
        writer.write_object_value("properties", self.properties)
        writer.write_object_value("subjectId", self.subject_id)
        writer.write_object_value("visitorId", self.visitor_id)
        writer.write_object_value("visitorNamespace", self.visitor_namespace)
        writer.write_additional_data_value(self.additional_data)
    

