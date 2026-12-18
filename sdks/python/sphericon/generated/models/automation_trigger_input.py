from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_trigger_input import DateTriggerInput
    from .event_trigger_input import EventTriggerInput
    from .segment_trigger_input import SegmentTriggerInput

@dataclass
class AutomationTriggerInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes DateTriggerInput, EventTriggerInput, SegmentTriggerInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type DateTriggerInput
    date_trigger_input: Optional[DateTriggerInput] = None
    # Composed type representation for type EventTriggerInput
    event_trigger_input: Optional[EventTriggerInput] = None
    # Composed type representation for type SegmentTriggerInput
    segment_trigger_input: Optional[SegmentTriggerInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationTriggerInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationTriggerInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationTriggerInput()
        if mapping_value and mapping_value.casefold() == "date".casefold():
            from .date_trigger_input import DateTriggerInput

            result.date_trigger_input = DateTriggerInput()
        elif mapping_value and mapping_value.casefold() == "event".casefold():
            from .event_trigger_input import EventTriggerInput

            result.event_trigger_input = EventTriggerInput()
        elif mapping_value and mapping_value.casefold() == "segment".casefold():
            from .segment_trigger_input import SegmentTriggerInput

            result.segment_trigger_input = SegmentTriggerInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_trigger_input import DateTriggerInput
        from .event_trigger_input import EventTriggerInput
        from .segment_trigger_input import SegmentTriggerInput

        if self.date_trigger_input:
            return self.date_trigger_input.get_field_deserializers()
        if self.event_trigger_input:
            return self.event_trigger_input.get_field_deserializers()
        if self.segment_trigger_input:
            return self.segment_trigger_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.date_trigger_input is not None:
            writer.write_object_value(None, self.date_trigger_input)
        elif self.event_trigger_input is not None:
            writer.write_object_value(None, self.event_trigger_input)
        elif self.segment_trigger_input is not None:
            writer.write_object_value(None, self.segment_trigger_input)
    

