from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .deferral_cause_count import DeferralCauseCount
    from .skipped_reason_count import SkippedReasonCount

@dataclass
class BroadcastFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The delivery figures every Channel reports of a broadcast, derived from its recipients and theirmessages: a Broadcast's summary answers them, and each Channel's figures on /site spread them besidethe figures of its own (ADR 0210).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
    cancelled_count: Optional[int] = None
    # Unique clicks ÷ tracked messages sent (0–1)
    click_rate: Optional[float] = None
    # Tracked messages that were clicked
    clicked_count: Optional[int] = None
    # Messages that failed to send
    failed_count: Optional[int] = None
    # Send failures ÷ recipients targeted (0–1)
    failure_rate: Optional[float] = None
    # Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
    pending_count: Optional[int] = None
    # Number of recipients the broadcast targets
    recipients_total: Optional[int] = None
    # Messages successfully handed to the provider
    sent_count: Optional[int] = None
    # The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
    skipped_by_reason: Optional[list[SkippedReasonCount]] = None
    # Recipients skipped at send time: no destination any more, or an opt-out that landed after planning
    skipped_count: Optional[int] = None
    # Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
    unconfirmed_count: Optional[int] = None
    # Unsubscribes ÷ messages sent (0–1)
    unsubscribe_rate: Optional[float] = None
    # Recipients that unsubscribed via this broadcast
    unsubscribed_count: Optional[int] = None
    # Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no click figure, and the tracked messages are the sent count less these.
    untracked_count: Optional[int] = None
    # The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
    waiting_by_cause: Optional[list[DeferralCauseCount]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BroadcastFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .deferral_cause_count import DeferralCauseCount
        from .skipped_reason_count import SkippedReasonCount

        from .deferral_cause_count import DeferralCauseCount
        from .skipped_reason_count import SkippedReasonCount

        fields: dict[str, Callable[[Any], None]] = {
            "cancelledCount": lambda n : setattr(self, 'cancelled_count', n.get_int_value()),
            "clickRate": lambda n : setattr(self, 'click_rate', n.get_float_value()),
            "clickedCount": lambda n : setattr(self, 'clicked_count', n.get_int_value()),
            "failedCount": lambda n : setattr(self, 'failed_count', n.get_int_value()),
            "failureRate": lambda n : setattr(self, 'failure_rate', n.get_float_value()),
            "pendingCount": lambda n : setattr(self, 'pending_count', n.get_int_value()),
            "recipientsTotal": lambda n : setattr(self, 'recipients_total', n.get_int_value()),
            "sentCount": lambda n : setattr(self, 'sent_count', n.get_int_value()),
            "skippedByReason": lambda n : setattr(self, 'skipped_by_reason', n.get_collection_of_object_values(SkippedReasonCount)),
            "skippedCount": lambda n : setattr(self, 'skipped_count', n.get_int_value()),
            "unconfirmedCount": lambda n : setattr(self, 'unconfirmed_count', n.get_int_value()),
            "unsubscribeRate": lambda n : setattr(self, 'unsubscribe_rate', n.get_float_value()),
            "unsubscribedCount": lambda n : setattr(self, 'unsubscribed_count', n.get_int_value()),
            "untrackedCount": lambda n : setattr(self, 'untracked_count', n.get_int_value()),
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
        writer.write_int_value("cancelledCount", self.cancelled_count)
        writer.write_float_value("clickRate", self.click_rate)
        writer.write_int_value("clickedCount", self.clicked_count)
        writer.write_int_value("failedCount", self.failed_count)
        writer.write_float_value("failureRate", self.failure_rate)
        writer.write_int_value("pendingCount", self.pending_count)
        writer.write_int_value("recipientsTotal", self.recipients_total)
        writer.write_int_value("sentCount", self.sent_count)
        writer.write_collection_of_object_values("skippedByReason", self.skipped_by_reason)
        writer.write_int_value("skippedCount", self.skipped_count)
        writer.write_int_value("unconfirmedCount", self.unconfirmed_count)
        writer.write_float_value("unsubscribeRate", self.unsubscribe_rate)
        writer.write_int_value("unsubscribedCount", self.unsubscribed_count)
        writer.write_int_value("untrackedCount", self.untracked_count)
        writer.write_collection_of_object_values("waitingByCause", self.waiting_by_cause)
        writer.write_additional_data_value(self.additional_data)
    

