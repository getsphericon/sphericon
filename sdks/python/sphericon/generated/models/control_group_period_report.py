from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .control_group_comparison import ControlGroupComparison
    from .currency_code import CurrencyCode
    from .timestamp import Timestamp

@dataclass
class ControlGroupPeriodReport(AdditionalDataHolder, BackedModel, Parsable):
    """
    One period of the Control group, from when it was set until it was reset or turned off (nullwhile it runs): the Contacts of each side and their Orders over the period, read from the OrderMovements and never stored. A Contact counts on its side from its creation, as long as it wascreated before the period ended.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Contacts in the Control group
    control_group_contacts: Optional[int] = None
    # When it ended; null for the period that runs now
    ended_at: Optional[Timestamp] = None
    # The share of the Contacts with at least one Order completed in the period, 0 to 1
    ordering_share: Optional[ControlGroupComparison] = None
    # Orders completed in the period per Contact
    orders_per_contact: Optional[ControlGroupComparison] = None
    # The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
    reporting_currency: Optional[CurrencyCode] = None
    # Every other Contact
    rest_contacts: Optional[int] = None
    # Net revenue per Contact of the Orders' Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
    revenue_per_contact: Optional[ControlGroupComparison] = None
    # The percentage of the Contacts it held back
    share: Optional[int] = None
    # When the period began
    started_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ControlGroupPeriodReport:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ControlGroupPeriodReport
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ControlGroupPeriodReport()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .control_group_comparison import ControlGroupComparison
        from .currency_code import CurrencyCode
        from .timestamp import Timestamp

        from .control_group_comparison import ControlGroupComparison
        from .currency_code import CurrencyCode
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "controlGroupContacts": lambda n : setattr(self, 'control_group_contacts', n.get_int_value()),
            "endedAt": lambda n : setattr(self, 'ended_at', n.get_object_value(Timestamp)),
            "orderingShare": lambda n : setattr(self, 'ordering_share', n.get_object_value(ControlGroupComparison)),
            "ordersPerContact": lambda n : setattr(self, 'orders_per_contact', n.get_object_value(ControlGroupComparison)),
            "reportingCurrency": lambda n : setattr(self, 'reporting_currency', n.get_object_value(CurrencyCode)),
            "restContacts": lambda n : setattr(self, 'rest_contacts', n.get_int_value()),
            "revenuePerContact": lambda n : setattr(self, 'revenue_per_contact', n.get_object_value(ControlGroupComparison)),
            "share": lambda n : setattr(self, 'share', n.get_int_value()),
            "startedAt": lambda n : setattr(self, 'started_at', n.get_datetime_value()),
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
        writer.write_int_value("controlGroupContacts", self.control_group_contacts)
        writer.write_object_value("endedAt", self.ended_at)
        writer.write_object_value("orderingShare", self.ordering_share)
        writer.write_object_value("ordersPerContact", self.orders_per_contact)
        writer.write_object_value("reportingCurrency", self.reporting_currency)
        writer.write_int_value("restContacts", self.rest_contacts)
        writer.write_object_value("revenuePerContact", self.revenue_per_contact)
        writer.write_int_value("share", self.share)
        writer.write_datetime_value("startedAt", self.started_at)
        writer.write_additional_data_value(self.additional_data)
    

