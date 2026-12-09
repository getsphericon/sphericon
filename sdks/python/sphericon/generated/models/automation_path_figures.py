from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

@dataclass
class AutomationPathFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The enrollments that took one path of a fork, over every version that had it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Enrollments that took the path
    enrollments: Optional[int] = None
    # Enrollments among them that ended because their goal event was recorded
    goal_reached: Optional[int] = None
    # The path's id, the same in every version
    path_id: Optional[UUID] = None
    # The fork's Step id, the same in every version
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationPathFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationPathFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationPathFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "enrollments": lambda n : setattr(self, 'enrollments', n.get_int_value()),
            "goalReached": lambda n : setattr(self, 'goal_reached', n.get_int_value()),
            "pathId": lambda n : setattr(self, 'path_id', n.get_uuid_value()),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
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
        writer.write_int_value("enrollments", self.enrollments)
        writer.write_int_value("goalReached", self.goal_reached)
        writer.write_uuid_value("pathId", self.path_id)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

