from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .confirmation_provenance import ConfirmationProvenance
    from .entity_id import EntityId
    from .sms_confirmed_webhook_data_brand import SmsConfirmedWebhookData_brand
    from .sms_confirmed_webhook_data_lifted_refusal import SmsConfirmedWebhookData_liftedRefusal
    from .sms_confirmed_webhook_data_source import SmsConfirmedWebhookData_source
    from .sms_confirmed_webhook_data_wording import SmsConfirmedWebhookData_wording

@dataclass
class SmsConfirmedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `sms.confirmed` (ADR 0077)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The brand the person agreed to hear from, on an imported Confirmation
    brand: Optional[SmsConfirmedWebhookData_brand] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # Whether a keyword Confirmation also lifted an SMS opt-out. Null for imported and earlier proof.
    lifted_refusal: Optional[SmsConfirmedWebhookData_liftedRefusal] = None
    # The confirmed number in E.164
    phone: Optional[str] = None
    # How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact's previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
    provenance: Optional[ConfirmationProvenance] = None
    # Where the consent was collected, on an imported Confirmation
    source: Optional[SmsConfirmedWebhookData_source] = None
    # The wording the person was shown, on an imported Confirmation
    wording: Optional[SmsConfirmedWebhookData_wording] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsConfirmedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsConfirmedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsConfirmedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .confirmation_provenance import ConfirmationProvenance
        from .entity_id import EntityId
        from .sms_confirmed_webhook_data_brand import SmsConfirmedWebhookData_brand
        from .sms_confirmed_webhook_data_lifted_refusal import SmsConfirmedWebhookData_liftedRefusal
        from .sms_confirmed_webhook_data_source import SmsConfirmedWebhookData_source
        from .sms_confirmed_webhook_data_wording import SmsConfirmedWebhookData_wording

        from .confirmation_provenance import ConfirmationProvenance
        from .entity_id import EntityId
        from .sms_confirmed_webhook_data_brand import SmsConfirmedWebhookData_brand
        from .sms_confirmed_webhook_data_lifted_refusal import SmsConfirmedWebhookData_liftedRefusal
        from .sms_confirmed_webhook_data_source import SmsConfirmedWebhookData_source
        from .sms_confirmed_webhook_data_wording import SmsConfirmedWebhookData_wording

        fields: dict[str, Callable[[Any], None]] = {
            "brand": lambda n : setattr(self, 'brand', n.get_object_value(SmsConfirmedWebhookData_brand)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "liftedRefusal": lambda n : setattr(self, 'lifted_refusal', n.get_object_value(SmsConfirmedWebhookData_liftedRefusal)),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(ConfirmationProvenance)),
            "source": lambda n : setattr(self, 'source', n.get_object_value(SmsConfirmedWebhookData_source)),
            "wording": lambda n : setattr(self, 'wording', n.get_object_value(SmsConfirmedWebhookData_wording)),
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
        writer.write_object_value("liftedRefusal", self.lifted_refusal)
        writer.write_str_value("phone", self.phone)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_object_value("source", self.source)
        writer.write_object_value("wording", self.wording)
        writer.write_additional_data_value(self.additional_data)
    

