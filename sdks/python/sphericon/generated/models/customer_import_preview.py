from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .customer_import_field import CustomerImportField
    from .customer_import_settings import CustomerImportSettings

@dataclass
class CustomerImportPreview(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The fields property
    fields: Optional[list[CustomerImportField]] = None
    # The nextPageToken property
    next_page_token: Optional[str] = None
    # Selection and saved progress of a Connection's customer Import stream.
    settings: Optional[CustomerImportSettings] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomerImportPreview:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomerImportPreview
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CustomerImportPreview()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .customer_import_field import CustomerImportField
        from .customer_import_settings import CustomerImportSettings

        from .customer_import_field import CustomerImportField
        from .customer_import_settings import CustomerImportSettings

        fields: dict[str, Callable[[Any], None]] = {
            "fields": lambda n : setattr(self, 'fields', n.get_collection_of_object_values(CustomerImportField)),
            "nextPageToken": lambda n : setattr(self, 'next_page_token', n.get_str_value()),
            "settings": lambda n : setattr(self, 'settings', n.get_object_value(CustomerImportSettings)),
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
        writer.write_collection_of_object_values("fields", self.fields)
        writer.write_str_value("nextPageToken", self.next_page_token)
        writer.write_object_value("settings", self.settings)
        writer.write_additional_data_value(self.additional_data)
    

