from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_clear import SetFieldClear
    from .set_field_literal import SetFieldLiteral
    from .set_field_property import SetFieldProperty

@dataclass
class SetFieldValue(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes SetFieldClear, SetFieldLiteral, SetFieldProperty
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type SetFieldClear
    set_field_clear: Optional[SetFieldClear] = None
    # Composed type representation for type SetFieldLiteral
    set_field_literal: Optional[SetFieldLiteral] = None
    # Composed type representation for type SetFieldProperty
    set_field_property: Optional[SetFieldProperty] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldValue:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldValue
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = SetFieldValue()
        if mapping_value and mapping_value.casefold() == "clear".casefold():
            from .set_field_clear import SetFieldClear

            result.set_field_clear = SetFieldClear()
        elif mapping_value and mapping_value.casefold() == "literal".casefold():
            from .set_field_literal import SetFieldLiteral

            result.set_field_literal = SetFieldLiteral()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .set_field_property import SetFieldProperty

            result.set_field_property = SetFieldProperty()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_clear import SetFieldClear
        from .set_field_literal import SetFieldLiteral
        from .set_field_property import SetFieldProperty

        if self.set_field_clear:
            return self.set_field_clear.get_field_deserializers()
        if self.set_field_literal:
            return self.set_field_literal.get_field_deserializers()
        if self.set_field_property:
            return self.set_field_property.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.set_field_clear is not None:
            writer.write_object_value(None, self.set_field_clear)
        elif self.set_field_literal is not None:
            writer.write_object_value(None, self.set_field_literal)
        elif self.set_field_property is not None:
            writer.write_object_value(None, self.set_field_property)
    

