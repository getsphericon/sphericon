from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .enroll_action_input_type import EnrollActionInput_type

@dataclass
class EnrollActionInput(BackedModel, Parsable):
    """
    An Action that enrolls the Contact in an Automation, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Automation to enroll the Contact in
    automation_id: Optional[str] = None
    # The type property
    type: Optional[EnrollActionInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollActionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollActionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollActionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enroll_action_input_type import EnrollActionInput_type

        from .enroll_action_input_type import EnrollActionInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EnrollActionInput_type)),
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
        writer.write_enum_value("type", self.type)
    

