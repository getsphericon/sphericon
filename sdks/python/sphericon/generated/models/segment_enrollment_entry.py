from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class SegmentEnrollmentEntry(AdditionalDataHolder, BackedModel, Parsable):
    """
    The reviewed Segment observation that started an Enrollment or produced a recorded skip.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The observedAt property
    observed_at: Optional[datetime.datetime] = None
    # The revision of a resource a person edits (ADR 0119), starting at 1: every write of what itshows moves it, a background job's record of its own (a delivery failure, a provider's reading)does not.The resource carries the one of the state it shows, and an update names the one it was made on:a stale one is a 409 with code `revision_changed`, and nothing is written.
    revision: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentEnrollmentEntry:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentEnrollmentEntry
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentEnrollmentEntry()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_datetime_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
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
        writer.write_datetime_value("observedAt", self.observed_at)
        writer.write_int_value("revision", self.revision)
        writer.write_additional_data_value(self.additional_data)
    

