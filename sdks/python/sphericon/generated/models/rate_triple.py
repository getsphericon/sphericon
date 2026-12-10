from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rate_triple_rate import RateTriple_rate

@dataclass
class RateTriple(AdditionalDataHolder, BackedModel, Parsable):
    """
    A rate as the (numerator, denominator, rate) triple (ADR 0011). The rate is null when it isundefined: when the denominator is zero, and for the Complaint rate while its denominator isunder the volume floor (ADR 0185). An undefined rate is never reported as 0; the counts alwaysshow.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The population the rate is over
    denominator: Optional[int] = None
    # Events counted against the rate
    numerator: Optional[int] = None
    # numerator / denominator, null when the rate is undefined, never reported as 0
    rate: Optional[RateTriple_rate] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RateTriple:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RateTriple
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RateTriple()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rate_triple_rate import RateTriple_rate

        from .rate_triple_rate import RateTriple_rate

        fields: dict[str, Callable[[Any], None]] = {
            "denominator": lambda n : setattr(self, 'denominator', n.get_int_value()),
            "numerator": lambda n : setattr(self, 'numerator', n.get_int_value()),
            "rate": lambda n : setattr(self, 'rate', n.get_object_value(RateTriple_rate)),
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
        writer.write_int_value("denominator", self.denominator)
        writer.write_int_value("numerator", self.numerator)
        writer.write_object_value("rate", self.rate)
        writer.write_additional_data_value(self.additional_data)
    

