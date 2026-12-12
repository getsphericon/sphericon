from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .order_count_test_input import OrderCountTestInput
    from .order_last_test_input import OrderLastTestInput
    from .order_revenue_test_input import OrderRevenueTestInput

@dataclass
class OrderTestInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes OrderCountTestInput, OrderLastTestInput, OrderRevenueTestInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type OrderCountTestInput
    order_count_test_input: Optional[OrderCountTestInput] = None
    # Composed type representation for type OrderLastTestInput
    order_last_test_input: Optional[OrderLastTestInput] = None
    # Composed type representation for type OrderRevenueTestInput
    order_revenue_test_input: Optional[OrderRevenueTestInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("measure")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = OrderTestInput()
        if mapping_value and mapping_value.casefold() == "count".casefold():
            from .order_count_test_input import OrderCountTestInput

            result.order_count_test_input = OrderCountTestInput()
        elif mapping_value and mapping_value.casefold() == "last".casefold():
            from .order_last_test_input import OrderLastTestInput

            result.order_last_test_input = OrderLastTestInput()
        elif mapping_value and mapping_value.casefold() == "revenue".casefold():
            from .order_revenue_test_input import OrderRevenueTestInput

            result.order_revenue_test_input = OrderRevenueTestInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .order_count_test_input import OrderCountTestInput
        from .order_last_test_input import OrderLastTestInput
        from .order_revenue_test_input import OrderRevenueTestInput

        if self.order_count_test_input:
            return self.order_count_test_input.get_field_deserializers()
        if self.order_last_test_input:
            return self.order_last_test_input.get_field_deserializers()
        if self.order_revenue_test_input:
            return self.order_revenue_test_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.order_count_test_input is not None:
            writer.write_object_value(None, self.order_count_test_input)
        elif self.order_last_test_input is not None:
            writer.write_object_value(None, self.order_last_test_input)
        elif self.order_revenue_test_input is not None:
            writer.write_object_value(None, self.order_revenue_test_input)
    

