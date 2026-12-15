from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_clear_input import SetFieldClearInput
    from .set_field_literal_input import SetFieldLiteralInput
    from .set_field_step_property_input import SetFieldStepPropertyInput

@dataclass
class SetFieldStepValueInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes SetFieldClearInput, SetFieldLiteralInput, SetFieldStepPropertyInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type SetFieldClearInput
    set_field_clear_input: Optional[SetFieldClearInput] = None
    # Composed type representation for type SetFieldLiteralInput
    set_field_literal_input: Optional[SetFieldLiteralInput] = None
    # Composed type representation for type SetFieldStepPropertyInput
    set_field_step_property_input: Optional[SetFieldStepPropertyInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldStepValueInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldStepValueInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = SetFieldStepValueInput()
        if mapping_value and mapping_value.casefold() == "clear".casefold():
            from .set_field_clear_input import SetFieldClearInput

            result.set_field_clear_input = SetFieldClearInput()
        elif mapping_value and mapping_value.casefold() == "literal".casefold():
            from .set_field_literal_input import SetFieldLiteralInput

            result.set_field_literal_input = SetFieldLiteralInput()
        elif mapping_value and mapping_value.casefold() == "property".casefold():
            from .set_field_step_property_input import SetFieldStepPropertyInput

            result.set_field_step_property_input = SetFieldStepPropertyInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_clear_input import SetFieldClearInput
        from .set_field_literal_input import SetFieldLiteralInput
        from .set_field_step_property_input import SetFieldStepPropertyInput

        if self.set_field_clear_input:
            return self.set_field_clear_input.get_field_deserializers()
        if self.set_field_literal_input:
            return self.set_field_literal_input.get_field_deserializers()
        if self.set_field_step_property_input:
            return self.set_field_step_property_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.set_field_clear_input is not None:
            writer.write_object_value(None, self.set_field_clear_input)
        elif self.set_field_literal_input is not None:
            writer.write_object_value(None, self.set_field_literal_input)
        elif self.set_field_step_property_input is not None:
            writer.write_object_value(None, self.set_field_step_property_input)
    

