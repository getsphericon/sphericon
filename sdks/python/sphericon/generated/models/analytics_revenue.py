from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .analytics_revenue_figures import AnalyticsRevenueFigures
    from .currency_code import CurrencyCode

@dataclass
class AnalyticsRevenue(AdditionalDataHolder, BackedModel, Parsable):
    """
    Revenue of the whole Workspace
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
    current: Optional[AnalyticsRevenueFigures] = None
    # The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
    previous: Optional[AnalyticsRevenueFigures] = None
    # The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
    reporting_currency: Optional[CurrencyCode] = None
    # The period by `interval`, oldest first; absent without `interval`
    series: Optional[list[AnalyticsRevenueFigures]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AnalyticsRevenue:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AnalyticsRevenue
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AnalyticsRevenue()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .analytics_revenue_figures import AnalyticsRevenueFigures
        from .currency_code import CurrencyCode

        from .analytics_revenue_figures import AnalyticsRevenueFigures
        from .currency_code import CurrencyCode

        fields: dict[str, Callable[[Any], None]] = {
            "current": lambda n : setattr(self, 'current', n.get_object_value(AnalyticsRevenueFigures)),
            "previous": lambda n : setattr(self, 'previous', n.get_object_value(AnalyticsRevenueFigures)),
            "reportingCurrency": lambda n : setattr(self, 'reporting_currency', n.get_object_value(CurrencyCode)),
            "series": lambda n : setattr(self, 'series', n.get_collection_of_object_values(AnalyticsRevenueFigures)),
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
        writer.write_object_value("current", self.current)
        writer.write_object_value("previous", self.previous)
        writer.write_object_value("reportingCurrency", self.reporting_currency)
        writer.write_collection_of_object_values("series", self.series)
        writer.write_additional_data_value(self.additional_data)
    

