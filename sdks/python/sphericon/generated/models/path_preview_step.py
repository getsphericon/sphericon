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
    from .entry_verdict import EntryVerdict
    from .json_object import JsonObject
    from .path_preview_send import PathPreviewSend
    from .path_preview_step_branch_outcomes import PathPreviewStep_branchOutcomes
    from .step_skip_reason import StepSkipReason
    from .wait_until_went_on import WaitUntilWentOn

@dataclass
class PathPreviewStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    One Step on the previewed path.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The branchOutcomes property
    branch_outcomes: Optional[PathPreviewStep_branchOutcomes] = None
    # The dueAt property
    due_at: Optional[datetime.datetime] = None
    # Why an Enroll, Set field or Notify step would be skipped.
    effect_reason: Optional[StepSkipReason] = None
    # What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
    entry_verdict: Optional[EntryVerdict] = None
    # The field property
    field: Optional[str] = None
    # A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface's Go code has one type forit rather than one per field.
    field_value: Optional[JsonObject] = None
    # The httpHost property
    http_host: Optional[str] = None
    # A Step's kind: its `type` in the automation.
    kind: Optional[AutomationStepKind] = None
    # The notification property
    notification: Optional[str] = None
    # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
    path_id: Optional[UUID] = None
    # The reachedAt property
    reached_at: Optional[datetime.datetime] = None
    # The recipientIds property
    recipient_ids: Optional[list[str]] = None
    # The message and sending verdict a send Step would have.
    send: Optional[PathPreviewSend] = None
    # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
    step_id: Optional[UUID] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    target_automation_id: Optional[str] = None
    # Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
    went_on: Optional[WaitUntilWentOn] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PathPreviewStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PathPreviewStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PathPreviewStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_step_kind import AutomationStepKind
        from .entry_verdict import EntryVerdict
        from .json_object import JsonObject
        from .path_preview_send import PathPreviewSend
        from .path_preview_step_branch_outcomes import PathPreviewStep_branchOutcomes
        from .step_skip_reason import StepSkipReason
        from .wait_until_went_on import WaitUntilWentOn

        from .automation_step_kind import AutomationStepKind
        from .entry_verdict import EntryVerdict
        from .json_object import JsonObject
        from .path_preview_send import PathPreviewSend
        from .path_preview_step_branch_outcomes import PathPreviewStep_branchOutcomes
        from .step_skip_reason import StepSkipReason
        from .wait_until_went_on import WaitUntilWentOn

        fields: dict[str, Callable[[Any], None]] = {
            "branchOutcomes": lambda n : setattr(self, 'branch_outcomes', n.get_object_value(PathPreviewStep_branchOutcomes)),
            "dueAt": lambda n : setattr(self, 'due_at', n.get_datetime_value()),
            "effectReason": lambda n : setattr(self, 'effect_reason', n.get_enum_value(StepSkipReason)),
            "entryVerdict": lambda n : setattr(self, 'entry_verdict', n.get_enum_value(EntryVerdict)),
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "fieldValue": lambda n : setattr(self, 'field_value', n.get_object_value(JsonObject)),
            "httpHost": lambda n : setattr(self, 'http_host', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AutomationStepKind)),
            "notification": lambda n : setattr(self, 'notification', n.get_str_value()),
            "pathId": lambda n : setattr(self, 'path_id', n.get_uuid_value()),
            "reachedAt": lambda n : setattr(self, 'reached_at', n.get_datetime_value()),
            "recipientIds": lambda n : setattr(self, 'recipient_ids', n.get_collection_of_primitive_values(str)),
            "send": lambda n : setattr(self, 'send', n.get_object_value(PathPreviewSend)),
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
        writer.write_datetime_value("dueAt", self.due_at)
        writer.write_enum_value("effectReason", self.effect_reason)
        writer.write_enum_value("entryVerdict", self.entry_verdict)
        writer.write_str_value("field", self.field)
        writer.write_object_value("fieldValue", self.field_value)
        writer.write_str_value("httpHost", self.http_host)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("notification", self.notification)
        writer.write_uuid_value("pathId", self.path_id)
        writer.write_datetime_value("reachedAt", self.reached_at)
        writer.write_collection_of_primitive_values("recipientIds", self.recipient_ids)
        writer.write_object_value("send", self.send)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_str_value("targetAutomationId", self.target_automation_id)
        writer.write_enum_value("wentOn", self.went_on)
        writer.write_additional_data_value(self.additional_data)
    

