from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .currency_code import CurrencyCode

@dataclass
class MessageRevenue(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Orders credited to one Broadcast or Automation and the net revenue of their Movements(ADR 0064), in the Reporting currency, read from the Movements and never stored: a refundlowers `amount` on its own day. Orders in another currency are counted in neither field.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Net revenue of those Orders, in the minor unit of the Reporting currency (cents for USD)
    amount: Optional[int] = None
    # Orders completed that are credited to it, in the Reporting currency
    orders: Optional[int] = None
    # The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
    reporting_currency: Optional[CurrencyCode] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MessageRevenue:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MessageRevenue
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MessageRevenue()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .currency_code import CurrencyCode

        from .currency_code import CurrencyCode

        fields: dict[str, Callable[[Any], None]] = {
            "amount": lambda n : setattr(self, 'amount', n.get_int_value()),
            "orders": lambda n : setattr(self, 'orders', n.get_int_value()),
            "reportingCurrency": lambda n : setattr(self, 'reporting_currency', n.get_object_value(CurrencyCode)),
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
        writer.write_int_value("orders", self.orders)
        writer.write_object_value("reportingCurrency", self.reporting_currency)
        writer.write_additional_data_value(self.additional_data)
    

