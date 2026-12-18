from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_step_kind import AutomationStepKind
    from .deferral_cause import DeferralCause
    from .enrollment_failure_kind import EnrollmentFailureKind
    from .enrollment_timeline_step_branch_outcomes import EnrollmentTimelineStep_branchOutcomes
    from .entry_verdict import EntryVerdict
    from .json_object import JsonObject
    from .step_message_state import StepMessageState
    from .step_outcome import StepOutcome
    from .step_skip_reason import StepSkipReason
    from .wait_until_went_on import WaitUntilWentOn

@dataclass
class EnrollmentTimelineStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step the Enrollment reached, in the order it reached it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The truth of each Branch Condition, keyed by path ID.
    branch_outcomes: Optional[EnrollmentTimelineStep_branchOutcomes] = None
    # What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
    deferral_cause: Optional[DeferralCause] = None
    # The deferredSince property
    deferred_since: Optional[datetime.datetime] = None
    # The dueAt property
    due_at: Optional[datetime.datetime] = None
    # What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
    entry_verdict: Optional[EntryVerdict] = None
    # Why the Step's message failed, in the provider's or the renderer's words.
    failure: Optional[str] = None
    # The field property
    field: Optional[str] = None
    # A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface's Go code has one type forit rather than one per field.
    field_value: Optional[JsonObject] = None
    # Why an HTTP step failed the Enrollment.
    http_failure: Optional[EnrollmentFailureKind] = None
    # The httpStatus property
    http_status: Optional[int] = None
    # A Step's kind: its `type` in the automation.
    kind: Optional[AutomationStepKind] = None
    # The leftAt property
    left_at: Optional[datetime.datetime] = None
    # Where a send Step's message is.
    message_state: Optional[StepMessageState] = None
    # The notification property
    notification: Optional[str] = None
    # How the Enrollment left the Step; absent while it stands on it.
    outcome: Optional[StepOutcome] = None
    # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
    path_id: Optional[UUID] = None
    # The reachedAt property
    reached_at: Optional[datetime.datetime] = None
    # The recipientIds property
    recipient_ids: Optional[list[str]] = None
    # The retryAt property
    retry_at: Optional[datetime.datetime] = None
    # Why the Step, or its message, was skipped.
    skip_reason: Optional[StepSkipReason] = None
    # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
    step_id: Optional[UUID] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    target_automation_id: Optional[str] = None
    # Why a Wait until advanced immediately.
    went_on: Optional[WaitUntilWentOn] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentTimelineStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentTimelineStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentTimelineStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_step_kind import AutomationStepKind
        from .deferral_cause import DeferralCause
        from .enrollment_failure_kind import EnrollmentFailureKind
        from .enrollment_timeline_step_branch_outcomes import EnrollmentTimelineStep_branchOutcomes
        from .entry_verdict import EntryVerdict
        from .json_object import JsonObject
        from .step_message_state import StepMessageState
        from .step_outcome import StepOutcome
        from .step_skip_reason import StepSkipReason
        from .wait_until_went_on import WaitUntilWentOn

        from .automation_step_kind import AutomationStepKind
        from .deferral_cause import DeferralCause
        from .enrollment_failure_kind import EnrollmentFailureKind
        from .enrollment_timeline_step_branch_outcomes import EnrollmentTimelineStep_branchOutcomes
        from .entry_verdict import EntryVerdict
        from .json_object import JsonObject
        from .step_message_state import StepMessageState
        from .step_outcome import StepOutcome
        from .step_skip_reason import StepSkipReason
        from .wait_until_went_on import WaitUntilWentOn

        fields: dict[str, Callable[[Any], None]] = {
            "branchOutcomes": lambda n : setattr(self, 'branch_outcomes', n.get_object_value(EnrollmentTimelineStep_branchOutcomes)),
            "deferralCause": lambda n : setattr(self, 'deferral_cause', n.get_enum_value(DeferralCause)),
            "deferredSince": lambda n : setattr(self, 'deferred_since', n.get_datetime_value()),
            "dueAt": lambda n : setattr(self, 'due_at', n.get_datetime_value()),
            "entryVerdict": lambda n : setattr(self, 'entry_verdict', n.get_enum_value(EntryVerdict)),
            "failure": lambda n : setattr(self, 'failure', n.get_str_value()),
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "fieldValue": lambda n : setattr(self, 'field_value', n.get_object_value(JsonObject)),
            "httpFailure": lambda n : setattr(self, 'http_failure', n.get_enum_value(EnrollmentFailureKind)),
            "httpStatus": lambda n : setattr(self, 'http_status', n.get_int_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AutomationStepKind)),
            "leftAt": lambda n : setattr(self, 'left_at', n.get_datetime_value()),
            "messageState": lambda n : setattr(self, 'message_state', n.get_enum_value(StepMessageState)),
            "notification": lambda n : setattr(self, 'notification', n.get_str_value()),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(StepOutcome)),
            "pathId": lambda n : setattr(self, 'path_id', n.get_uuid_value()),
            "reachedAt": lambda n : setattr(self, 'reached_at', n.get_datetime_value()),
            "recipientIds": lambda n : setattr(self, 'recipient_ids', n.get_collection_of_primitive_values(str)),
            "retryAt": lambda n : setattr(self, 'retry_at', n.get_datetime_value()),
            "skipReason": lambda n : setattr(self, 'skip_reason', n.get_enum_value(StepSkipReason)),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
            "targetAutomationId": lambda n : setattr(self, 'target_automation_id', n.get_str_value()),
            "wentOn": lambda n : setattr(self, 'went_on', n.get_enum_value(WaitUntilWentOn)),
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
        writer.write_object_value("branchOutcomes", self.branch_outcomes)
        writer.write_enum_value("deferralCause", self.deferral_cause)
        writer.write_datetime_value("deferredSince", self.deferred_since)
        writer.write_datetime_value("dueAt", self.due_at)
        writer.write_enum_value("entryVerdict", self.entry_verdict)
        writer.write_str_value("failure", self.failure)
        writer.write_str_value("field", self.field)
        writer.write_object_value("fieldValue", self.field_value)
        writer.write_enum_value("httpFailure", self.http_failure)
        writer.write_int_value("httpStatus", self.http_status)
        writer.write_enum_value("kind", self.kind)
        writer.write_datetime_value("leftAt", self.left_at)
        writer.write_enum_value("messageState", self.message_state)
        writer.write_str_value("notification", self.notification)
        writer.write_enum_value("outcome", self.outcome)
        writer.write_uuid_value("pathId", self.path_id)
        writer.write_datetime_value("reachedAt", self.reached_at)
        writer.write_collection_of_primitive_values("recipientIds", self.recipient_ids)
        writer.write_datetime_value("retryAt", self.retry_at)
        writer.write_enum_value("skipReason", self.skip_reason)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_str_value("targetAutomationId", self.target_automation_id)
        writer.write_enum_value("wentOn", self.went_on)
        writer.write_additional_data_value(self.additional_data)
    

