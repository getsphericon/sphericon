from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .set_field_step_input_type import SetFieldStepInput_type
    from .set_field_step_value_input import SetFieldStepValueInput

@dataclass
class SetFieldStepInput(BackedModel, Parsable):
    """
    A Step that sets a Custom field, as a request writes it. A key the catalogue has no field of, and a literal the field's type does not read, are refused.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Custom field's key, one of the Workspace's catalogue
    field: Optional[str] = None
    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The type property
    type: Optional[SetFieldStepInput_type] = None
    # What it writes: a Step copies a property of `trigger`, the Event the Enrollment began with, of `awaited`, the Event an earlier Wait for event arrived on, or of the body of an earlier HTTP step's response (`http`)
    value: Optional[SetFieldStepValueInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_step_input_type import SetFieldStepInput_type
        from .set_field_step_value_input import SetFieldStepValueInput

        from .set_field_step_input_type import SetFieldStepInput_type
        from .set_field_step_value_input import SetFieldStepValueInput

        fields: dict[str, Callable[[Any], None]] = {
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SetFieldStepInput_type)),
            "value": lambda n : setattr(self, 'value', n.get_object_value(SetFieldStepValueInput)),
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
        writer.write_str_value("field", self.field)
        writer.write_uuid_value("id", self.id)
        writer.write_enum_value("type", self.type)
        writer.write_object_value("value", self.value)
    

