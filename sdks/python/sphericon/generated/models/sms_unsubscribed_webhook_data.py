from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .opt_out_via import OptOutVia
    from .sms_unsubscribed_webhook_data_email import SmsUnsubscribedWebhookData_email

@dataclass
class SmsUnsubscribedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `sms.unsubscribed`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The automationId property
    automation_id: Optional[EntityId] = None
    # The broadcastId property
    broadcast_id: Optional[EntityId] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The email property
    email: Optional[SmsUnsubscribedWebhookData_email] = None
    # The number in E.164
    phone: Optional[str] = None
    # How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
    via: Optional[OptOutVia] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsUnsubscribedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsUnsubscribedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsUnsubscribedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .opt_out_via import OptOutVia
        from .sms_unsubscribed_webhook_data_email import SmsUnsubscribedWebhookData_email

        from .entity_id import EntityId
        from .opt_out_via import OptOutVia
        from .sms_unsubscribed_webhook_data_email import SmsUnsubscribedWebhookData_email

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(SmsUnsubscribedWebhookData_email)),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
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
        writer.write_object_value("broadcastId", self.broadcast_id)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_object_value("email", self.email)
        writer.write_str_value("phone", self.phone)
        writer.write_enum_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

