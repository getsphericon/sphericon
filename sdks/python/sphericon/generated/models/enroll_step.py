from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .enroll_step_type import EnrollStep_type

@dataclass
class EnrollStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that enrolls the Contact in another Automation while the Enrollment goes on to its next Step (ADR 0125). A hand-off is an Enroll step followed by an End. The new Enrollment stands on the target's live version, begins at the Step's moment with a copy of this Enrollment's `event`, and meets the target's own entry checks: a refused entry skips the Step with its reason and the Enrollment goes on.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation to enroll the Contact in
    automation_id: Optional[str] = None
    # The Step's id
    id: Optional[UUID] = None
    # The type property
    type: Optional[EnrollStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enroll_step_type import EnrollStep_type

        from .enroll_step_type import EnrollStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EnrollStep_type)),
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
        writer.write_additional_data_value(self.additional_data)
    

