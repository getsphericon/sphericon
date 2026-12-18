from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .enrollment_exit_reason import EnrollmentExitReason
    from .enrollment_failure import EnrollmentFailure
    from .enrollment_progress_state import EnrollmentProgressState
    from .enrollment_timeline_step import EnrollmentTimelineStep

@dataclass
class EnrollmentTimeline(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Enrollment's recorded path and final state.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Event action that decided the exit or goal, when one did.
    deciding_action: Optional[str] = None
    # The endedAt property
    ended_at: Optional[datetime.datetime] = None
    # Why an exited Enrollment stopped.
    exit_reason: Optional[EnrollmentExitReason] = None
    # The failure category and any diagnostics from its HTTP Step.
    failure: Optional[EnrollmentFailure] = None
    # The keyValue property
    key_value: Optional[str] = None
    # Where a Contact is in an Automation
    progress_state: Optional[EnrollmentProgressState] = None
    # The timeline property
    timeline: Optional[list[EnrollmentTimelineStep]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentTimeline:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentTimeline
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentTimeline()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_failure import EnrollmentFailure
        from .enrollment_progress_state import EnrollmentProgressState
        from .enrollment_timeline_step import EnrollmentTimelineStep

        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_failure import EnrollmentFailure
        from .enrollment_progress_state import EnrollmentProgressState
        from .enrollment_timeline_step import EnrollmentTimelineStep

        fields: dict[str, Callable[[Any], None]] = {
            "decidingAction": lambda n : setattr(self, 'deciding_action', n.get_str_value()),
            "endedAt": lambda n : setattr(self, 'ended_at', n.get_datetime_value()),
            "exitReason": lambda n : setattr(self, 'exit_reason', n.get_enum_value(EnrollmentExitReason)),
            "failure": lambda n : setattr(self, 'failure', n.get_object_value(EnrollmentFailure)),
            "keyValue": lambda n : setattr(self, 'key_value', n.get_str_value()),
            "progressState": lambda n : setattr(self, 'progress_state', n.get_enum_value(EnrollmentProgressState)),
            "timeline": lambda n : setattr(self, 'timeline', n.get_collection_of_object_values(EnrollmentTimelineStep)),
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
        writer.write_str_value("decidingAction", self.deciding_action)
        writer.write_datetime_value("endedAt", self.ended_at)
        writer.write_enum_value("exitReason", self.exit_reason)
        writer.write_object_value("failure", self.failure)
        writer.write_str_value("keyValue", self.key_value)
        writer.write_enum_value("progressState", self.progress_state)
        writer.write_collection_of_object_values("timeline", self.timeline)
        writer.write_additional_data_value(self.additional_data)
    

