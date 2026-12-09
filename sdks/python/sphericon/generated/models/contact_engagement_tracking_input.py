from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_observation_input import EngagementTrackingObservationInput

@dataclass
class ContactEngagementTrackingInput(BackedModel, Parsable):
    """
    The Engagement tracking consent a contact upsert item carries, per Destination of the contact
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The consent of the contact's email address: the item's, else the one the contact has
    email: Optional[EngagementTrackingObservationInput] = None
    # The consent of the contact's phone on SMS: the item's, else the one the contact has
    sms: Optional[EngagementTrackingObservationInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactEngagementTrackingInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactEngagementTrackingInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactEngagementTrackingInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_observation_input import EngagementTrackingObservationInput

        from .engagement_tracking_observation_input import EngagementTrackingObservationInput

        fields: dict[str, Callable[[Any], None]] = {
            "email": lambda n : setattr(self, 'email', n.get_object_value(EngagementTrackingObservationInput)),
            "sms": lambda n : setattr(self, 'sms', n.get_object_value(EngagementTrackingObservationInput)),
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
        writer.write_object_value("email", self.email)
        writer.write_object_value("sms", self.sms)
    

