from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_path_input import AutomationPathInput
    from .branch_path_input import BranchPathInput
    from .branch_step_input_type import BranchStepInput_type

@dataclass
class BranchStepInput(BackedModel, Parsable):
    """
    A Branch, as a request writes it. Publish refuses it without `unknown` when a Condition countsan open or a click or tests the Enrollment's own message, and with `unknown` when none does.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The path taken when no Condition holds
    otherwise: Optional[AutomationPathInput] = None
    # The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
    paths: Optional[list[BranchPathInput]] = None
    # The type property
    type: Optional[BranchStepInput_type] = None
    # The path taken when the first Condition that does not fail is unknown
    unknown: Optional[AutomationPathInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BranchStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_path_input import AutomationPathInput
        from .branch_path_input import BranchPathInput
        from .branch_step_input_type import BranchStepInput_type

        from .automation_path_input import AutomationPathInput
        from .branch_path_input import BranchPathInput
        from .branch_step_input_type import BranchStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "otherwise": lambda n : setattr(self, 'otherwise', n.get_object_value(AutomationPathInput)),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(BranchPathInput)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(BranchStepInput_type)),
            "unknown": lambda n : setattr(self, 'unknown', n.get_object_value(AutomationPathInput)),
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
        writer.write_object_value("otherwise", self.otherwise)
        writer.write_collection_of_object_values("paths", self.paths)
        writer.write_enum_value("type", self.type)
        writer.write_object_value("unknown", self.unknown)
    

