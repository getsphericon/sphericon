from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .line_filter_input import LineFilterInput
    from .order_last_test_input_measure import OrderLastTestInput_measure
    from .order_last_when_input import OrderLastWhenInput

@dataclass
class OrderLastTestInput(BackedModel, Parsable):
    """
    A test of when a Contact's last Order was placed: a Contact with no Order, or only cancelledones, matches none of them (ADR 0162)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
    line: Optional[LineFilterInput] = None
    # The measure property
    measure: Optional[OrderLastTestInput_measure] = None
    # Before or after a moment, or within the last days, of the placement of the last Order
    when: Optional[OrderLastWhenInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderLastTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderLastTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OrderLastTestInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .line_filter_input import LineFilterInput
        from .order_last_test_input_measure import OrderLastTestInput_measure
        from .order_last_when_input import OrderLastWhenInput

        from .line_filter_input import LineFilterInput
        from .order_last_test_input_measure import OrderLastTestInput_measure
        from .order_last_when_input import OrderLastWhenInput

        fields: dict[str, Callable[[Any], None]] = {
            "line": lambda n : setattr(self, 'line', n.get_object_value(LineFilterInput)),
            "measure": lambda n : setattr(self, 'measure', n.get_enum_value(OrderLastTestInput_measure)),
            "when": lambda n : setattr(self, 'when', n.get_object_value(OrderLastWhenInput)),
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
        writer.write_object_value("line", self.line)
        writer.write_enum_value("measure", self.measure)
        writer.write_object_value("when", self.when)
    

