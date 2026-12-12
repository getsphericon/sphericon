from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_visitor_namespace import ContactExportVisitorNamespace

@dataclass
class ContactExportVisitor(AdditionalDataHolder, BackedModel, Parsable):
    """
    An anonymous device (visitor) bound to the contact
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Unique identifier
    id: Optional[str] = None
    # When the visitor was last seen
    last_seen_at: Optional[datetime.datetime] = None
    # Whose id it is: the tracker's or a customer data platform's
    namespace: Optional[ContactExportVisitorNamespace] = None
    # The visitor id the tracker or the platform assigned
    visitor_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportVisitor:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportVisitor
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportVisitor()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_visitor_namespace import ContactExportVisitorNamespace

        from .contact_export_visitor_namespace import ContactExportVisitorNamespace

        fields: dict[str, Callable[[Any], None]] = {
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastSeenAt": lambda n : setattr(self, 'last_seen_at', n.get_datetime_value()),
            "namespace": lambda n : setattr(self, 'namespace', n.get_enum_value(ContactExportVisitorNamespace)),
            "visitorId": lambda n : setattr(self, 'visitor_id', n.get_str_value()),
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
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("id", self.id)
        writer.write_datetime_value("lastSeenAt", self.last_seen_at)
        writer.write_enum_value("namespace", self.namespace)
        writer.write_str_value("visitorId", self.visitor_id)
        writer.write_additional_data_value(self.additional_data)
    

