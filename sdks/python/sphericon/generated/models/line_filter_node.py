from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .line_filter import LineFilter
    from .line_filter_property_leaf import LineFilterPropertyLeaf

@dataclass
class LineFilterNode(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes LineFilter, LineFilterPropertyLeaf
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type LineFilter
    line_filter: Optional[LineFilter] = None
    # Composed type representation for type LineFilterPropertyLeaf
    line_filter_property_leaf: Optional[LineFilterPropertyLeaf] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> LineFilterNode:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: LineFilterNode
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = LineFilterNode()
        if mapping_value and mapping_value.casefold() == "group".casefold():
            from .line_filter import LineFilter

            result.line_filter = LineFilter()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .line_filter_property_leaf import LineFilterPropertyLeaf

            result.line_filter_property_leaf = LineFilterPropertyLeaf()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .line_filter import LineFilter
        from .line_filter_property_leaf import LineFilterPropertyLeaf

        if self.line_filter:
            return self.line_filter.get_field_deserializers()
        if self.line_filter_property_leaf:
            return self.line_filter_property_leaf.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.line_filter is not None:
            writer.write_object_value(None, self.line_filter)
        elif self.line_filter_property_leaf is not None:
            writer.write_object_value(None, self.line_filter_property_leaf)
    

