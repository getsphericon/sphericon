from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .abuse_metric import AbuseMetric

@dataclass
class AbuseWarning(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Sending domain over a limit of the deliverability warning (ADR 0273): at least 10 hardbounces that are at least 5% of what it sent, or a Complaint rate of 0.1% where it is defined,over the last 7 days. Computed live, never stored.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The hard bounces, or the complaints, behind the rate
    count: Optional[int] = None
    # The Sending domain over the limit
    domain: Optional[str] = None
    # Which rate is over
    metric: Optional[AbuseMetric] = None
    # The rate, 0–1
    rate: Optional[float] = None
    # What the rate is over: the messages sent, or the deliveries to the Mailbox providers thatreport complaints
    total: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AbuseWarning:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AbuseWarning
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AbuseWarning()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .abuse_metric import AbuseMetric

        from .abuse_metric import AbuseMetric

        fields: dict[str, Callable[[Any], None]] = {
            "count": lambda n : setattr(self, 'count', n.get_int_value()),
            "domain": lambda n : setattr(self, 'domain', n.get_str_value()),
            "metric": lambda n : setattr(self, 'metric', n.get_enum_value(AbuseMetric)),
            "rate": lambda n : setattr(self, 'rate', n.get_float_value()),
            "total": lambda n : setattr(self, 'total', n.get_int_value()),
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
        writer.write_int_value("count", self.count)
        writer.write_str_value("domain", self.domain)
        writer.write_enum_value("metric", self.metric)
        writer.write_float_value("rate", self.rate)
        writer.write_int_value("total", self.total)
        writer.write_additional_data_value(self.additional_data)
    

