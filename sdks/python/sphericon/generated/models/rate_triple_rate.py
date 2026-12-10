from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rate_triple_rate_member1 import RateTriple_rateMember1

@dataclass
class RateTriple_rate(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes float, RateTriple_rateMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type float
    double: Optional[float] = None
    # Composed type representation for type RateTriple_rateMember1
    rate_triple_rate_member1: Optional[RateTriple_rateMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RateTriple_rate:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RateTriple_rate
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = RateTriple_rate()
        if double_value := parse_node.get_float_value():
            result.double = double_value
        else:
            from .rate_triple_rate_member1 import RateTriple_rateMember1

            result.rate_triple_rate_member1 = RateTriple_rateMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rate_triple_rate_member1 import RateTriple_rateMember1

        if self.rate_triple_rate_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.rate_triple_rate_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.double:
            writer.write_float_value(None, self.double)
        else:
            writer.write_object_value(None, self.rate_triple_rate_member1)
    

