from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_state_channel import ChannelStateChannel
    from .entity_id import EntityId
    from .message_outcome_reason import MessageOutcomeReason
    from .message_outcome_webhook_data_destination import MessageOutcomeWebhookData_destination
    from .message_outcome_webhook_data_email import MessageOutcomeWebhookData_email
    from .message_outcome_webhook_data_provider_message_id import MessageOutcomeWebhookData_providerMessageId
    from .message_outcome_webhook_data_sending_domain import MessageOutcomeWebhookData_sendingDomain
    from .message_surface import MessageSurface
    from .sending_source_kind import SendingSourceKind
    from .webhook_automation_step import WebhookAutomationStep

@dataclass
class MessageOutcomeWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The final outcome of one logical Outbound message.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The automationId property
    automation_id: Optional[EntityId] = None
    # The automationStep property
    automation_step: Optional[WebhookAutomationStep] = None
    # The broadcastId property
    broadcast_id: Optional[EntityId] = None
    # The captured property
    captured: Optional[bool] = None
    # A Channel a Contact has a Channel state on
    channel: Optional[ChannelStateChannel] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # The destination property
    destination: Optional[MessageOutcomeWebhookData_destination] = None
    # The email property
    email: Optional[MessageOutcomeWebhookData_email] = None
    # The enrollmentId property
    enrollment_id: Optional[EntityId] = None
    # The integrationId property
    integration_id: Optional[EntityId] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    outbound_message_id: Optional[str] = None
    # The providerMessageId property
    provider_message_id: Optional[MessageOutcomeWebhookData_providerMessageId] = None
    # The reason property
    reason: Optional[MessageOutcomeReason] = None
    # The sendingDomain property
    sending_domain: Optional[MessageOutcomeWebhookData_sendingDomain] = None
    # The sendingSource property
    sending_source: Optional[SendingSourceKind] = None
    # The part of the product that asked for a send: the kind of its Outbound message, or a Test send
    surface: Optional[MessageSurface] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MessageOutcomeWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MessageOutcomeWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MessageOutcomeWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_state_channel import ChannelStateChannel
        from .entity_id import EntityId
        from .message_outcome_reason import MessageOutcomeReason
        from .message_outcome_webhook_data_destination import MessageOutcomeWebhookData_destination
        from .message_outcome_webhook_data_email import MessageOutcomeWebhookData_email
        from .message_outcome_webhook_data_provider_message_id import MessageOutcomeWebhookData_providerMessageId
        from .message_outcome_webhook_data_sending_domain import MessageOutcomeWebhookData_sendingDomain
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .webhook_automation_step import WebhookAutomationStep

        from .channel_state_channel import ChannelStateChannel
        from .entity_id import EntityId
        from .message_outcome_reason import MessageOutcomeReason
        from .message_outcome_webhook_data_destination import MessageOutcomeWebhookData_destination
        from .message_outcome_webhook_data_email import MessageOutcomeWebhookData_email
        from .message_outcome_webhook_data_provider_message_id import MessageOutcomeWebhookData_providerMessageId
        from .message_outcome_webhook_data_sending_domain import MessageOutcomeWebhookData_sendingDomain
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .webhook_automation_step import WebhookAutomationStep

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "automationStep": lambda n : setattr(self, 'automation_step', n.get_object_value(WebhookAutomationStep)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "destination": lambda n : setattr(self, 'destination', n.get_object_value(MessageOutcomeWebhookData_destination)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(MessageOutcomeWebhookData_email)),
            "enrollmentId": lambda n : setattr(self, 'enrollment_id', n.get_object_value(EntityId)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "outboundMessageId": lambda n : setattr(self, 'outbound_message_id', n.get_str_value()),
            "providerMessageId": lambda n : setattr(self, 'provider_message_id', n.get_object_value(MessageOutcomeWebhookData_providerMessageId)),
            "reason": lambda n : setattr(self, 'reason', n.get_enum_value(MessageOutcomeReason)),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_object_value(MessageOutcomeWebhookData_sendingDomain)),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_enum_value(SendingSourceKind)),
            "surface": lambda n : setattr(self, 'surface', n.get_enum_value(MessageSurface)),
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
        writer.write_object_value("automationId", self.automation_id)
        writer.write_object_value("automationStep", self.automation_step)
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_bool_value("captured", self.captured)
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("contactId", self.contact_id)
        writer.write_object_value("destination", self.destination)
        writer.write_object_value("email", self.email)
        writer.write_object_value("enrollmentId", self.enrollment_id)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_str_value("outboundMessageId", self.outbound_message_id)
        writer.write_object_value("providerMessageId", self.provider_message_id)
        writer.write_enum_value("reason", self.reason)
        writer.write_object_value("sendingDomain", self.sending_domain)
        writer.write_enum_value("sendingSource", self.sending_source)
        writer.write_enum_value("surface", self.surface)
        writer.write_additional_data_value(self.additional_data)
    

