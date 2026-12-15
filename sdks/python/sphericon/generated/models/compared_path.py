from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

@dataclass
class ComparedPath(AdditionalDataHolder, BackedModel, Parsable):
    """
    One side of a comparison: a path, its counted samples, how many of them succeeded and thefigure's value over them
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Counted samples: for the goal rate, the enrollments that left the Split at least the Conversion window ago
    count: Optional[int] = None
    # The path's id, the same in every version that has it
    path_id: Optional[UUID] = None
    # Samples that succeeded: conversions, clicked messages or credited orders
    successes: Optional[int] = None
    # The figure's value over the samples: a rate in [0,1], or revenue per message in the minor unit of the Reporting currency
    value: Optional[float] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ComparedPath:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ComparedPath
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ComparedPath()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "count": lambda n : setattr(self, 'count', n.get_int_value()),
            "pathId": lambda n : setattr(self, 'path_id', n.get_uuid_value()),
            "successes": lambda n : setattr(self, 'successes', n.get_int_value()),
            "value": lambda n : setattr(self, 'value', n.get_float_value()),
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
        writer.write_uuid_value("pathId", self.path_id)
        writer.write_int_value("successes", self.successes)
        writer.write_float_value("value", self.value)
        writer.write_additional_data_value(self.additional_data)
    

