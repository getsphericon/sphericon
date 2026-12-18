from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .boolean_property_test_input import BooleanPropertyTestInput
    from .list_test_input import ListTestInput
    from .number_test_input import NumberTestInput
    from .presence_test_input import PresenceTestInput
    from .text_test_input import TextTestInput

@dataclass
class EventPropertyTestInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes BooleanPropertyTestInput, ListTestInput, NumberTestInput, PresenceTestInput, TextTestInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type BooleanPropertyTestInput
    boolean_property_test_input: Optional[BooleanPropertyTestInput] = None
    # Composed type representation for type ListTestInput
    list_test_input: Optional[ListTestInput] = None
    # Composed type representation for type NumberTestInput
    number_test_input: Optional[NumberTestInput] = None
    # Composed type representation for type PresenceTestInput
    presence_test_input: Optional[PresenceTestInput] = None
    # Composed type representation for type TextTestInput
    text_test_input: Optional[TextTestInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EventPropertyTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EventPropertyTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = EventPropertyTestInput()
        if mapping_value and mapping_value.casefold() == "boolean".casefold():
            from .boolean_property_test_input import BooleanPropertyTestInput

            result.boolean_property_test_input = BooleanPropertyTestInput()
        elif mapping_value and mapping_value.casefold() == "list".casefold():
            from .list_test_input import ListTestInput

            result.list_test_input = ListTestInput()
        elif mapping_value and mapping_value.casefold() == "number".casefold():
            from .number_test_input import NumberTestInput

            result.number_test_input = NumberTestInput()
        elif mapping_value and mapping_value.casefold() == "presence".casefold():
            from .presence_test_input import PresenceTestInput

            result.presence_test_input = PresenceTestInput()
        elif mapping_value and mapping_value.casefold() == "text".casefold():
            from .text_test_input import TextTestInput

            result.text_test_input = TextTestInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .boolean_property_test_input import BooleanPropertyTestInput
        from .list_test_input import ListTestInput
        from .number_test_input import NumberTestInput
        from .presence_test_input import PresenceTestInput
        from .text_test_input import TextTestInput

        if self.boolean_property_test_input:
            return self.boolean_property_test_input.get_field_deserializers()
        if self.list_test_input:
            return self.list_test_input.get_field_deserializers()
        if self.number_test_input:
            return self.number_test_input.get_field_deserializers()
        if self.presence_test_input:
            return self.presence_test_input.get_field_deserializers()
        if self.text_test_input:
            return self.text_test_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.boolean_property_test_input is not None:
            writer.write_object_value(None, self.boolean_property_test_input)
        elif self.list_test_input is not None:
            writer.write_object_value(None, self.list_test_input)
        elif self.number_test_input is not None:
            writer.write_object_value(None, self.number_test_input)
        elif self.presence_test_input is not None:
            writer.write_object_value(None, self.presence_test_input)
        elif self.text_test_input is not None:
            writer.write_object_value(None, self.text_test_input)
    

