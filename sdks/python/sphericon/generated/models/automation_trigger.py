from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .date_trigger import DateTrigger
    from .event_trigger import EventTrigger
    from .segment_trigger import SegmentTrigger

@dataclass
class AutomationTrigger(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes DateTrigger, EventTrigger, SegmentTrigger
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type DateTrigger
    date_trigger: Optional[DateTrigger] = None
    # Composed type representation for type EventTrigger
    event_trigger: Optional[EventTrigger] = None
    # Composed type representation for type SegmentTrigger
    segment_trigger: Optional[SegmentTrigger] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationTrigger:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationTrigger
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationTrigger()
        if mapping_value and mapping_value.casefold() == "date".casefold():
            from .date_trigger import DateTrigger

            result.date_trigger = DateTrigger()
        elif mapping_value and mapping_value.casefold() == "event".casefold():
            from .event_trigger import EventTrigger

            result.event_trigger = EventTrigger()
        elif mapping_value and mapping_value.casefold() == "segment".casefold():
            from .segment_trigger import SegmentTrigger

            result.segment_trigger = SegmentTrigger()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .date_trigger import DateTrigger
        from .event_trigger import EventTrigger
        from .segment_trigger import SegmentTrigger

        if self.date_trigger:
            return self.date_trigger.get_field_deserializers()
        if self.event_trigger:
            return self.event_trigger.get_field_deserializers()
        if self.segment_trigger:
            return self.segment_trigger.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.date_trigger is not None:
            writer.write_object_value(None, self.date_trigger)
        elif self.event_trigger is not None:
            writer.write_object_value(None, self.event_trigger)
        elif self.segment_trigger is not None:
            writer.write_object_value(None, self.segment_trigger)
    

