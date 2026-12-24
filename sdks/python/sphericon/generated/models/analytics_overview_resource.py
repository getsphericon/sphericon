from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .analytics_channel import AnalyticsChannel
    from .analytics_contacts import AnalyticsContacts
    from .analytics_days import AnalyticsDays
    from .analytics_revenue import AnalyticsRevenue

@dataclass
class AnalyticsOverviewResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The results of the whole Workspace over a period and over the one before it (ADR 0370)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The moment the figures are of. A period that ends today holds a day that is not over.
    as_of: Optional[datetime.datetime] = None
    # A row for each Channel the Workspace can send on, or sent on in either period
    channels: Optional[list[AnalyticsChannel]] = None
    # The Contacts of the Workspace
    contacts: Optional[AnalyticsContacts] = None
    # The period asked for
    period: Optional[AnalyticsDays] = None
    # As many Report days just before it: each `previous`
    previous_period: Optional[AnalyticsDays] = None
    # Revenue of the whole Workspace
    revenue: Optional[AnalyticsRevenue] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AnalyticsOverviewResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AnalyticsOverviewResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AnalyticsOverviewResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .analytics_channel import AnalyticsChannel
        from .analytics_contacts import AnalyticsContacts
        from .analytics_days import AnalyticsDays
        from .analytics_revenue import AnalyticsRevenue

        from .analytics_channel import AnalyticsChannel
        from .analytics_contacts import AnalyticsContacts
        from .analytics_days import AnalyticsDays
        from .analytics_revenue import AnalyticsRevenue

        fields: dict[str, Callable[[Any], None]] = {
            "asOf": lambda n : setattr(self, 'as_of', n.get_datetime_value()),
            "channels": lambda n : setattr(self, 'channels', n.get_collection_of_object_values(AnalyticsChannel)),
            "contacts": lambda n : setattr(self, 'contacts', n.get_object_value(AnalyticsContacts)),
            "period": lambda n : setattr(self, 'period', n.get_object_value(AnalyticsDays)),
            "previousPeriod": lambda n : setattr(self, 'previous_period', n.get_object_value(AnalyticsDays)),
            "revenue": lambda n : setattr(self, 'revenue', n.get_object_value(AnalyticsRevenue)),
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
        writer.write_datetime_value("asOf", self.as_of)
        writer.write_collection_of_object_values("channels", self.channels)
        writer.write_object_value("contacts", self.contacts)
        writer.write_object_value("period", self.period)
        writer.write_object_value("previousPeriod", self.previous_period)
        writer.write_object_value("revenue", self.revenue)
        writer.write_additional_data_value(self.additional_data)
    

