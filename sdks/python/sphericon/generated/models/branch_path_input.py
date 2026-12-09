from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .branch_condition_input import BranchConditionInput
    from .path_step_input import PathStepInput

@dataclass
class BranchPathInput(BackedModel, Parsable):
    """
    A path of a Branch, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Condition an Enrollment takes the path on, when no path above it is taken. A pathwithout a test refuses the save, naming the Branch.
    condition: Optional[BranchConditionInput] = None
    # The path's id; omitted, the path is given one
    id: Optional[UUID] = None
    # The path's Steps, in order; none goes on to the Step after the Branch
    steps: Optional[list[PathStepInput]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchPathInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchPathInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BranchPathInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .branch_condition_input import BranchConditionInput
        from .path_step_input import PathStepInput

        from .branch_condition_input import BranchConditionInput
        from .path_step_input import PathStepInput

        fields: dict[str, Callable[[Any], None]] = {
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(BranchConditionInput)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_collection_of_object_values(PathStepInput)),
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
        writer.write_object_value("condition", self.condition)
        writer.write_uuid_value("id", self.id)
        writer.write_collection_of_object_values("steps", self.steps)
    

