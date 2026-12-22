from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_channel import EngagementTrackingChannel
    from .engagement_tracking_provenance import EngagementTrackingProvenance
    from .entity_id import EntityId

@dataclass
class EngagementTrackingWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    The data of `email.engagement_tracking_granted`, `email.engagement_tracking_denied` and their `sms.` and `telegram.` siblings
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
    channel: Optional[EngagementTrackingChannel] = None
    # The contactId property
    contact_id: Optional[EntityId] = None
    # The address, the number in E.164 or the Telegram user id
    destination: Optional[str] = None
    # The occurredAt property
    occurred_at: Optional[datetime.datetime] = None
    # Who recorded an Engagement tracking consent: the person on a page reached from a message (page), a member of the Workspace on the Contact card (manual), the customer through the API or an import (imported), or an On-site form's checkbox (onsite_form). A `denied` applies from any of them; only the person lifts one
    provenance: Optional[EngagementTrackingProvenance] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EngagementTrackingWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EngagementTrackingWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EngagementTrackingWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .entity_id import EntityId

        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .entity_id import EntityId

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(EngagementTrackingChannel)),
            "contactId": lambda n : setattr(self, 'contact_id', n.get_object_value(EntityId)),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_datetime_value()),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(EngagementTrackingProvenance)),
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
        writer.write_object_value("contactId", self.contact_id)
        writer.write_str_value("destination", self.destination)
        writer.write_datetime_value("occurredAt", self.occurred_at)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_additional_data_value(self.additional_data)
    

