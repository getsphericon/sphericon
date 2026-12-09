from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .wait_until_date_input import WaitUntilDateInput
    from .wait_until_time_of_day_input import WaitUntilTimeOfDayInput

@dataclass
class WaitUntilMomentInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes WaitUntilDateInput, WaitUntilTimeOfDayInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type WaitUntilDateInput
    wait_until_date_input: Optional[WaitUntilDateInput] = None
    # Composed type representation for type WaitUntilTimeOfDayInput
    wait_until_time_of_day_input: Optional[WaitUntilTimeOfDayInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilMomentInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilMomentInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("form")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WaitUntilMomentInput()
        if mapping_value and mapping_value.casefold() == "date".casefold():
            from .wait_until_date_input import WaitUntilDateInput

            result.wait_until_date_input = WaitUntilDateInput()
        elif mapping_value and mapping_value.casefold() == "time_of_day".casefold():
            from .wait_until_time_of_day_input import WaitUntilTimeOfDayInput

            result.wait_until_time_of_day_input = WaitUntilTimeOfDayInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_until_date_input import WaitUntilDateInput
        from .wait_until_time_of_day_input import WaitUntilTimeOfDayInput

        if self.wait_until_date_input:
            return self.wait_until_date_input.get_field_deserializers()
        if self.wait_until_time_of_day_input:
            return self.wait_until_time_of_day_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.wait_until_date_input is not None:
            writer.write_object_value(None, self.wait_until_date_input)
        elif self.wait_until_time_of_day_input is not None:
            writer.write_object_value(None, self.wait_until_time_of_day_input)
    

