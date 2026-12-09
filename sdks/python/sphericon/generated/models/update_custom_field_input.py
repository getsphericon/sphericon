from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .custom_field_type import CustomFieldType

@dataclass
class UpdateCustomFieldInput(BackedModel, Parsable):
    """
    Request body for updating a custom field: its key never changes
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Display name
    name: Optional[str] = None
    # The custom field's `revision` the edit was made on (ADR 0119): the one it was read with
    revision: Optional[int] = None
    # Value type. Stored values are not rewritten: the leaves of the new type read them as they are
    type: Optional[CustomFieldType] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateCustomFieldInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateCustomFieldInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateCustomFieldInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .custom_field_type import CustomFieldType

        from .custom_field_type import CustomFieldType

        fields: dict[str, Callable[[Any], None]] = {
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(CustomFieldType)),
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
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_enum_value("type", self.type)
    

