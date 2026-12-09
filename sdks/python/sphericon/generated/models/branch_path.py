from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .branch_condition import BranchCondition
    from .path_step import PathStep

@dataclass
class BranchPath(AdditionalDataHolder, BackedModel, Parsable):
    """
    A path of a Branch: the Condition that sends an Enrollment down it and its Steps
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Condition an Enrollment takes the path on, when no path above it is taken
    condition: Optional[BranchCondition] = None
    # The path's id
    id: Optional[UUID] = None
    # The path's Steps, in order; none goes on to the Step after the Branch
    steps: Optional[list[PathStep]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BranchPath:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BranchPath
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BranchPath()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .branch_condition import BranchCondition
        from .path_step import PathStep

        from .branch_condition import BranchCondition
        from .path_step import PathStep

        fields: dict[str, Callable[[Any], None]] = {
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(BranchCondition)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "steps": lambda n : setattr(self, 'steps', n.get_collection_of_object_values(PathStep)),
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
        writer.write_additional_data_value(self.additional_data)
    

