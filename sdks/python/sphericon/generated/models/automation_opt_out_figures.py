from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_opt_out_skipped_counts import AutomationOptOutSkippedCounts

@dataclass
class AutomationOptOutFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    What one Record opt-out step did in the current period, over every version that had it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Enrollments whose Contact the Step opted out, or found opted out already; one whose opt-out covered the Automation itself is counted here, as the Step completes and the Enrollment ends as exited
    done: Optional[int] = None
    # The skips by reason
    skipped: Optional[AutomationOptOutSkippedCounts] = None
    # Enrollments the Step skipped, the sum of `skipped`
    skipped_total: Optional[int] = None
    # The Record opt-out step's id, the same in every version
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationOptOutFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationOptOutFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationOptOutFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_opt_out_skipped_counts import AutomationOptOutSkippedCounts

        from .automation_opt_out_skipped_counts import AutomationOptOutSkippedCounts

        fields: dict[str, Callable[[Any], None]] = {
            "done": lambda n : setattr(self, 'done', n.get_int_value()),
            "skipped": lambda n : setattr(self, 'skipped', n.get_object_value(AutomationOptOutSkippedCounts)),
            "skippedTotal": lambda n : setattr(self, 'skipped_total', n.get_int_value()),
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
        writer.write_int_value("done", self.done)
        writer.write_object_value("skipped", self.skipped)
        writer.write_int_value("skippedTotal", self.skipped_total)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

