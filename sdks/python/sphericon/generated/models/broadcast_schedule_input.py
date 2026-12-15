from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .local_time_schedule_input import LocalTimeScheduleInput
    from .moment_schedule_input import MomentScheduleInput

@dataclass
class BroadcastScheduleInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes LocalTimeScheduleInput, MomentScheduleInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type LocalTimeScheduleInput
    local_time_schedule_input: Optional[LocalTimeScheduleInput] = None
    # Composed type representation for type MomentScheduleInput
    moment_schedule_input: Optional[MomentScheduleInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastScheduleInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastScheduleInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = BroadcastScheduleInput()
        if mapping_value and mapping_value.casefold() == "localTime".casefold():
            from .local_time_schedule_input import LocalTimeScheduleInput

            result.local_time_schedule_input = LocalTimeScheduleInput()
        elif mapping_value and mapping_value.casefold() == "moment".casefold():
            from .moment_schedule_input import MomentScheduleInput

            result.moment_schedule_input = MomentScheduleInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .local_time_schedule_input import LocalTimeScheduleInput
        from .moment_schedule_input import MomentScheduleInput

        if self.local_time_schedule_input:
            return self.local_time_schedule_input.get_field_deserializers()
        if self.moment_schedule_input:
            return self.moment_schedule_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.local_time_schedule_input is not None:
            writer.write_object_value(None, self.local_time_schedule_input)
        elif self.moment_schedule_input is not None:
            writer.write_object_value(None, self.moment_schedule_input)
    

