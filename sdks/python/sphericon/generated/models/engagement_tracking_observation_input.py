from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_state import EngagementTrackingState
    from .timestamp import Timestamp

@dataclass
class EngagementTrackingObservationInput(BackedModel, Parsable):
    """
    One Engagement tracking observation of a contact's Destination
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
    occurred_at: Optional[Timestamp] = None
    # Whether the person agreed to have their opens and clicks tracked, or refused
    state: Optional[EngagementTrackingState] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EngagementTrackingObservationInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EngagementTrackingObservationInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EngagementTrackingObservationInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_state import EngagementTrackingState
        from .timestamp import Timestamp

        from .engagement_tracking_state import EngagementTrackingState
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "occurredAt": lambda n : setattr(self, 'occurred_at', n.get_object_value(Timestamp)),
            "state": lambda n : setattr(self, 'state', n.get_enum_value(EngagementTrackingState)),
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
        writer.write_object_value("occurredAt", self.occurred_at)
        writer.write_enum_value("state", self.state)
    

