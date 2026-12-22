from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_tag_webhook_data_email import ContactTagWebhookData_email

@dataclass
class ContactTagWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `contact.tagged` and `contact.untagged`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The email property
    email: Optional[ContactTagWebhookData_email] = None
    # The Tag's name
    tag: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactTagWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactTagWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactTagWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_tag_webhook_data_email import ContactTagWebhookData_email

        from .contact_tag_webhook_data_email import ContactTagWebhookData_email

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(ContactTagWebhookData_email)),
            "tag": lambda n : setattr(self, 'tag', n.get_str_value()),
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
        writer.write_str_value("contactId", self.contact_id)
        writer.write_object_value("email", self.email)
        writer.write_str_value("tag", self.tag)
        writer.write_additional_data_value(self.additional_data)
    

