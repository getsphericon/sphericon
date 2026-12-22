from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_unsubscribed_webhook_data_provider_message_id import EmailUnsubscribedWebhookData_providerMessageId
    from .email_unsubscribed_webhook_data_sending_domain import EmailUnsubscribedWebhookData_sendingDomain
    from .email_unsubscribed_webhook_data_url import EmailUnsubscribedWebhookData_url
    from .entity_id import EntityId
    from .message_surface import MessageSurface
    from .opt_out_via import OptOutVia
    from .sending_source_kind import SendingSourceKind
    from .timestamp import Timestamp
    from .webhook_automation_step import WebhookAutomationStep

@dataclass
class EmailUnsubscribedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `email.unsubscribed`: an email's data, which names the Topic when the address left one (ADR 0276). `sendingSource` is then `topic`, and `broadcastId` and `automationId` go on naming the message whose link was used, when there was one
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Automation the email came from; null for any other email
    automation_id: Optional[EntityId] = None
    # The Automation message's version and Step; null for any other email
    automation_step: Optional[WebhookAutomationStep] = None
    # The Broadcast the email came from; null for any other email
    broadcast_id: Optional[EntityId] = None
    # Whether the email went to a sender that delivers nowhere outside (a Test inbox)
    captured: Optional[bool] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # The address the email went to
    email: Optional[str] = None
    # Whether software, not the person, opened or clicked
    machine: Optional[bool] = None
    # When the provider or the tracker observed it; null when it was not observed apart from the event
    observed_at: Optional[Timestamp] = None
    # The Message the event is about
    outbound_message_id: Optional[EntityId] = None
    # The provider's id of the message
    provider_message_id: Optional[EmailUnsubscribedWebhookData_providerMessageId] = None
    # The Sending domain the email was sent from
    sending_domain: Optional[EmailUnsubscribedWebhookData_sendingDomain] = None
    # The kind of the Sending source the email was sent under
    sending_source: Optional[SendingSourceKind] = None
    # The surface that sent the email
    surface: Optional[MessageSurface] = None
    # The Topic of a `topic` Sending source; null on every other kind
    topic_id: Optional[EntityId] = None
    # The link of a click; null for any other event
    url: Optional[EmailUnsubscribedWebhookData_url] = None
    # How the person unsubscribed, on `email.unsubscribed`; null on every other event
    via: Optional[OptOutVia] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailUnsubscribedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailUnsubscribedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailUnsubscribedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_unsubscribed_webhook_data_provider_message_id import EmailUnsubscribedWebhookData_providerMessageId
        from .email_unsubscribed_webhook_data_sending_domain import EmailUnsubscribedWebhookData_sendingDomain
        from .email_unsubscribed_webhook_data_url import EmailUnsubscribedWebhookData_url
        from .entity_id import EntityId
        from .message_surface import MessageSurface
        from .opt_out_via import OptOutVia
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp
        from .webhook_automation_step import WebhookAutomationStep

        from .email_unsubscribed_webhook_data_provider_message_id import EmailUnsubscribedWebhookData_providerMessageId
        from .email_unsubscribed_webhook_data_sending_domain import EmailUnsubscribedWebhookData_sendingDomain
        from .email_unsubscribed_webhook_data_url import EmailUnsubscribedWebhookData_url
        from .entity_id import EntityId
        from .message_surface import MessageSurface
        from .opt_out_via import OptOutVia
        from .sending_source_kind import SendingSourceKind
        from .timestamp import Timestamp
        from .webhook_automation_step import WebhookAutomationStep

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "automationStep": lambda n : setattr(self, 'automation_step', n.get_object_value(WebhookAutomationStep)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "machine": lambda n : setattr(self, 'machine', n.get_bool_value()),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_object_value(Timestamp)),
            "outboundMessageId": lambda n : setattr(self, 'outbound_message_id', n.get_object_value(EntityId)),
            "providerMessageId": lambda n : setattr(self, 'provider_message_id', n.get_object_value(EmailUnsubscribedWebhookData_providerMessageId)),
            "sendingDomain": lambda n : setattr(self, 'sending_domain', n.get_object_value(EmailUnsubscribedWebhookData_sendingDomain)),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_enum_value(SendingSourceKind)),
            "surface": lambda n : setattr(self, 'surface', n.get_enum_value(MessageSurface)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
            "url": lambda n : setattr(self, 'url', n.get_object_value(EmailUnsubscribedWebhookData_url)),
            "via": lambda n : setattr(self, 'via', n.get_enum_value(OptOutVia)),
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
        writer.write_object_value("contactId", self.contact_id)
        writer.write_str_value("email", self.email)
        writer.write_bool_value("machine", self.machine)
        writer.write_object_value("observedAt", self.observed_at)
        writer.write_object_value("outboundMessageId", self.outbound_message_id)
        writer.write_object_value("providerMessageId", self.provider_message_id)
        writer.write_object_value("sendingDomain", self.sending_domain)
        writer.write_enum_value("sendingSource", self.sending_source)
        writer.write_enum_value("surface", self.surface)
        writer.write_object_value("topicId", self.topic_id)
        writer.write_object_value("url", self.url)
        writer.write_enum_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

