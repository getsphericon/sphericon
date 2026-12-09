from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_outbound_message_sending_source import ContactExportOutboundMessage_sendingSource
    from .skipped_reason import SkippedReason

@dataclass
class ContactExportOutboundMessage(AdditionalDataHolder, BackedModel, Parsable):
    """
    Delivery metadata of one outbound message; the rendered message is not included
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Automation that produced the message
    automation_id: Optional[str] = None
    # Id of the automation Step that produced the message, the same in every version
    automation_step_id: Optional[str] = None
    # When the provider first reported the message bounced
    bounced_at: Optional[str] = None
    # Broadcast that produced the message
    broadcast_id: Optional[str] = None
    # True when the message went through a Test inbox: captured, not delivered
    captured: Optional[bool] = None
    # Channel the message was sent over
    channel: Optional[str] = None
    # When the send was claimed
    claimed_at: Optional[datetime.datetime] = None
    # When the contact first clicked a link of the message (a person, not a mail client)
    clicked_at: Optional[str] = None
    # When the provider first reported a spam complaint about the message
    complained_at: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the provider first reported the message delivered
    delivered_at: Optional[str] = None
    # Address the message was sent to
    destination: Optional[str] = None
    # Every address a message rendered once for several went to (a Telegram message to thecontact's chats), `destination` among them; null for a message to one
    destinations: Optional[list[str]] = None
    # What a failed message failed with
    failure: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # What kind of send produced the message
    kind: Optional[str] = None
    # When the contact first opened the message (a person, not a mail client)
    opened_at: Optional[str] = None
    # The provider's message id
    provider_message_id: Optional[str] = None
    # Sending domain
    sending_domain: Optional[str] = None
    # The unsubscribe Sending source; null for a transactional or confirmation message
    sending_source: Optional[ContactExportOutboundMessage_sendingSource] = None
    # When the message was sent
    sent_at: Optional[str] = None
    # Why a skipped message was skipped
    skipped_reason: Optional[SkippedReason] = None
    # Delivery status
    status: Optional[str] = None
    # Template the message was rendered from
    template_id: Optional[str] = None
    # Whether the message went out tracked: with an open pixel and its links rewritten, or itslinks made Short tracked links (ADR 0120). False for a message no render decided (skippedbefore its render, or not rendered yet)
    tracked: Optional[bool] = None
    # When a render decided whether the message goes out tracked; null for a message no renderdecided, and for one sent before the moment was recorded, which went out tracked
    tracking_decided_at: Optional[str] = None
    # When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace'sdefault turned to `dont_track`); null while it was not
    tracking_withdrawn_at: Optional[str] = None
    # When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after
    undelivered_at: Optional[str] = None
    # The provider's error code of the undelivered report (Twilio's ErrorCode)
    undelivered_code: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportOutboundMessage:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportOutboundMessage
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportOutboundMessage()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_outbound_message_sending_source import ContactExportOutboundMessage_sendingSource
        from .skipped_reason import SkippedReason

        from .contact_export_outbound_message_sending_source import ContactExportOutboundMessage_sendingSource
        from .skipped_reason import SkippedReason

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "automationStepId": lambda n : setattr(self, 'automation_step_id', n.get_str_value()),
            "bouncedAt": lambda n : setattr(self, 'bounced_at', n.get_str_value()),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_str_value()),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_str_value()),
            "claimedAt": lambda n : setattr(self, 'claimed_at', n.get_datetime_value()),
            "clickedAt": lambda n : setattr(self, 'clicked_at', n.get_str_value()),
            "complainedAt": lambda n : setattr(self, 'complained_at', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "deliveredAt": lambda n : setattr(self, 'delivered_at', n.get_str_value()),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "destinations": lambda n : setattr(self, 'destinations', n.get_collection_of_primitive_values(str)),
            "failure": lambda n : setattr(self, 'failure', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_str_value()),
            "openedAt": lambda n : setattr(self, 'opened_at', n.get_str_value()),
            "providerMessageId": lambda n : setattr(self, 'provider_message_id', n.get_str_value()),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_str_value()),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(ContactExportOutboundMessage_sendingSource)),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_str_value()),
            "skippedReason": lambda n : setattr(self, 'skipped_reason', n.get_enum_value(SkippedReason)),
            "status": lambda n : setattr(self, 'status', n.get_str_value()),
            "templateId": lambda n : setattr(self, 'template_id', n.get_str_value()),
            "tracked": lambda n : setattr(self, 'tracked', n.get_bool_value()),
            "trackingDecidedAt": lambda n : setattr(self, 'tracking_decided_at', n.get_str_value()),
            "trackingWithdrawnAt": lambda n : setattr(self, 'tracking_withdrawn_at', n.get_str_value()),
            "undeliveredAt": lambda n : setattr(self, 'undelivered_at', n.get_str_value()),
            "undeliveredCode": lambda n : setattr(self, 'undelivered_code', n.get_str_value()),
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
        writer.write_str_value("automationStepId", self.automation_step_id)
        writer.write_str_value("bouncedAt", self.bounced_at)
        writer.write_str_value("broadcastId", self.broadcast_id)
        writer.write_bool_value("captured", self.captured)
        writer.write_str_value("channel", self.channel)
        writer.write_datetime_value("claimedAt", self.claimed_at)
        writer.write_str_value("clickedAt", self.clicked_at)
        writer.write_str_value("complainedAt", self.complained_at)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("deliveredAt", self.delivered_at)
        writer.write_str_value("destination", self.destination)
        writer.write_collection_of_primitive_values("destinations", self.destinations)
        writer.write_str_value("failure", self.failure)
        writer.write_str_value("id", self.id)
        writer.write_str_value("kind", self.kind)
        writer.write_str_value("openedAt", self.opened_at)
        writer.write_str_value("providerMessageId", self.provider_message_id)
        writer.write_str_value("sendingDomain", self.sending_domain)
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_str_value("sentAt", self.sent_at)
        writer.write_enum_value("skippedReason", self.skipped_reason)
        writer.write_str_value("status", self.status)
        writer.write_str_value("templateId", self.template_id)
        writer.write_bool_value("tracked", self.tracked)
        writer.write_str_value("trackingDecidedAt", self.tracking_decided_at)
        writer.write_str_value("trackingWithdrawnAt", self.tracking_withdrawn_at)
        writer.write_str_value("undeliveredAt", self.undelivered_at)
        writer.write_str_value("undeliveredCode", self.undelivered_code)
        writer.write_additional_data_value(self.additional_data)
    

