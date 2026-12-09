from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_path import AutomationPath
    from .branch_path import BranchPath
    from .branch_step_type import BranchStep_type

@dataclass
class BranchStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that sends each Enrollment down the first of its paths whose Condition holds, on theContact's live data when the Enrollment reaches it (ADR 0124), and down `otherwise` when nonedoes. A Condition that is unknown for the Contact (an engagement count of a Destination that isnot tracked, ADR 0123, or a test of the Enrollment's own message that cannot be known, ADR 0122)before any holds sends it down `unknown`. The paths rejoin at the Stepafter the Branch.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Step's id
    id: Optional[UUID] = None
    # The path taken when no Condition holds
    otherwise: Optional[AutomationPath] = None
    # The paths, in the order their Conditions are tested
    paths: Optional[list[BranchPath]] = None
    # The type property
    type: Optional[BranchStep_type] = None
    # The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
    unknown: Optional[AutomationPath] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BranchStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_path import AutomationPath
        from .branch_path import BranchPath
        from .branch_step_type import BranchStep_type

        from .automation_path import AutomationPath
        from .branch_path import BranchPath
        from .branch_step_type import BranchStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "otherwise": lambda n : setattr(self, 'otherwise', n.get_object_value(AutomationPath)),
            "paths": lambda n : setattr(self, 'paths', n.get_collection_of_object_values(BranchPath)),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(BranchStep_type)),
            "unknown": lambda n : setattr(self, 'unknown', n.get_object_value(AutomationPath)),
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
        writer.write_additional_data_value(self.additional_data)
    

