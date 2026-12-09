from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .wait_until_moment_input import WaitUntilMomentInput
    from .wait_until_step_input_type import WaitUntilStepInput_type

@dataclass
class WaitUntilStepInput(BackedModel, Parsable):
    """
    A Step that holds the Enrollment until a calendar moment, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The type property
    type: Optional[WaitUntilStepInput_type] = None
    # The moment the Enrollment waits for
    until: Optional[WaitUntilMomentInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WaitUntilStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WaitUntilStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WaitUntilStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .wait_until_moment_input import WaitUntilMomentInput
        from .wait_until_step_input_type import WaitUntilStepInput_type

        from .wait_until_moment_input import WaitUntilMomentInput
        from .wait_until_step_input_type import WaitUntilStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(WaitUntilStepInput_type)),
            "until": lambda n : setattr(self, 'until', n.get_object_value(WaitUntilMomentInput)),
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
        writer.write_object_value("until", self.until)
    

