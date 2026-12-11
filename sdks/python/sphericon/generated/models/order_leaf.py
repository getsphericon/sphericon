from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .order_leaf_kind import OrderLeaf_kind
    from .order_test import OrderTest

@dataclass
class OrderLeaf(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a Contact's Orders (ADR 0162): how many they placed, the net revenue of those in a currency, or when the last one was placed.The window and the last one read an Order's placement time, the source time of its`Order Completed`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[OrderLeaf_kind] = None
    # What it measures and the bound
    test: Optional[OrderTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderLeaf:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderLeaf
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OrderLeaf()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .order_leaf_kind import OrderLeaf_kind
        from .order_test import OrderTest

        from .order_leaf_kind import OrderLeaf_kind
        from .order_test import OrderTest

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(OrderLeaf_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(OrderTest)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("test", self.test)
        writer.write_additional_data_value(self.additional_data)
    

