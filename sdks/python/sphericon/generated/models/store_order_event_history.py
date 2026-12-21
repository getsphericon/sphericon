from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .store_order_event import StoreOrderEvent

@dataclass
class StoreOrderEventHistory(AdditionalDataHolder, BackedModel, Parsable):
    """
    A page of a list read by number, with the exact totals of the list. A page past the last onehas no `items` and the same totals. Its query carries TypeSpec's page-number paging decorators,so an operation marked `@list` that answers it and spreads `NumberedQuery` is one an SDK generatorcan page through.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The items of the page, in the order of the list
    items: Optional[list[StoreOrderEvent]] = None
    # How many items the whole list holds, whatever the page
    total_items: Optional[int] = None
    # How many pages the list holds at this `pageSize`; 0 for an empty list
    total_pages: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> StoreOrderEventHistory:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: StoreOrderEventHistory
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return StoreOrderEventHistory()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .store_order_event import StoreOrderEvent

        from .store_order_event import StoreOrderEvent

        fields: dict[str, Callable[[Any], None]] = {
            "items": lambda n : setattr(self, 'items', n.get_collection_of_object_values(StoreOrderEvent)),
            "totalItems": lambda n : setattr(self, 'total_items', n.get_int_value()),
            "totalPages": lambda n : setattr(self, 'total_pages', n.get_int_value()),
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
        writer.write_int_value("totalItems", self.total_items)
        writer.write_int_value("totalPages", self.total_pages)
        writer.write_additional_data_value(self.additional_data)
    

