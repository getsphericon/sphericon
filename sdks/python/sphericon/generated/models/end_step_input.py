from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .end_step_input_type import EndStepInput_type

@dataclass
class EndStepInput(BackedModel, Parsable):
    """
    A Step that finishes its path, as a request writes it. A Step after it in the same path refusesthe save, naming that Step.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The type property
    type: Optional[EndStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EndStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EndStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EndStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .end_step_input_type import EndStepInput_type

        from .end_step_input_type import EndStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EndStepInput_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_enum_value("type", self.type)
    

