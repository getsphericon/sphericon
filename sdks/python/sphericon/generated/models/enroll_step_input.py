from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .enroll_step_input_type import EnrollStepInput_type

@dataclass
class EnrollStepInput(BackedModel, Parsable):
    """
    A Step that enrolls the Contact in another Automation, as a request writes it. A save refuses the Automation itself and one the Workspace does not have, and Publish one that is archived.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Automation to enroll the Contact in
    automation_id: Optional[str] = None
    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The type property
    type: Optional[EnrollStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enroll_step_input_type import EnrollStepInput_type

        from .enroll_step_input_type import EnrollStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EnrollStepInput_type)),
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
        writer.write_str_value("automationId", self.automation_id)
        writer.write_uuid_value("id", self.id)
        writer.write_enum_value("type", self.type)
    

