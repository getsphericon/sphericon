from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class SegmentObservation(AdditionalDataHolder, BackedModel, Parsable):
    """
    Observation of the current Segment Trigger. Present while that Trigger is active.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The most recent reset after an observation gap longer than 24 hours.
    gap_at: Optional[datetime.datetime] = None
    # Last completed observation. Unset while the initial baseline is being established.
    observed_at: Optional[datetime.datetime] = None
    # When this active observation started.
    started_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentObservation:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentObservation
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentObservation()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "gapAt": lambda n : setattr(self, 'gap_at', n.get_datetime_value()),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_datetime_value()),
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
        writer.write_datetime_value("gapAt", self.gap_at)
        writer.write_datetime_value("observedAt", self.observed_at)
        writer.write_datetime_value("startedAt", self.started_at)
        writer.write_additional_data_value(self.additional_data)
    

