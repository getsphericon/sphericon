from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .abuse_warning import AbuseWarning
    from .attention_automation_object import AttentionAutomationObject
    from .attention_bounces import AttentionBounces
    from .attention_content_refusals import AttentionContentRefusals
    from .attention_item_status_code import AttentionItem_statusCode
    from .attention_kind import AttentionKind
    from .attention_object import AttentionObject
    from .attention_severity import AttentionSeverity
    from .hold_reason import HoldReason
    from .mailbox_provider import MailboxProvider
    from .timestamp import Timestamp

@dataclass
class AttentionItem(AdditionalDataHolder, BackedModel, Parsable):
    """
    One current item in the Workspace's Needs attention report.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
    abuse: Optional[AbuseWarning] = None
    # Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
    affected_automations: Optional[list[AttentionAutomationObject]] = None
    # The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
    bounces: Optional[AttentionBounces] = None
    # The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
    content_refusals: Optional[AttentionContentRefusals] = None
    # How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
    count: Optional[int] = None
    # The reason a broadcast is held or an automation cannot send.
    hold_reason: Optional[HoldReason] = None
    # What a Needs attention item is about
    kind: Optional[AttentionKind] = None
    # The Mailbox provider that rejects the Sending domain's mail, set on a `mailboxProviderRejectsSendingDomain` item only.
    mailbox_provider: Optional[MailboxProvider] = None
    # The affected object, null when the console's item has no individual object.
    object: Optional[AttentionObject] = None
    # What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
    severity: Optional[AttentionSeverity] = None
    # When the problem began, when known.
    since: Optional[Timestamp] = None
    # The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider's answer is left out: it can quote the recipient's address.
    status_code: Optional[AttentionItem_statusCode] = None
    # The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
    stream_id: Optional[str] = None
    # The name the adapter's manifest last gave that Import stream
    stream_name: Optional[str] = None
    # The topic a `connectionTopicNotOffered` item is about, by its stable identifier
    topic_id: Optional[str] = None
    # The name the adapter's manifest last gave that topic
    topic_name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionItem:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionItem
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttentionItem()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .abuse_warning import AbuseWarning
        from .attention_automation_object import AttentionAutomationObject
        from .attention_bounces import AttentionBounces
        from .attention_content_refusals import AttentionContentRefusals
        from .attention_item_status_code import AttentionItem_statusCode
        from .attention_kind import AttentionKind
        from .attention_object import AttentionObject
        from .attention_severity import AttentionSeverity
        from .hold_reason import HoldReason
        from .mailbox_provider import MailboxProvider
        from .timestamp import Timestamp

        from .abuse_warning import AbuseWarning
        from .attention_automation_object import AttentionAutomationObject
        from .attention_bounces import AttentionBounces
        from .attention_content_refusals import AttentionContentRefusals
        from .attention_item_status_code import AttentionItem_statusCode
        from .attention_kind import AttentionKind
        from .attention_object import AttentionObject
        from .attention_severity import AttentionSeverity
        from .hold_reason import HoldReason
        from .mailbox_provider import MailboxProvider
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "abuse": lambda n : setattr(self, 'abuse', n.get_object_value(AbuseWarning)),
            "affectedAutomations": lambda n : setattr(self, 'affected_automations', n.get_collection_of_object_values(AttentionAutomationObject)),
            "bounces": lambda n : setattr(self, 'bounces', n.get_object_value(AttentionBounces)),
            "contentRefusals": lambda n : setattr(self, 'content_refusals', n.get_object_value(AttentionContentRefusals)),
            "count": lambda n : setattr(self, 'count', n.get_int_value()),
            "holdReason": lambda n : setattr(self, 'hold_reason', n.get_enum_value(HoldReason)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AttentionKind)),
            "mailboxProvider": lambda n : setattr(self, 'mailbox_provider', n.get_enum_value(MailboxProvider)),
            "object": lambda n : setattr(self, 'object', n.get_object_value(AttentionObject)),
            "severity": lambda n : setattr(self, 'severity', n.get_enum_value(AttentionSeverity)),
            "since": lambda n : setattr(self, 'since', n.get_object_value(Timestamp)),
            "statusCode": lambda n : setattr(self, 'status_code', n.get_object_value(AttentionItem_statusCode)),
            "streamId": lambda n : setattr(self, 'stream_id', n.get_str_value()),
            "streamName": lambda n : setattr(self, 'stream_name', n.get_str_value()),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_str_value()),
            "topicName": lambda n : setattr(self, 'topic_name', n.get_str_value()),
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
        writer.write_object_value("abuse", self.abuse)
        writer.write_collection_of_object_values("affectedAutomations", self.affected_automations)
        writer.write_object_value("bounces", self.bounces)
        writer.write_object_value("contentRefusals", self.content_refusals)
        writer.write_int_value("count", self.count)
        writer.write_enum_value("holdReason", self.hold_reason)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("mailboxProvider", self.mailbox_provider)
        writer.write_object_value("object", self.object)
        writer.write_enum_value("severity", self.severity)
        writer.write_object_value("since", self.since)
        writer.write_object_value("statusCode", self.status_code)
        writer.write_str_value("streamId", self.stream_id)
        writer.write_str_value("streamName", self.stream_name)
        writer.write_str_value("topicId", self.topic_id)
        writer.write_str_value("topicName", self.topic_name)
        writer.write_additional_data_value(self.additional_data)
    

