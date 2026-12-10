from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .confirmation_resource import ConfirmationResource
    from .consent_channel import ConsentChannel
    from .engagement_tracking_consent import EngagementTrackingConsent
    from .suppression_resource import SuppressionResource
    from .unsubscribe_resource import UnsubscribeResource

@dataclass
class DestinationState(AdditionalDataHolder, BackedModel, Parsable):
    """
    Everything the app holds about one Destination, whether or not a Contact holds it: the state the send path acts on
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel of the Destination
    channel: Optional[ConsentChannel] = None
    # The Confirmation the Destination holds; null when it has none
    confirmation: Optional[ConfirmationResource] = None
    # The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
    destination: Optional[str] = None
    # The Engagement tracking consent, `default` where none is recorded
    engagement_tracking: Optional[EngagementTrackingConsent] = None
    # The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
    suppression: Optional[SuppressionResource] = None
    # Every opt-out that stands, by Sending source; empty when there is none
    unsubscribes: Optional[list[UnsubscribeResource]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DestinationState:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DestinationState
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DestinationState()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .confirmation_resource import ConfirmationResource
        from .consent_channel import ConsentChannel
        from .engagement_tracking_consent import EngagementTrackingConsent
        from .suppression_resource import SuppressionResource
        from .unsubscribe_resource import UnsubscribeResource

        from .confirmation_resource import ConfirmationResource
        from .consent_channel import ConsentChannel
        from .engagement_tracking_consent import EngagementTrackingConsent
        from .suppression_resource import SuppressionResource
        from .unsubscribe_resource import UnsubscribeResource

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ConsentChannel)),
            "confirmation": lambda n : setattr(self, 'confirmation', n.get_object_value(ConfirmationResource)),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "engagementTracking": lambda n : setattr(self, 'engagement_tracking', n.get_object_value(EngagementTrackingConsent)),
            "suppression": lambda n : setattr(self, 'suppression', n.get_object_value(SuppressionResource)),
            "unsubscribes": lambda n : setattr(self, 'unsubscribes', n.get_collection_of_object_values(UnsubscribeResource)),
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
        writer.write_object_value("confirmation", self.confirmation)
        writer.write_str_value("destination", self.destination)
        writer.write_object_value("engagementTracking", self.engagement_tracking)
        writer.write_object_value("suppression", self.suppression)
        writer.write_collection_of_object_values("unsubscribes", self.unsubscribes)
        writer.write_additional_data_value(self.additional_data)
    

