from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_erased_webhook_data_email_hash import ContactErasedWebhookData_emailHash
    from .contact_erased_webhook_data_phone_hash import ContactErasedWebhookData_phoneHash
    from .entity_id import EntityId
    from .erased_visitor import ErasedVisitor
    from .erasure_identifier_kind import ErasureIdentifierKind
    from .erasure_requester_kind import ErasureRequesterKind

@dataclass
class ContactErasedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `contact.erased` (ADR 0021): the person's keys, so the receiver erases its own copies
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The erased Contact's id, which points at nothing any more; null when no Contact matched
    contact_id: Optional[EntityId] = None
    # SHA-256 (hex) of the lowercased email address; null when there was none
    email_hash: Optional[ContactErasedWebhookData_emailHash] = None
    # What the request named the person by
    identifier_kind: Optional[ErasureIdentifierKind] = None
    # SHA-256 (hex) of the phone number; null when there was none
    phone_hash: Optional[ContactErasedWebhookData_phoneHash] = None
    # The User or API token that requested it
    requester_id: Optional[str] = None
    # Who requested the Erasure
    requester_kind: Optional[ErasureRequesterKind] = None
    # The erased Contact's subject id, or its id when it had none
    subject_id: Optional[str] = None
    # The anonymous devices erased with the person, each with the namespace its id is in
    visitors: Optional[list[ErasedVisitor]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactErasedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactErasedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactErasedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_erased_webhook_data_email_hash import ContactErasedWebhookData_emailHash
        from .contact_erased_webhook_data_phone_hash import ContactErasedWebhookData_phoneHash
        from .entity_id import EntityId
        from .erased_visitor import ErasedVisitor
        from .erasure_identifier_kind import ErasureIdentifierKind
        from .erasure_requester_kind import ErasureRequesterKind

        from .contact_erased_webhook_data_email_hash import ContactErasedWebhookData_emailHash
        from .contact_erased_webhook_data_phone_hash import ContactErasedWebhookData_phoneHash
        from .entity_id import EntityId
        from .erased_visitor import ErasedVisitor
        from .erasure_identifier_kind import ErasureIdentifierKind
        from .erasure_requester_kind import ErasureRequesterKind

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "emailHash": lambda n : setattr(self, 'email_hash', n.get_object_value(ContactErasedWebhookData_emailHash)),
            "identifierKind": lambda n : setattr(self, 'identifier_kind', n.get_enum_value(ErasureIdentifierKind)),
            "phoneHash": lambda n : setattr(self, 'phone_hash', n.get_object_value(ContactErasedWebhookData_phoneHash)),
            "requesterId": lambda n : setattr(self, 'requester_id', n.get_str_value()),
            "requesterKind": lambda n : setattr(self, 'requester_kind', n.get_enum_value(ErasureRequesterKind)),
            "subjectId": lambda n : setattr(self, 'subject_id', n.get_str_value()),
            "visitors": lambda n : setattr(self, 'visitors', n.get_collection_of_object_values(ErasedVisitor)),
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
        writer.write_object_value("emailHash", self.email_hash)
        writer.write_enum_value("identifierKind", self.identifier_kind)
        writer.write_object_value("phoneHash", self.phone_hash)
        writer.write_str_value("requesterId", self.requester_id)
        writer.write_enum_value("requesterKind", self.requester_kind)
        writer.write_str_value("subjectId", self.subject_id)
        writer.write_collection_of_object_values("visitors", self.visitors)
        writer.write_additional_data_value(self.additional_data)
    

