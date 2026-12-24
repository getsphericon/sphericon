from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .analytics_telegram_figures import AnalyticsTelegramFigures
    from .analytics_telegram_row_channel import AnalyticsTelegramRow_channel
    from .revenue_per_recipient import RevenuePerRecipient

@dataclass
class AnalyticsTelegramRow(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The channel property
    channel: Optional[AnalyticsTelegramRow_channel] = None
    # Telegram over some Report days. Telegram reports no delivery and no opens.
    current: Optional[AnalyticsTelegramFigures] = None
    # Telegram over some Report days. Telegram reports no delivery and no opens.
    previous: Optional[AnalyticsTelegramFigures] = None
    # The same of the messages sent in the period before
    previous_revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # Contacts a marketing Broadcast on the Channel would reach now
    reachable: Optional[int] = None
    # What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
    revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # The period by `interval`, oldest first; absent without `interval`
    series: Optional[list[AnalyticsTelegramFigures]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AnalyticsTelegramRow:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AnalyticsTelegramRow
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AnalyticsTelegramRow()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .analytics_telegram_figures import AnalyticsTelegramFigures
        from .analytics_telegram_row_channel import AnalyticsTelegramRow_channel
        from .revenue_per_recipient import RevenuePerRecipient

        from .analytics_telegram_figures import AnalyticsTelegramFigures
        from .analytics_telegram_row_channel import AnalyticsTelegramRow_channel
        from .revenue_per_recipient import RevenuePerRecipient

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(AnalyticsTelegramRow_channel)),
            "current": lambda n : setattr(self, 'current', n.get_object_value(AnalyticsTelegramFigures)),
            "previous": lambda n : setattr(self, 'previous', n.get_object_value(AnalyticsTelegramFigures)),
            "previousRevenuePerRecipient": lambda n : setattr(self, 'previous_revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "reachable": lambda n : setattr(self, 'reachable', n.get_int_value()),
            "revenuePerRecipient": lambda n : setattr(self, 'revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "series": lambda n : setattr(self, 'series', n.get_collection_of_object_values(AnalyticsTelegramFigures)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("current", self.current)
        writer.write_object_value("previous", self.previous)
        writer.write_object_value("previousRevenuePerRecipient", self.previous_revenue_per_recipient)
        writer.write_int_value("reachable", self.reachable)
        writer.write_object_value("revenuePerRecipient", self.revenue_per_recipient)
        writer.write_collection_of_object_values("series", self.series)
        writer.write_additional_data_value(self.additional_data)
    

