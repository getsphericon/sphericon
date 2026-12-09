from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .channel_consent_confirmation import ChannelConsent_confirmation
    from .channel_consent_opted_out_by import ChannelConsent_optedOutBy
    from .channel_consent_suppression import ChannelConsent_suppression
    from .channel_state import ChannelState
    from .channel_state_channel import ChannelStateChannel
    from .destination_consent_history import DestinationConsentHistory
    from .engagement_tracking_consent import EngagementTrackingConsent
    from .standing_opt_out import StandingOptOut

@dataclass
class ChannelConsent(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Contact's consent on one Channel it has, or had, a Destination on
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel
    channel: Optional[ChannelStateChannel] = None
    # The Destination's Confirmation; null when it holds none
    confirmation: Optional[ChannelConsent_confirmation] = None
    # The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read
    destination: Optional[str] = None
    # The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats
    engagement_tracking: Optional[list[EngagementTrackingConsent]] = None
    # The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact
    history: Optional[list[DestinationConsentHistory]] = None
    # Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive`
    opt_outs: Optional[list[StandingOptOut]] = None
    # The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state
    opted_out_by: Optional[ChannelConsent_optedOutBy] = None
    # The Destination's standing as a Broadcast meets it; `none` on an entry of history only
    state: Optional[ChannelState] = None
    # The Suppression standing on the Destination; null when none stands
    suppression: Optional[ChannelConsent_suppression] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ChannelConsent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ChannelConsent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ChannelConsent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .channel_consent_confirmation import ChannelConsent_confirmation
        from .channel_consent_opted_out_by import ChannelConsent_optedOutBy
        from .channel_consent_suppression import ChannelConsent_suppression
        from .channel_state import ChannelState
        from .channel_state_channel import ChannelStateChannel
        from .destination_consent_history import DestinationConsentHistory
        from .engagement_tracking_consent import EngagementTrackingConsent
        from .standing_opt_out import StandingOptOut

        from .channel_consent_confirmation import ChannelConsent_confirmation
        from .channel_consent_opted_out_by import ChannelConsent_optedOutBy
        from .channel_consent_suppression import ChannelConsent_suppression
        from .channel_state import ChannelState
        from .channel_state_channel import ChannelStateChannel
        from .destination_consent_history import DestinationConsentHistory
        from .engagement_tracking_consent import EngagementTrackingConsent
        from .standing_opt_out import StandingOptOut

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(ChannelStateChannel)),
            "confirmation": lambda n : setattr(self, 'confirmation', n.get_object_value(ChannelConsent_confirmation)),
            "destination": lambda n : setattr(self, 'destination', n.get_str_value()),
            "engagementTracking": lambda n : setattr(self, 'engagement_tracking', n.get_collection_of_object_values(EngagementTrackingConsent)),
            "history": lambda n : setattr(self, 'history', n.get_collection_of_object_values(DestinationConsentHistory)),
            "optOuts": lambda n : setattr(self, 'opt_outs', n.get_collection_of_object_values(StandingOptOut)),
            "optedOutBy": lambda n : setattr(self, 'opted_out_by', n.get_object_value(ChannelConsent_optedOutBy)),
            "state": lambda n : setattr(self, 'state', n.get_enum_value(ChannelState)),
            "suppression": lambda n : setattr(self, 'suppression', n.get_object_value(ChannelConsent_suppression)),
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
        writer.write_collection_of_object_values("engagementTracking", self.engagement_tracking)
        writer.write_collection_of_object_values("history", self.history)
        writer.write_collection_of_object_values("optOuts", self.opt_outs)
        writer.write_object_value("optedOutBy", self.opted_out_by)
        writer.write_enum_value("state", self.state)
        writer.write_object_value("suppression", self.suppression)
        writer.write_additional_data_value(self.additional_data)
    

