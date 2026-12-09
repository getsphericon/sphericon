from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .weekday import Weekday

@dataclass
class SendingWindowHours(AdditionalDataHolder, BackedModel, Parsable):
    """
    The hours a Sending window is open on one day of the week, in the recipient's local time
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The day, in the recipient's local time
    day: Optional[Weekday] = None
    # The minute of the day it closes, after it opens
    end_minute: Optional[int] = None
    # The minute of the day it opens
    start_minute: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingWindowHours:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingWindowHours
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingWindowHours()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .weekday import Weekday

        from .weekday import Weekday

        fields: dict[str, Callable[[Any], None]] = {
            "day": lambda n : setattr(self, 'day', n.get_enum_value(Weekday)),
            "endMinute": lambda n : setattr(self, 'end_minute', n.get_int_value()),
            "startMinute": lambda n : setattr(self, 'start_minute', n.get_int_value()),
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
        writer.write_enum_value("day", self.day)
        writer.write_int_value("endMinute", self.end_minute)
        writer.write_int_value("startMinute", self.start_minute)
        writer.write_additional_data_value(self.additional_data)
    

