from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_channel import EngagementTrackingChannel
    from .engagement_tracking_decision import EngagementTrackingDecision
    from .engagement_tracking_provenance import EngagementTrackingProvenance
    from .engagement_tracking_reading import EngagementTrackingReading
    from .timestamp import Timestamp

@dataclass
class EngagementTrackingConsent(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Engagement tracking consent of one Destination on one Channel (ADR 0120)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
    captured_grant: Optional[bool] = None
    # The Channel
    channel: Optional[EngagementTrackingChannel] = None
    # Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
    destination: Optional[str] = None
    # Whether the Destination's opens and clicks are tracked: what the consent says, else the Workspace's default
    effective: Optional[EngagementTrackingDecision] = None
    # Who recorded the consent; null while none is recorded
    provenance: Optional[EngagementTrackingProvenance] = None
    # The consent recorded, or `default` where none is
    state: Optional[EngagementTrackingReading] = None
    # When the consent last changed; null while none is recorded
    updated_at: Optional[Timestamp] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EngagementTrackingConsent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EngagementTrackingConsent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EngagementTrackingConsent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_decision import EngagementTrackingDecision
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .engagement_tracking_reading import EngagementTrackingReading
        from .timestamp import Timestamp

        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_decision import EngagementTrackingDecision
        from .engagement_tracking_provenance import EngagementTrackingProvenance
        from .engagement_tracking_reading import EngagementTrackingReading
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "capturedGrant": lambda n : setattr(self, 'captured_grant', n.get_bool_value()),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(EngagementTrackingChannel)),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "effective": lambda n : setattr(self, 'effective', n.get_enum_value(EngagementTrackingDecision)),
            "provenance": lambda n : setattr(self, 'provenance', n.get_enum_value(EngagementTrackingProvenance)),
            "state": lambda n : setattr(self, 'state', n.get_enum_value(EngagementTrackingReading)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_object_value(Timestamp)),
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
        writer.write_bool_value("capturedGrant", self.captured_grant)
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("destination", self.destination)
        writer.write_enum_value("effective", self.effective)
        writer.write_enum_value("provenance", self.provenance)
        writer.write_enum_value("state", self.state)
        writer.write_object_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

