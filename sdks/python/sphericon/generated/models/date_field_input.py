from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .birthday_date_field_input import BirthdayDateFieldInput
    from .custom_field_date_field_input import CustomFieldDateFieldInput

@dataclass
class DateFieldInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes BirthdayDateFieldInput, CustomFieldDateFieldInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type BirthdayDateFieldInput
    birthday_date_field_input: Optional[BirthdayDateFieldInput] = None
    # Composed type representation for type CustomFieldDateFieldInput
    custom_field_date_field_input: Optional[CustomFieldDateFieldInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DateFieldInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DateFieldInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = DateFieldInput()
        if mapping_value and mapping_value.casefold() == "birthday".casefold():
            from .birthday_date_field_input import BirthdayDateFieldInput

            result.birthday_date_field_input = BirthdayDateFieldInput()
        elif mapping_value and mapping_value.casefold() == "customField".casefold():
            from .custom_field_date_field_input import CustomFieldDateFieldInput

            result.custom_field_date_field_input = CustomFieldDateFieldInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .birthday_date_field_input import BirthdayDateFieldInput
        from .custom_field_date_field_input import CustomFieldDateFieldInput

        if self.birthday_date_field_input:
            return self.birthday_date_field_input.get_field_deserializers()
        if self.custom_field_date_field_input:
            return self.custom_field_date_field_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.birthday_date_field_input is not None:
            writer.write_object_value(None, self.birthday_date_field_input)
        elif self.custom_field_date_field_input is not None:
            writer.write_object_value(None, self.custom_field_date_field_input)
    

