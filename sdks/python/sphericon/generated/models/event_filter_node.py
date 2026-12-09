from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .event_filter import EventFilter
    from .filter_property_leaf import FilterPropertyLeaf
    from .sent_by_leaf import SentByLeaf

@dataclass
class EventFilterNode(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes EventFilter, FilterPropertyLeaf, SentByLeaf
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type EventFilter
    event_filter: Optional[EventFilter] = None
    # Composed type representation for type FilterPropertyLeaf
    filter_property_leaf: Optional[FilterPropertyLeaf] = None
    # Composed type representation for type SentByLeaf
    sent_by_leaf: Optional[SentByLeaf] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventFilterNode:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventFilterNode
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = EventFilterNode()
        if mapping_value and mapping_value.casefold() == "group".casefold():
            from .event_filter import EventFilter

            result.event_filter = EventFilter()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .filter_property_leaf import FilterPropertyLeaf

            result.filter_property_leaf = FilterPropertyLeaf()
        elif mapping_value and mapping_value.casefold() == "sentBy".casefold():
            from .sent_by_leaf import SentByLeaf

            result.sent_by_leaf = SentByLeaf()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .event_filter import EventFilter
        from .filter_property_leaf import FilterPropertyLeaf
        from .sent_by_leaf import SentByLeaf

        if self.event_filter:
            return self.event_filter.get_field_deserializers()
        if self.filter_property_leaf:
            return self.filter_property_leaf.get_field_deserializers()
        if self.sent_by_leaf:
            return self.sent_by_leaf.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.event_filter is not None:
            writer.write_object_value(None, self.event_filter)
        elif self.filter_property_leaf is not None:
            writer.write_object_value(None, self.filter_property_leaf)
        elif self.sent_by_leaf is not None:
            writer.write_object_value(None, self.sent_by_leaf)
    

