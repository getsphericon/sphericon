from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .bounce_kind import BounceKind
    from .email_delivery_webhook_data_provider import EmailDeliveryWebhookData_provider
    from .email_delivery_webhook_data_provider_message_id import EmailDeliveryWebhookData_providerMessageId
    from .email_delivery_webhook_data_reason import EmailDeliveryWebhookData_reason
    from .email_delivery_webhook_data_sending_domain import EmailDeliveryWebhookData_sendingDomain
    from .email_delivery_webhook_data_status_code import EmailDeliveryWebhookData_statusCode
    from .entity_id import EntityId
    from .message_surface import MessageSurface
    from .sending_source_kind import SendingSourceKind
    from .timestamp import Timestamp

@dataclass
class EmailDeliveryWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `email.delayed`, `email.dropped`, `email.bounced` and `email.complained`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The automationId property
    automation_id: Optional[EntityId] = None
    # `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
    bounce_kind: Optional[BounceKind] = None
    # The broadcastId property
    broadcast_id: Optional[EntityId] = None
    # Whether the email went to a sender that delivers nowhere outside (a Test inbox)
    captured: Optional[bool] = None
    # The Contact of the address; null when the address belongs to no Contact
    contact_id: Optional[EntityId] = None
    # The address the email went to
    email: Optional[str] = None
    # When the provider observed it
    observed_at: Optional[Timestamp] = None
    # The Message the report was linked to
    outbound_message_id: Optional[EntityId] = None
    # The provider that reported it, its id in the provider catalog
    provider: Optional[EmailDeliveryWebhookData_provider] = None
    # The provider's id of the message
    provider_message_id: Optional[EmailDeliveryWebhookData_providerMessageId] = None
    # The provider's short explanation of a bounce, delay or drop
    reason: Optional[EmailDeliveryWebhookData_reason] = None
    # The Sending domain the email was sent from
    sending_domain: Optional[EmailDeliveryWebhookData_sendingDomain] = None
    # The sendingSource property
    sending_source: Optional[SendingSourceKind] = None
    # The RFC 3463 status code of a bounce
    status_code: Optional[EmailDeliveryWebhookData_statusCode] = None
    # The surface that sent the email
    surface: Optional[MessageSurface] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailDeliveryWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailDeliveryWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailDeliveryWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .bounce_kind import BounceKind
        from .email_delivery_webhook_data_provider import EmailDeliveryWebhookData_provider
        from .email_delivery_webhook_data_provider_message_id import EmailDeliveryWebhookData_providerMessageId
        from .email_delivery_webhook_data_reason import EmailDeliveryWebhookData_reason
        from .email_delivery_webhook_data_sending_domain import EmailDeliveryWebhookData_sendingDomain
        from .email_delivery_webhook_data_status_code import EmailDeliveryWebhookData_statusCode
        from .entity_id import EntityId
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp

        from .bounce_kind import BounceKind
        from .email_delivery_webhook_data_provider import EmailDeliveryWebhookData_provider
        from .email_delivery_webhook_data_provider_message_id import EmailDeliveryWebhookData_providerMessageId
        from .email_delivery_webhook_data_reason import EmailDeliveryWebhookData_reason
        from .email_delivery_webhook_data_sending_domain import EmailDeliveryWebhookData_sendingDomain
        from .email_delivery_webhook_data_status_code import EmailDeliveryWebhookData_statusCode
        from .entity_id import EntityId
        from .message_surface import MessageSurface
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "bounceKind": lambda n : setattr(self, 'bounce_kind', n.get_enum_value(BounceKind)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_object_value(Timestamp)),
            "outboundMessageId": lambda n : setattr(self, 'outbound_message_id', n.get_object_value(EntityId)),
            "provider": lambda n : setattr(self, 'provider', n.get_object_value(EmailDeliveryWebhookData_provider)),
            "providerMessageId": lambda n : setattr(self, 'provider_message_id', n.get_object_value(EmailDeliveryWebhookData_providerMessageId)),
            "reason": lambda n : setattr(self, 'reason', n.get_object_value(EmailDeliveryWebhookData_reason)),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_object_value(EmailDeliveryWebhookData_sendingDomain)),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_enum_value(SendingSourceKind)),
            "statusCode": lambda n : setattr(self, 'status_code', n.get_object_value(EmailDeliveryWebhookData_statusCode)),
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
        writer.write_enum_value("bounceKind", self.bounce_kind)
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_bool_value("captured", self.captured)
        writer.write_object_value("contactId", self.contact_id)
        writer.write_str_value("email", self.email)
        writer.write_object_value("observedAt", self.observed_at)
        writer.write_object_value("outboundMessageId", self.outbound_message_id)
        writer.write_object_value("provider", self.provider)
        writer.write_object_value("providerMessageId", self.provider_message_id)
        writer.write_object_value("reason", self.reason)
        writer.write_object_value("sendingDomain", self.sending_domain)
        writer.write_enum_value("sendingSource", self.sending_source)
        writer.write_object_value("statusCode", self.status_code)
        writer.write_enum_value("surface", self.surface)
        writer.write_additional_data_value(self.additional_data)
    

