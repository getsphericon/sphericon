from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_event_email import ContactExportEvent_email
    from .contact_export_event_phone import ContactExportEvent_phone
    from .contact_export_event_source_id import ContactExportEvent_sourceId
    from .contact_export_event_visitor_id import ContactExportEvent_visitorId
    from .contact_export_event_visitor_namespace import ContactExportEvent_visitorNamespace
    from .json_object import JsonObject

@dataclass
class ContactExportEvent(AdditionalDataHolder, BackedModel, Parsable):
    """
    An event tracked for the contact or its visitors
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Event action
    action: Optional[str] = None
    # Whether the event was loaded as history rather than tracked live
    backfill: Optional[bool] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Email address associated with the event
    email: Optional[ContactExportEvent_email] = None
    # Unique identifier
    id: Optional[str] = None
    # When the event happened: the time the source gave, or when it was published if it gave none
    occurred_at: Optional[datetime.datetime] = None
    # Phone number associated with the event
    phone: Optional[ContactExportEvent_phone] = None
    # Event properties
    properties: Optional[JsonObject] = None
    # Source identifier
    source_id: Optional[ContactExportEvent_sourceId] = None
    # Canonical subject identifier
    subject_id: Optional[str] = None
    # Visitor id the event was tracked under
    visitor_id: Optional[ContactExportEvent_visitorId] = None
    # The namespace of that visitor id; null when the event has no visitor
    visitor_namespace: Optional[ContactExportEvent_visitorNamespace] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportEvent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportEvent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportEvent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_event_email import ContactExportEvent_email
        from .contact_export_event_phone import ContactExportEvent_phone
        from .contact_export_event_source_id import ContactExportEvent_sourceId
        from .contact_export_event_visitor_id import ContactExportEvent_visitorId
        from .contact_export_event_visitor_namespace import ContactExportEvent_visitorNamespace
        from .json_object import JsonObject

        from .contact_export_event_email import ContactExportEvent_email
        from .contact_export_event_phone import ContactExportEvent_phone
        from .contact_export_event_source_id import ContactExportEvent_sourceId
        from .contact_export_event_visitor_id import ContactExportEvent_visitorId
        from .contact_export_event_visitor_namespace import ContactExportEvent_visitorNamespace
        from .json_object import JsonObject

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_str_value()),
            "backfill": lambda n : setattr(self, 'backfill', n.get_bool_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(ContactExportEvent_email)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(ContactExportEvent_phone)),
            "properties": lambda n : setattr(self, 'properties', n.get_object_value(JsonObject)),
            "sourceId": lambda n : setattr(self, 'source_id', n.get_object_value(ContactExportEvent_sourceId)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_str_value()),
            "visitorId": lambda n : setattr(self, 'visitor_id', n.get_object_value(ContactExportEvent_visitorId)),
            "visitorNamespace": lambda n : setattr(self, 'visitor_namespace', n.get_object_value(ContactExportEvent_visitorNamespace)),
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
        writer.write_bool_value("backfill", self.backfill)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("email", self.email)
        writer.write_str_value("id", self.id)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_object_value("phone", self.phone)
        writer.write_object_value("properties", self.properties)
        writer.write_object_value("sourceId", self.source_id)
        writer.write_str_value("subjectId", self.subject_id)
        writer.write_object_value("visitorId", self.visitor_id)
        writer.write_object_value("visitorNamespace", self.visitor_namespace)
        writer.write_additional_data_value(self.additional_data)
    

