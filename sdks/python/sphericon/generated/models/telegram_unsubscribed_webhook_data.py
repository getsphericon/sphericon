from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .opt_out_via import OptOutVia
    from .telegram_opt_out_webhook_scope import TelegramOptOutWebhookScope
    from .telegram_unsubscribed_webhook_data_email import TelegramUnsubscribedWebhookData_email

@dataclass
class TelegramUnsubscribedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `telegram.unsubscribed`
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
    email: Optional[TelegramUnsubscribedWebhookData_email] = None
    # The integrationId property
    integration_id: Optional[EntityId] = None
    # The Sending source the Telegram user left. Chat and provider stops cover everything.
    scope: Optional[TelegramOptOutWebhookScope] = None
    # How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
    via: Optional[OptOutVia] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramUnsubscribedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramUnsubscribedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramUnsubscribedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .opt_out_via import OptOutVia
        from .telegram_opt_out_webhook_scope import TelegramOptOutWebhookScope
        from .telegram_unsubscribed_webhook_data_email import TelegramUnsubscribedWebhookData_email

        from .entity_id import EntityId
        from .opt_out_via import OptOutVia
        from .telegram_opt_out_webhook_scope import TelegramOptOutWebhookScope
        from .telegram_unsubscribed_webhook_data_email import TelegramUnsubscribedWebhookData_email

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_object_value(EntityId)),
            "broadcastId": lambda n : setattr(self, 'broadcast_id', n.get_object_value(EntityId)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(TelegramUnsubscribedWebhookData_email)),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "scope": lambda n : setattr(self, 'scope', n.get_object_value(TelegramOptOutWebhookScope)),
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
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_object_value("scope", self.scope)
        writer.write_enum_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

