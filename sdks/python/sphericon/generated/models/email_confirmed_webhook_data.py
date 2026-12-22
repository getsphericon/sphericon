from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .confirmation_provenance import ConfirmationProvenance
    from .email_confirmed_webhook_data_brand import EmailConfirmedWebhookData_brand
    from .email_confirmed_webhook_data_ip import EmailConfirmedWebhookData_ip
    from .email_confirmed_webhook_data_source import EmailConfirmedWebhookData_source
    from .email_confirmed_webhook_data_wording import EmailConfirmedWebhookData_wording
    from .entity_id import EntityId

@dataclass
class EmailConfirmedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `email.confirmed` (ADR 0013)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The brand the person agreed to hear from, on an imported Confirmation
    brand: Optional[EmailConfirmedWebhookData_brand] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # The confirmed address
    email: Optional[str] = None
    # The confirming client's address, on a double opt-in
    ip: Optional[EmailConfirmedWebhookData_ip] = None
    # How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact's previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
    provenance: Optional[ConfirmationProvenance] = None
    # Where the consent was collected, on an imported Confirmation
    source: Optional[EmailConfirmedWebhookData_source] = None
    # The wording the person was shown, on an imported Confirmation
    wording: Optional[EmailConfirmedWebhookData_wording] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailConfirmedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailConfirmedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailConfirmedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .confirmation_provenance import ConfirmationProvenance
        from .email_confirmed_webhook_data_brand import EmailConfirmedWebhookData_brand
        from .email_confirmed_webhook_data_ip import EmailConfirmedWebhookData_ip
        from .email_confirmed_webhook_data_source import EmailConfirmedWebhookData_source
        from .email_confirmed_webhook_data_wording import EmailConfirmedWebhookData_wording
        from .entity_id import EntityId

        from .confirmation_provenance import ConfirmationProvenance
        from .email_confirmed_webhook_data_brand import EmailConfirmedWebhookData_brand
        from .email_confirmed_webhook_data_ip import EmailConfirmedWebhookData_ip
        from .email_confirmed_webhook_data_source import EmailConfirmedWebhookData_source
        from .email_confirmed_webhook_data_wording import EmailConfirmedWebhookData_wording
        from .entity_id import EntityId

        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_object_value(EmailConfirmedWebhookData_brand)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "email": lambda n : setattr(self, 'email', n.get_str_value()),
            "ip": lambda n : setattr(self, 'ip', n.get_object_value(EmailConfirmedWebhookData_ip)),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(ConfirmationProvenance)),
            "source": lambda n : setattr(self, 'source', n.get_object_value(EmailConfirmedWebhookData_source)),
            "wording": lambda n : setattr(self, 'wording', n.get_object_value(EmailConfirmedWebhookData_wording)),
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
        writer.write_object_value("brand", self.brand)
        writer.write_object_value("contactId", self.contact_id)
        writer.write_str_value("email", self.email)
        writer.write_object_value("ip", self.ip)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_object_value("source", self.source)
        writer.write_object_value("wording", self.wording)
        writer.write_additional_data_value(self.additional_data)
    

