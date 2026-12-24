from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AnalyticsRevenueFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The part of `orders` credited to a Broadcast or an Automation
    attributed_orders: Optional[int] = None
    # The part of `revenue` from Orders credited to a click of a Broadcast's or an Automation's message
    attributed_revenue: Optional[int] = None
    # The first Report day, `YYYY-MM-DD`
    from_: Optional[str] = None
    # Orders completed
    orders: Optional[int] = None
    # Net revenue of every Order, whether or not a message led to it
    revenue: Optional[int] = None
    # The last Report day, included
    to: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AnalyticsRevenueFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AnalyticsRevenueFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AnalyticsRevenueFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "attributedOrders": lambda n : setattr(self, 'attributed_orders', n.get_int_value()),
            "attributedRevenue": lambda n : setattr(self, 'attributed_revenue', n.get_int_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "orders": lambda n : setattr(self, 'orders', n.get_int_value()),
            "revenue": lambda n : setattr(self, 'revenue', n.get_int_value()),
            "to": lambda n : setattr(self, 'to', n.get_str_value()),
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
        writer.write_int_value("attributedOrders", self.attributed_orders)
        writer.write_int_value("attributedRevenue", self.attributed_revenue)
        writer.write_str_value("from", self.from_)
        writer.write_int_value("orders", self.orders)
        writer.write_int_value("revenue", self.revenue)
        writer.write_str_value("to", self.to)
        writer.write_additional_data_value(self.additional_data)
    

