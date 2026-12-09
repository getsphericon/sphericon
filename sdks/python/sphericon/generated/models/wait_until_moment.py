from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .wait_until_date import WaitUntilDate
    from .wait_until_time_of_day import WaitUntilTimeOfDay

@dataclass
class WaitUntilMoment(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes WaitUntilDate, WaitUntilTimeOfDay
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type WaitUntilDate
    wait_until_date: Optional[WaitUntilDate] = None
    # Composed type representation for type WaitUntilTimeOfDay
    wait_until_time_of_day: Optional[WaitUntilTimeOfDay] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilMoment:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilMoment
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("form")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WaitUntilMoment()
        if mapping_value and mapping_value.casefold() == "date".casefold():
            from .wait_until_date import WaitUntilDate

            result.wait_until_date = WaitUntilDate()
        elif mapping_value and mapping_value.casefold() == "time_of_day".casefold():
            from .wait_until_time_of_day import WaitUntilTimeOfDay

            result.wait_until_time_of_day = WaitUntilTimeOfDay()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_until_date import WaitUntilDate
        from .wait_until_time_of_day import WaitUntilTimeOfDay

        if self.wait_until_date:
            return self.wait_until_date.get_field_deserializers()
        if self.wait_until_time_of_day:
            return self.wait_until_time_of_day.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.wait_until_date is not None:
            writer.write_object_value(None, self.wait_until_date)
        elif self.wait_until_time_of_day is not None:
            writer.write_object_value(None, self.wait_until_time_of_day)
    

