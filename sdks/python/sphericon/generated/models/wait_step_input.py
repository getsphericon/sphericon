from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .wait_step_input_type import WaitStepInput_type

@dataclass
class WaitStepInput(BackedModel, Parsable):
    """
    A Step that waits before the next one, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # Delay before the next Step, in seconds
    seconds: Optional[int] = None
    # The type property
    type: Optional[WaitStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_step_input_type import WaitStepInput_type

        from .wait_step_input_type import WaitStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "seconds": lambda n : setattr(self, 'seconds', n.get_int_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(WaitStepInput_type)),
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
        writer.write_int_value("seconds", self.seconds)
        writer.write_enum_value("type", self.type)
    

