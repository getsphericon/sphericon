from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_period_results_average_duration_seconds import AutomationPeriodResults_averageDurationSeconds
    from .automation_skipped_counts import AutomationSkippedCounts
    from .message_revenue import MessageRevenue
    from .revenue_per_recipient import RevenuePerRecipient

@dataclass
class AutomationPeriodResults(AdditionalDataHolder, BackedModel, Parsable):
    """
    One period of an automation's results. Each count is what happened in the period: anenrollment counts as entered on the Report day it began and under its outcome on the Report dayit ended, whenever it began, so an enrollment still running counts as entered only.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
    average_duration_seconds: Optional[AutomationPeriodResults_averageDurationSeconds] = None
    # Enrollments that walked every step and ended in it
    completed: Optional[int] = None
    # Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
    contacts: Optional[int] = None
    # Enrollments that began: their triggering Event occurred in it
    entered: Optional[int] = None
    # Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
    exited: Optional[int] = None
    # Enrollments that ended in it on a step that failed
    failed: Optional[int] = None
    # The period's first Report day, `YYYY-MM-DD` in the Workspace time zone
    from_: Optional[str] = None
    # Enrollments that ended in it because their goal event was recorded
    goal_reached: Optional[int] = None
    # The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
    revenue: Optional[MessageRevenue] = None
    # The period's send cohort (ADR 0191): the revenue credited to clicks of the automation'smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
    revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
    skipped: Optional[AutomationSkippedCounts] = None
    # The period's last Report day, included
    to: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationPeriodResults:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationPeriodResults
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationPeriodResults()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_period_results_average_duration_seconds import AutomationPeriodResults_averageDurationSeconds
        from .automation_skipped_counts import AutomationSkippedCounts
        from .message_revenue import MessageRevenue
        from .revenue_per_recipient import RevenuePerRecipient

        from .automation_period_results_average_duration_seconds import AutomationPeriodResults_averageDurationSeconds
        from .automation_skipped_counts import AutomationSkippedCounts
        from .message_revenue import MessageRevenue
        from .revenue_per_recipient import RevenuePerRecipient

        fields: dict[str, Callable[[Any], None]] = {
            "averageDurationSeconds": lambda n : setattr(self, 'average_duration_seconds', n.get_object_value(AutomationPeriodResults_averageDurationSeconds)),
            "completed": lambda n : setattr(self, 'completed', n.get_int_value()),
            "contacts": lambda n : setattr(self, 'contacts', n.get_int_value()),
            "entered": lambda n : setattr(self, 'entered', n.get_int_value()),
            "exited": lambda n : setattr(self, 'exited', n.get_int_value()),
            "failed": lambda n : setattr(self, 'failed', n.get_int_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "goalReached": lambda n : setattr(self, 'goal_reached', n.get_int_value()),
            "revenue": lambda n : setattr(self, 'revenue', n.get_object_value(MessageRevenue)),
            "revenuePerRecipient": lambda n : setattr(self, 'revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "skipped": lambda n : setattr(self, 'skipped', n.get_object_value(AutomationSkippedCounts)),
            "to": lambda n : setattr(self, 'to', n.get_str_value()),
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
        writer.write_object_value("averageDurationSeconds", self.average_duration_seconds)
        writer.write_int_value("completed", self.completed)
        writer.write_int_value("contacts", self.contacts)
        writer.write_int_value("entered", self.entered)
        writer.write_int_value("exited", self.exited)
        writer.write_int_value("failed", self.failed)
        writer.write_str_value("from", self.from_)
        writer.write_int_value("goalReached", self.goal_reached)
        writer.write_object_value("revenue", self.revenue)
        writer.write_object_value("revenuePerRecipient", self.revenue_per_recipient)
        writer.write_object_value("skipped", self.skipped)
        writer.write_str_value("to", self.to)
        writer.write_additional_data_value(self.additional_data)
    

