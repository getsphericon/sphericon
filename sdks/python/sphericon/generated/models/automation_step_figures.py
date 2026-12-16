from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_channel_figures import AutomationChannelFigures
    from .deferral_cause_count import DeferralCauseCount
    from .revenue_per_recipient import RevenuePerRecipient
    from .skipped_reason_count import SkippedReasonCount

@dataclass
class AutomationStepFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The messages of one send Step, over every version that had it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Delivery and engagement on the Step's Channel across its sending versions
    figures: Optional[AutomationChannelFigures] = None
    # The revenue of the Orders credited to clicks of the Step's messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps' amounts and tracked messages add up to the automation's `revenuePerRecipient`
    revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # Messages the provider accepted
    sent: Optional[int] = None
    # Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
    single_zone: Optional[int] = None
    # Messages skipped: the contact had no address on the step's Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
    skipped: Optional[int] = None
    # The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
    skipped_by_reason: Optional[list[SkippedReasonCount]] = None
    # The Step's id, the same in every version
    step_id: Optional[UUID] = None
    # Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
    unconfirmed: Optional[int] = None
    # The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
    waiting_by_cause: Optional[list[DeferralCauseCount]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStepFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStepFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationStepFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_channel_figures import AutomationChannelFigures
        from .deferral_cause_count import DeferralCauseCount
        from .revenue_per_recipient import RevenuePerRecipient
        from .skipped_reason_count import SkippedReasonCount

        from .automation_channel_figures import AutomationChannelFigures
        from .deferral_cause_count import DeferralCauseCount
        from .revenue_per_recipient import RevenuePerRecipient
        from .skipped_reason_count import SkippedReasonCount

        fields: dict[str, Callable[[Any], None]] = {
            "figures": lambda n : setattr(self, 'figures', n.get_object_value(AutomationChannelFigures)),
            "revenuePerRecipient": lambda n : setattr(self, 'revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "sent": lambda n : setattr(self, 'sent', n.get_int_value()),
            "singleZone": lambda n : setattr(self, 'single_zone', n.get_int_value()),
            "skipped": lambda n : setattr(self, 'skipped', n.get_int_value()),
            "skippedByReason": lambda n : setattr(self, 'skipped_by_reason', n.get_collection_of_object_values(SkippedReasonCount)),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
            "unconfirmed": lambda n : setattr(self, 'unconfirmed', n.get_int_value()),
            "waitingByCause": lambda n : setattr(self, 'waiting_by_cause', n.get_collection_of_object_values(DeferralCauseCount)),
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
        writer.write_object_value("figures", self.figures)
        writer.write_object_value("revenuePerRecipient", self.revenue_per_recipient)
        writer.write_int_value("sent", self.sent)
        writer.write_int_value("singleZone", self.single_zone)
        writer.write_int_value("skipped", self.skipped)
        writer.write_collection_of_object_values("skippedByReason", self.skipped_by_reason)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_int_value("unconfirmed", self.unconfirmed)
        writer.write_collection_of_object_values("waitingByCause", self.waiting_by_cause)
        writer.write_additional_data_value(self.additional_data)
    

