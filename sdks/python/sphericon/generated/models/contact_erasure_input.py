from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .visitor_namespace import VisitorNamespace

@dataclass
class ContactErasureInput(BackedModel, Parsable):
    """
    The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The email address to erase (also anonymizes delivery records to an address that never had a contact)
    email: Optional[str] = None
    # The contact's id
    id: Optional[str] = None
    # The anonymous visitor id to erase: an anonymous visitor and its events
    visitor_id: Optional[str] = None
    # Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
    visitor_namespace: Optional[VisitorNamespace] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactErasureInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactErasureInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactErasureInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .visitor_namespace import VisitorNamespace

        from .visitor_namespace import VisitorNamespace

        fields: dict[str, Callable[[Any], None]] = {
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "visitorId": lambda n : setattr(self, 'visitor_id', n.get_str_value()),
            "visitorNamespace": lambda n : setattr(self, 'visitor_namespace', n.get_enum_value(VisitorNamespace)),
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
        writer.write_str_value("email", self.email)
        writer.write_str_value("id", self.id)
        writer.write_str_value("visitorId", self.visitor_id)
        writer.write_enum_value("visitorNamespace", self.visitor_namespace)
    

