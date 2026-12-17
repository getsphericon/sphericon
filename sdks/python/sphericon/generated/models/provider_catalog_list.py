from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .provider_catalog_entry import ProviderCatalogEntry

@dataclass
class ProviderCatalogList(AdditionalDataHolder, BackedModel, Parsable):
    """
    The answer of a list that is a bounded set (an Instance catalog, an aggregate with a row perSending domain): every item in one response, no `nextCursor` and no total (ADR 0222).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every item of the set
    items: Optional[list[ProviderCatalogEntry]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProviderCatalogList:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProviderCatalogList
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProviderCatalogList()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .provider_catalog_entry import ProviderCatalogEntry

        from .provider_catalog_entry import ProviderCatalogEntry

        fields: dict[str, Callable[[Any], None]] = {
            "items": lambda n : setattr(self, 'items', n.get_collection_of_object_values(ProviderCatalogEntry)),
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
        writer.write_collection_of_object_values("items", self.items)
        writer.write_additional_data_value(self.additional_data)
    

