from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .carried_source_webhook_data import CarriedSourceWebhookData
    from .engagement_tracking_channel import EngagementTrackingChannel
    from .opt_outs_carried_webhook_data_email import OptOutsCarriedWebhookData_email
    from .opt_outs_carried_webhook_data_phone import OptOutsCarriedWebhookData_phone

@dataclass
class OptOutsCarriedWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `contact.opt_outs_carried`
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
    channel: Optional[EngagementTrackingChannel] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    contact_id: Optional[str] = None
    # The Contact's new address, on email
    email: Optional[OptOutsCarriedWebhookData_email] = None
    # The observedAt property
    observed_at: Optional[datetime.datetime] = None
    # The Contact's new number, on sms
    phone: Optional[OptOutsCarriedWebhookData_phone] = None
    # The Sending sources whose Unsubscribes were carried to the new destination
    sources: Optional[list[CarriedSourceWebhookData]] = None
    # How they came: `address_change`
    via: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> OptOutsCarriedWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: OptOutsCarriedWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return OptOutsCarriedWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .carried_source_webhook_data import CarriedSourceWebhookData
        from .engagement_tracking_channel import EngagementTrackingChannel
        from .opt_outs_carried_webhook_data_email import OptOutsCarriedWebhookData_email
        from .opt_outs_carried_webhook_data_phone import OptOutsCarriedWebhookData_phone

        from .carried_source_webhook_data import CarriedSourceWebhookData
        from .engagement_tracking_channel import EngagementTrackingChannel
        from .opt_outs_carried_webhook_data_email import OptOutsCarriedWebhookData_email
        from .opt_outs_carried_webhook_data_phone import OptOutsCarriedWebhookData_phone

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(EngagementTrackingChannel)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "email": lambda n : setattr(self, 'email', n.get_object_value(OptOutsCarriedWebhookData_email)),
            "observedAt": lambda n : setattr(self, 'observed_at', n.get_datetime_value()),
            "phone": lambda n : setattr(self, 'phone', n.get_object_value(OptOutsCarriedWebhookData_phone)),
            "sources": lambda n : setattr(self, 'sources', n.get_collection_of_object_values(CarriedSourceWebhookData)),
            "via": lambda n : setattr(self, 'via', n.get_str_value()),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("contactId", self.contact_id)
        writer.write_object_value("email", self.email)
        writer.write_datetime_value("observedAt", self.observed_at)
        writer.write_object_value("phone", self.phone)
        writer.write_collection_of_object_values("sources", self.sources)
        writer.write_str_value("via", self.via)
        writer.write_additional_data_value(self.additional_data)
    

