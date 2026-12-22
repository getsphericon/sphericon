from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .message_delivery_channel import MessageDeliveryChannel
    from .message_delivery_webhook_data_destination import MessageDeliveryWebhookData_destination
    from .message_delivery_webhook_data_email import MessageDeliveryWebhookData_email
    from .message_delivery_webhook_data_error_code import MessageDeliveryWebhookData_errorCode
    from .message_delivery_webhook_data_provider_message_id import MessageDeliveryWebhookData_providerMessageId
    from .message_delivery_webhook_data_reason import MessageDeliveryWebhookData_reason
    from .message_delivery_webhook_data_sending_domain import MessageDeliveryWebhookData_sendingDomain
    from .message_surface import MessageSurface
    from .sending_source_kind import SendingSourceKind
    from .timestamp import Timestamp
    from .webhook_automation_step import WebhookAutomationStep

@dataclass
class MessageDeliveryWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    A delivery observation and the message references known when it was recorded.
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
    # Channels whose providers report final delivery.
    channel: Optional[MessageDeliveryChannel] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # The destination property
    destination: Optional[MessageDeliveryWebhookData_destination] = None
    # The email property
    email: Optional[MessageDeliveryWebhookData_email] = None
    # The enrollmentId property
    enrollment_id: Optional[EntityId] = None
    # The provider's code of an undelivered text
    error_code: Optional[MessageDeliveryWebhookData_errorCode] = None
    # The integrationId property
    integration_id: Optional[EntityId] = None
    # The observedAt property
    observed_at: Optional[Timestamp] = None
    # The outboundMessageId property
    outbound_message_id: Optional[EntityId] = None
    # The providerMessageId property
    provider_message_id: Optional[MessageDeliveryWebhookData_providerMessageId] = None
    # The reason property
    reason: Optional[MessageDeliveryWebhookData_reason] = None
    # The sendingDomain property
    sending_domain: Optional[MessageDeliveryWebhookData_sendingDomain] = None
    # The sendingSource property
    sending_source: Optional[SendingSourceKind] = None
    # The surface property
    surface: Optional[MessageSurface] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MessageDeliveryWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MessageDeliveryWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MessageDeliveryWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .message_delivery_channel import MessageDeliveryChannel
        from .message_delivery_webhook_data_destination import MessageDeliveryWebhookData_destination
        from .message_delivery_webhook_data_email import MessageDeliveryWebhookData_email
        from .message_delivery_webhook_data_error_code import MessageDeliveryWebhookData_errorCode
        from .message_delivery_webhook_data_provider_message_id import MessageDeliveryWebhookData_providerMessageId
        from .message_delivery_webhook_data_reason import MessageDeliveryWebhookData_reason
        from .message_delivery_webhook_data_sending_domain import MessageDeliveryWebhookData_sendingDomain
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp
        from .webhook_automation_step import WebhookAutomationStep

        from .entity_id import EntityId
        from .message_delivery_channel import MessageDeliveryChannel
        from .message_delivery_webhook_data_destination import MessageDeliveryWebhookData_destination
        from .message_delivery_webhook_data_email import MessageDeliveryWebhookData_email
        from .message_delivery_webhook_data_error_code import MessageDeliveryWebhookData_errorCode
        from .message_delivery_webhook_data_provider_message_id import MessageDeliveryWebhookData_providerMessageId
        from .message_delivery_webhook_data_reason import MessageDeliveryWebhookData_reason
        from .message_delivery_webhook_data_sending_domain import MessageDeliveryWebhookData_sendingDomain
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp
        from .webhook_automation_step import WebhookAutomationStep

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "automationStep": lambda n : setattr(self, 'automation_step', n.get_object_value(WebhookAutomationStep)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(MessageDeliveryChannel)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "destination": lambda n : setattr(self, 'destination', n.get_object_value(MessageDeliveryWebhookData_destination)),
            "email": lambda n : setattr(self, 'email', n.get_object_value(MessageDeliveryWebhookData_email)),
            "enrollmentId": lambda n : setattr(self, 'enrollment_id', n.get_object_value(EntityId)),
            "errorCode": lambda n : setattr(self, 'error_code', n.get_object_value(MessageDeliveryWebhookData_errorCode)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_object_value(Timestamp)),
            "outboundMessageId": lambda n : setattr(self, 'outbound_message_id', n.get_object_value(EntityId)),
            "providerMessageId": lambda n : setattr(self, 'provider_message_id', n.get_object_value(MessageDeliveryWebhookData_providerMessageId)),
            "reason": lambda n : setattr(self, 'reason', n.get_object_value(MessageDeliveryWebhookData_reason)),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_object_value(MessageDeliveryWebhookData_sendingDomain)),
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
        writer.write_object_value("errorCode", self.error_code)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_object_value("observedAt", self.observed_at)
        writer.write_object_value("outboundMessageId", self.outbound_message_id)
        writer.write_object_value("providerMessageId", self.provider_message_id)
        writer.write_object_value("reason", self.reason)
        writer.write_object_value("sendingDomain", self.sending_domain)
        writer.write_enum_value("sendingSource", self.sending_source)
        writer.write_enum_value("surface", self.surface)
        writer.write_additional_data_value(self.additional_data)
    

