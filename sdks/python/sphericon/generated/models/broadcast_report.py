from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_report_bounced_count import BroadcastReport_bouncedCount
    from .broadcast_report_captured_count import BroadcastReport_capturedCount
    from .broadcast_report_complained_count import BroadcastReport_complainedCount
    from .broadcast_report_delivered_count import BroadcastReport_deliveredCount
    from .broadcast_report_single_zone_count import BroadcastReport_singleZoneCount
    from .broadcast_report_undelivered_count import BroadcastReport_undeliveredCount
    from .broadcast_send_state import BroadcastSendState
    from .deferral_cause_count import DeferralCauseCount
    from .hold_reason import HoldReason
    from .mailbox_provider_figures import MailboxProviderFigures
    from .message_revenue import MessageRevenue
    from .open_count import OpenCount
    from .open_rate import OpenRate
    from .revenue_per_recipient import RevenuePerRecipient
    from .skipped_reason_count import SkippedReasonCount
    from .timestamp import Timestamp

@dataclass
class BroadcastReport(AdditionalDataHolder, BackedModel, Parsable):
    """
    Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast's Channel doesnot report is null, never zero: Telegram reports no delivered, opened, bounced or complainedcount and so no open rate; SMS reports delivered and undelivered, and no opened, bounced orcomplained count or open rate; only SMS reports undelivered.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
    bounced_count: Optional[BroadcastReport_bouncedCount] = None
    # Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
    cancelled_count: Optional[int] = None
    # Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
    captured_count: Optional[BroadcastReport_capturedCount] = None
    # Unique clicks ÷ tracked messages sent (0-1)
    click_rate: Optional[float] = None
    # Tracked messages that were clicked
    clicked_count: Optional[int] = None
    # Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
    complained_count: Optional[BroadcastReport_complainedCount] = None
    # Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
    delivered_count: Optional[BroadcastReport_deliveredCount] = None
    # Messages that failed to send
    failed_count: Optional[int] = None
    # When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
    first_due_at: Optional[Timestamp] = None
    # Why sending is currently held, when it is
    hold_reason: Optional[HoldReason] = None
    # When the last recipient is due; null unless a local-time broadcast has been frozen
    last_due_at: Optional[Timestamp] = None
    # Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
    machine_opened_count: Optional[OpenCount] = None
    # The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
    mailbox_providers: Optional[list[MailboxProviderFigures]] = None
    # The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
    not_yet_due_count: Optional[int] = None
    # Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens
    open_rate: Optional[OpenRate] = None
    # Tracked messages that were opened; null on a Channel that cannot tell
    opened_count: Optional[OpenCount] = None
    # Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
    pending_count: Optional[int] = None
    # Recipients the broadcast targets
    recipients_total: Optional[int] = None
    # Orders credited to the broadcast and their net revenue (ADR 0064)
    revenue: Optional[MessageRevenue] = None
    # The broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
    revenue_per_recipient: Optional[RevenuePerRecipient] = None
    # Where the broadcast is in its sending
    send_state: Optional[BroadcastSendState] = None
    # Messages handed to the provider
    sent_count: Optional[int] = None
    # Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
    single_zone_count: Optional[BroadcastReport_singleZoneCount] = None
    # The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
    skipped_by_reason: Optional[list[SkippedReasonCount]] = None
    # Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
    skipped_count: Optional[int] = None
    # Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
    unconfirmed_count: Optional[int] = None
    # Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
    undelivered_count: Optional[BroadcastReport_undeliveredCount] = None
    # Recipients that unsubscribed via this broadcast
    unsubscribed_count: Optional[int] = None
    # Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
    untracked_count: Optional[int] = None
    # The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
    waiting_by_cause: Optional[list[DeferralCauseCount]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastReport:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastReport
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BroadcastReport()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_report_bounced_count import BroadcastReport_bouncedCount
        from .broadcast_report_captured_count import BroadcastReport_capturedCount
        from .broadcast_report_complained_count import BroadcastReport_complainedCount
        from .broadcast_report_delivered_count import BroadcastReport_deliveredCount
        from .broadcast_report_single_zone_count import BroadcastReport_singleZoneCount
        from .broadcast_report_undelivered_count import BroadcastReport_undeliveredCount
        from .broadcast_send_state import BroadcastSendState
        from .deferral_cause_count import DeferralCauseCount
        from .hold_reason import HoldReason
        from .mailbox_provider_figures import MailboxProviderFigures
        from .message_revenue import MessageRevenue
        from .open_count import OpenCount
        from .open_rate import OpenRate
        from .revenue_per_recipient import RevenuePerRecipient
        from .skipped_reason_count import SkippedReasonCount
        from .timestamp import Timestamp

        from .broadcast_report_bounced_count import BroadcastReport_bouncedCount
        from .broadcast_report_captured_count import BroadcastReport_capturedCount
        from .broadcast_report_complained_count import BroadcastReport_complainedCount
        from .broadcast_report_delivered_count import BroadcastReport_deliveredCount
        from .broadcast_report_single_zone_count import BroadcastReport_singleZoneCount
        from .broadcast_report_undelivered_count import BroadcastReport_undeliveredCount
        from .broadcast_send_state import BroadcastSendState
        from .deferral_cause_count import DeferralCauseCount
        from .hold_reason import HoldReason
        from .mailbox_provider_figures import MailboxProviderFigures
        from .message_revenue import MessageRevenue
        from .open_count import OpenCount
        from .open_rate import OpenRate
        from .revenue_per_recipient import RevenuePerRecipient
        from .skipped_reason_count import SkippedReasonCount
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "bouncedCount": lambda n : setattr(self, 'bounced_count', n.get_object_value(BroadcastReport_bouncedCount)),
            "cancelledCount": lambda n : setattr(self, 'cancelled_count', n.get_int_value()),
            "capturedCount": lambda n : setattr(self, 'captured_count', n.get_object_value(BroadcastReport_capturedCount)),
            "clickRate": lambda n : setattr(self, 'click_rate', n.get_float_value()),
            "clickedCount": lambda n : setattr(self, 'clicked_count', n.get_int_value()),
            "complainedCount": lambda n : setattr(self, 'complained_count', n.get_object_value(BroadcastReport_complainedCount)),
            "deliveredCount": lambda n : setattr(self, 'delivered_count', n.get_object_value(BroadcastReport_deliveredCount)),
            "failedCount": lambda n : setattr(self, 'failed_count', n.get_int_value()),
            "firstDueAt": lambda n : setattr(self, 'first_due_at', n.get_object_value(Timestamp)),
            "holdReason": lambda n : setattr(self, 'hold_reason', n.get_enum_value(HoldReason)),
            "lastDueAt": lambda n : setattr(self, 'last_due_at', n.get_object_value(Timestamp)),
            "machineOpenedCount": lambda n : setattr(self, 'machine_opened_count', n.get_object_value(OpenCount)),
            "mailboxProviders": lambda n : setattr(self, 'mailbox_providers', n.get_collection_of_object_values(MailboxProviderFigures)),
            "notYetDueCount": lambda n : setattr(self, 'not_yet_due_count', n.get_int_value()),
            "openRate": lambda n : setattr(self, 'open_rate', n.get_object_value(OpenRate)),
            "openedCount": lambda n : setattr(self, 'opened_count', n.get_object_value(OpenCount)),
            "pendingCount": lambda n : setattr(self, 'pending_count', n.get_int_value()),
            "recipientsTotal": lambda n : setattr(self, 'recipients_total', n.get_int_value()),
            "revenue": lambda n : setattr(self, 'revenue', n.get_object_value(MessageRevenue)),
            "revenuePerRecipient": lambda n : setattr(self, 'revenue_per_recipient', n.get_object_value(RevenuePerRecipient)),
            "sendState": lambda n : setattr(self, 'send_state', n.get_enum_value(BroadcastSendState)),
            "sentCount": lambda n : setattr(self, 'sent_count', n.get_int_value()),
            "singleZoneCount": lambda n : setattr(self, 'single_zone_count', n.get_object_value(BroadcastReport_singleZoneCount)),
            "skippedByReason": lambda n : setattr(self, 'skipped_by_reason', n.get_collection_of_object_values(SkippedReasonCount)),
            "skippedCount": lambda n : setattr(self, 'skipped_count', n.get_int_value()),
            "unconfirmedCount": lambda n : setattr(self, 'unconfirmed_count', n.get_int_value()),
            "undeliveredCount": lambda n : setattr(self, 'undelivered_count', n.get_object_value(BroadcastReport_undeliveredCount)),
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
        writer.write_object_value("bouncedCount", self.bounced_count)
        writer.write_int_value("cancelledCount", self.cancelled_count)
        writer.write_object_value("capturedCount", self.captured_count)
        writer.write_float_value("clickRate", self.click_rate)
        writer.write_int_value("clickedCount", self.clicked_count)
        writer.write_object_value("complainedCount", self.complained_count)
        writer.write_object_value("deliveredCount", self.delivered_count)
        writer.write_int_value("failedCount", self.failed_count)
        writer.write_object_value("firstDueAt", self.first_due_at)
        writer.write_enum_value("holdReason", self.hold_reason)
        writer.write_object_value("lastDueAt", self.last_due_at)
        writer.write_object_value("machineOpenedCount", self.machine_opened_count)
        writer.write_collection_of_object_values("mailboxProviders", self.mailbox_providers)
        writer.write_int_value("notYetDueCount", self.not_yet_due_count)
        writer.write_object_value("openRate", self.open_rate)
        writer.write_object_value("openedCount", self.opened_count)
        writer.write_int_value("pendingCount", self.pending_count)
        writer.write_int_value("recipientsTotal", self.recipients_total)
        writer.write_object_value("revenue", self.revenue)
        writer.write_object_value("revenuePerRecipient", self.revenue_per_recipient)
        writer.write_enum_value("sendState", self.send_state)
        writer.write_int_value("sentCount", self.sent_count)
        writer.write_object_value("singleZoneCount", self.single_zone_count)
        writer.write_collection_of_object_values("skippedByReason", self.skipped_by_reason)
        writer.write_int_value("skippedCount", self.skipped_count)
        writer.write_int_value("unconfirmedCount", self.unconfirmed_count)
        writer.write_object_value("undeliveredCount", self.undelivered_count)
        writer.write_int_value("unsubscribedCount", self.unsubscribed_count)
        writer.write_int_value("untrackedCount", self.untracked_count)
        writer.write_collection_of_object_values("waitingByCause", self.waiting_by_cause)
        writer.write_additional_data_value(self.additional_data)
    

