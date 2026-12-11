from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_count_operator import EventCountOperator
    from .line_filter import LineFilter
    from .order_revenue_test_measure import OrderRevenueTest_measure

@dataclass
class OrderRevenueTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of the net revenue of a Contact's Orders in one currency: at least or at most `amount`,over all time or within the last `withinDays` days of their placement. It sums the net revenue ofthe Orders in `currency` only, which an Order's refunds and cancellation already lower, a refundmade after the window included; nothing is converted, and the Workspace's reporting currency isnot read (ADR 0162).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The bound in the minor unit of `currency` (cents for USD, whole yen for JPY): zero or more
    amount: Optional[int] = None
    # The currency of the Orders summed and of the bound
    currency: Optional[str] = None
    # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the revenue is the whole net revenue of the Orders that pass, never the lines' amounts.
    line: Optional[LineFilter] = None
    # The measure property
    measure: Optional[OrderRevenueTest_measure] = None
    # How the revenue is bounded
    operator: Optional[EventCountOperator] = None
    # Sum only the Orders placed in the last this many days; absent sums all time
    within_days: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OrderRevenueTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OrderRevenueTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OrderRevenueTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_count_operator import EventCountOperator
        from .line_filter import LineFilter
        from .order_revenue_test_measure import OrderRevenueTest_measure

        from .event_count_operator import EventCountOperator
        from .line_filter import LineFilter
        from .order_revenue_test_measure import OrderRevenueTest_measure

        fields: dict[str, Callable[[Any], None]] = {
            "amount": lambda n : setattr(self, 'amount', n.get_int_value()),
            "currency": lambda n : setattr(self, 'currency', n.get_str_value()),
            "line": lambda n : setattr(self, 'line', n.get_object_value(LineFilter)),
            "measure": lambda n : setattr(self, 'measure', n.get_enum_value(OrderRevenueTest_measure)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(EventCountOperator)),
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
        writer.write_int_value("amount", self.amount)
        writer.write_str_value("currency", self.currency)
        writer.write_object_value("line", self.line)
        writer.write_enum_value("measure", self.measure)
        writer.write_enum_value("operator", self.operator)
        writer.write_int_value("withinDays", self.within_days)
        writer.write_additional_data_value(self.additional_data)
    

