from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .upsert_contact_input import UpsertContactInput

@dataclass
class UpsertContactsInput(BackedModel, Parsable):
    """
    Request body for upserting contacts in batch
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Contacts to upsert, at most 1000
    contacts: Optional[list[UpsertContactInput]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpsertContactsInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpsertContactsInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpsertContactsInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .upsert_contact_input import UpsertContactInput

        from .upsert_contact_input import UpsertContactInput

        fields: dict[str, Callable[[Any], None]] = {
            "contacts": lambda n : setattr(self, 'contacts', n.get_collection_of_object_values(UpsertContactInput)),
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
        writer.write_collection_of_object_values("contacts", self.contacts)
    

