from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .custom_field_leaf_input_kind import CustomFieldLeafInput_kind
    from .custom_field_test_input import CustomFieldTestInput

@dataclass
class CustomFieldLeafInput(BackedModel, Parsable):
    """
    A test of a Custom field of the Workspace, its key in a field of its own
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Custom field's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[CustomFieldLeafInput_kind] = None
    # What it asks of the field's value
    test: Optional[CustomFieldTestInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomFieldLeafInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomFieldLeafInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CustomFieldLeafInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .custom_field_leaf_input_kind import CustomFieldLeafInput_kind
        from .custom_field_test_input import CustomFieldTestInput

        from .custom_field_leaf_input_kind import CustomFieldLeafInput_kind
        from .custom_field_test_input import CustomFieldTestInput

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(CustomFieldLeafInput_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(CustomFieldTestInput)),
        }
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        writer.write_str_value("key", self.key)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("test", self.test)
    

