from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .currency_code import CurrencyCode
    from .revenue_per_recipient_value import RevenuePerRecipient_value
    from .timestamp import Timestamp

@dataclass
class RevenuePerRecipient(AdditionalDataHolder, BackedModel, Parsable):
    """
    Revenue per recipient (ADR 0191): the attributed revenue of a set of messages over its trackedmessages, in the Reporting currency. A message sent untracked, or whose tracking was withdrawnsince, counts on neither side, and an Order in another currency in no sum. A credit of a messagewhose tracking the Workspace's default withdrew stays in the attributed revenue(`MessageRevenue`) but not in `amount`, so `amount` equals the attributed revenue only while nowithdrawn message holds a credit, and is never above it. It is revenue per tracked message, notper Contact: a Contact who received two messages counts twice.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency
    amount: Optional[int] = None
    # When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked.
    credit_closes_at: Optional[Timestamp] = None
    # The Reporting currency, null until the first order or an owner or admin sets it
    reporting_currency: Optional[CurrencyCode] = None
    # The messages that went out tracked and whose tracking was not withdrawn since, the denominator
    tracked_messages: Optional[int] = None
    # `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message
    value: Optional[RevenuePerRecipient_value] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RevenuePerRecipient:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RevenuePerRecipient
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RevenuePerRecipient()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .currency_code import CurrencyCode
        from .revenue_per_recipient_value import RevenuePerRecipient_value
        from .timestamp import Timestamp

        from .currency_code import CurrencyCode
        from .revenue_per_recipient_value import RevenuePerRecipient_value
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "amount": lambda n : setattr(self, 'amount', n.get_int_value()),
            "creditClosesAt": lambda n : setattr(self, 'credit_closes_at', n.get_object_value(Timestamp)),
            "reportingCurrency": lambda n : setattr(self, 'reporting_currency', n.get_object_value(CurrencyCode)),
            "trackedMessages": lambda n : setattr(self, 'tracked_messages', n.get_int_value()),
            "value": lambda n : setattr(self, 'value', n.get_object_value(RevenuePerRecipient_value)),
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
        writer.write_object_value("creditClosesAt", self.credit_closes_at)
        writer.write_object_value("reportingCurrency", self.reporting_currency)
        writer.write_int_value("trackedMessages", self.tracked_messages)
        writer.write_object_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

