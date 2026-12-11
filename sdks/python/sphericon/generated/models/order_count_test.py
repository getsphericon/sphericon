from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_count_operator import EventCountOperator
    from .line_filter import LineFilter
    from .order_count_test_measure import OrderCountTest_measure

@dataclass
class OrderCountTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of how many Orders a Contact has: at least or at most `times`, over all time or within thelast `withinDays` days of their placement. "No Order in 90 days" is atMost 0 within 90 days, whicha Contact who never ordered also meets. A cancelled Order is not counted; a refunded one is, inany currency (ADR 0162).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
    line: Optional[LineFilter] = None
    # The measure property
    measure: Optional[OrderCountTest_measure] = None
    # How the count is bounded
    operator: Optional[EventCountOperator] = None
    # The bound: zero or more
    times: Optional[int] = None
    # Count only the Orders placed in the last this many days; absent counts all time
    within_days: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderCountTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderCountTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OrderCountTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_count_operator import EventCountOperator
        from .line_filter import LineFilter
        from .order_count_test_measure import OrderCountTest_measure

        from .event_count_operator import EventCountOperator
        from .line_filter import LineFilter
        from .order_count_test_measure import OrderCountTest_measure

        fields: dict[str, Callable[[Any], None]] = {
            "line": lambda n : setattr(self, 'line', n.get_object_value(LineFilter)),
            "measure": lambda n : setattr(self, 'measure', n.get_enum_value(OrderCountTest_measure)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(EventCountOperator)),
            "times": lambda n : setattr(self, 'times', n.get_int_value()),
            "withinDays": lambda n : setattr(self, 'within_days', n.get_int_value()),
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
        writer.write_enum_value("operator", self.operator)
        writer.write_int_value("times", self.times)
        writer.write_int_value("withinDays", self.within_days)
        writer.write_additional_data_value(self.additional_data)
    

