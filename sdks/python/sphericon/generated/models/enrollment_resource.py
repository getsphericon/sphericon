from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .deferral_cause import DeferralCause
    from .enrollment_exit_reason import EnrollmentExitReason
    from .enrollment_failure import EnrollmentFailure
    from .enrollment_occurrence import EnrollmentOccurrence
    from .enrollment_progress_state import EnrollmentProgressState
    from .enrollment_timeline_step import EnrollmentTimelineStep
    from .kept_event import KeptEvent
    from .kept_response import KeptResponse
    from .segment_enrollment_entry import SegmentEnrollmentEntry

@dataclass
class EnrollmentResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    One Contact's progress through an Automation. Erased with the Contact.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation the Contact was enrolled in
    automation_id: Optional[str] = None
    # The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
    awaited: Optional[list[KeptEvent]] = None
    # The enrolled Contact
    contact_id: Optional[str] = None
    # When the Contact was enrolled
    created_at: Optional[datetime.datetime] = None
    # Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
    current_step_id: Optional[UUID] = None
    # The Event action that decided the exit or goal, when one did.
    deciding_action: Optional[str] = None
    # Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
    deferral_cause: Optional[DeferralCause] = None
    # Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
    deferred_since: Optional[datetime.datetime] = None
    # When the Enrollment completed, failed, exited or reached its goal.
    ended_at: Optional[datetime.datetime] = None
    # Why an exited Enrollment stopped.
    exit_reason: Optional[EnrollmentExitReason] = None
    # Present when the Enrollment failed.
    failure: Optional[EnrollmentFailure] = None
    # The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
    http: Optional[list[KeptResponse]] = None
    # Unique identifier
    id: Optional[str] = None
    # The value of the automation's Enrollment key the triggering Event carried, the property'sstring form (ADR 0165); absent for an automation with no key
    key_value: Optional[str] = None
    # The occurrence of the automation's date Trigger the Enrollment was made for (ADR 0126): whichyear's anniversary, or the once date's one occurrence; absent for an Enrollment an Event or arule's enroll action began
    occurrence: Optional[EnrollmentOccurrence] = None
    # Which of the contact's enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
    ordinal: Optional[int] = None
    # Where the Enrollment is
    progress_state: Optional[EnrollmentProgressState] = None
    # When the wait the Enrollment stands on is due: a wait Step's, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
    resume_at: Optional[datetime.datetime] = None
    # The Segment version and observation that started this Enrollment (ADR 0316).
    segment_entry: Optional[SegmentEnrollmentEntry] = None
    # The Steps the Enrollment reached, in order.
    timeline: Optional[list[EnrollmentTimelineStep]] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .deferral_cause import DeferralCause
        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_failure import EnrollmentFailure
        from .enrollment_occurrence import EnrollmentOccurrence
        from .enrollment_progress_state import EnrollmentProgressState
        from .enrollment_timeline_step import EnrollmentTimelineStep
        from .kept_event import KeptEvent
        from .kept_response import KeptResponse
        from .segment_enrollment_entry import SegmentEnrollmentEntry

        from .deferral_cause import DeferralCause
        from .enrollment_exit_reason import EnrollmentExitReason
        from .enrollment_failure import EnrollmentFailure
        from .enrollment_occurrence import EnrollmentOccurrence
        from .enrollment_progress_state import EnrollmentProgressState
        from .enrollment_timeline_step import EnrollmentTimelineStep
        from .kept_event import KeptEvent
        from .kept_response import KeptResponse
        from .segment_enrollment_entry import SegmentEnrollmentEntry

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "awaited": lambda n : setattr(self, 'awaited', n.get_collection_of_object_values(KeptEvent)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "currentStepId": lambda n : setattr(self, 'current_step_id', n.get_uuid_value()),
            "decidingAction": lambda n : setattr(self, 'deciding_action', n.get_str_value()),
            "deferralCause": lambda n : setattr(self, 'deferral_cause', n.get_enum_value(DeferralCause)),
            "deferredSince": lambda n : setattr(self, 'deferred_since', n.get_datetime_value()),
            "endedAt": lambda n : setattr(self, 'ended_at', n.get_datetime_value()),
            "exitReason": lambda n : setattr(self, 'exit_reason', n.get_enum_value(EnrollmentExitReason)),
            "failure": lambda n : setattr(self, 'failure', n.get_object_value(EnrollmentFailure)),
            "http": lambda n : setattr(self, 'http', n.get_collection_of_object_values(KeptResponse)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "keyValue": lambda n : setattr(self, 'key_value', n.get_str_value()),
            "occurrence": lambda n : setattr(self, 'occurrence', n.get_object_value(EnrollmentOccurrence)),
            "ordinal": lambda n : setattr(self, 'ordinal', n.get_int_value()),
            "progressState": lambda n : setattr(self, 'progress_state', n.get_enum_value(EnrollmentProgressState)),
            "resumeAt": lambda n : setattr(self, 'resume_at', n.get_datetime_value()),
            "segmentEntry": lambda n : setattr(self, 'segment_entry', n.get_object_value(SegmentEnrollmentEntry)),
            "timeline": lambda n : setattr(self, 'timeline', n.get_collection_of_object_values(EnrollmentTimelineStep)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_collection_of_object_values("awaited", self.awaited)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_uuid_value("currentStepId", self.current_step_id)
        writer.write_str_value("decidingAction", self.deciding_action)
        writer.write_enum_value("deferralCause", self.deferral_cause)
        writer.write_datetime_value("deferredSince", self.deferred_since)
        writer.write_datetime_value("endedAt", self.ended_at)
        writer.write_enum_value("exitReason", self.exit_reason)
        writer.write_object_value("failure", self.failure)
        writer.write_collection_of_object_values("http", self.http)
        writer.write_str_value("id", self.id)
        writer.write_str_value("keyValue", self.key_value)
        writer.write_object_value("occurrence", self.occurrence)
        writer.write_int_value("ordinal", self.ordinal)
        writer.write_enum_value("progressState", self.progress_state)
        writer.write_datetime_value("resumeAt", self.resume_at)
        writer.write_object_value("segmentEntry", self.segment_entry)
        writer.write_collection_of_object_values("timeline", self.timeline)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

