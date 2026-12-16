from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .element_filter import ElementFilter
    from .element_property_leaf import ElementPropertyLeaf

@dataclass
class ElementFilterNode(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ElementFilter, ElementPropertyLeaf
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ElementFilter
    element_filter: Optional[ElementFilter] = None
    # Composed type representation for type ElementPropertyLeaf
    element_property_leaf: Optional[ElementPropertyLeaf] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ElementFilterNode:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ElementFilterNode
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = ElementFilterNode()
        if mapping_value and mapping_value.casefold() == "group".casefold():
            from .element_filter import ElementFilter

            result.element_filter = ElementFilter()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .element_property_leaf import ElementPropertyLeaf

            result.element_property_leaf = ElementPropertyLeaf()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .element_filter import ElementFilter
        from .element_property_leaf import ElementPropertyLeaf

        if self.element_filter:
            return self.element_filter.get_field_deserializers()
        if self.element_property_leaf:
            return self.element_property_leaf.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.element_filter is not None:
            writer.write_object_value(None, self.element_filter)
        elif self.element_property_leaf is not None:
            writer.write_object_value(None, self.element_property_leaf)
    

