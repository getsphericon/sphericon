from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_channel import EngagementTrackingChannel
    from .engagement_tracking_leaf_input_kind import EngagementTrackingLeafInput_kind
    from .engagement_tracking_test_input import EngagementTrackingTestInput

@dataclass
class EngagementTrackingLeafInput(BackedModel, Parsable):
    """
    A test of the Contact's Engagement tracking consent on one Channel (ADR 0120), read live asrecorded, whatever the Workspace's default: on email the consent of its email address, on sms ofits phone, on telegram of its own chats, which read `denied` when any is denied, `granted` when ithas one and all are granted, and as none recorded otherwise. A Contact without a Destination onthe Channel has none recorded.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel whose consent is tested
    channel: Optional[EngagementTrackingChannel] = None
    # The kind property
    kind: Optional[EngagementTrackingLeafInput_kind] = None
    # What it asks of the consent
    test: Optional[EngagementTrackingTestInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EngagementTrackingLeafInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EngagementTrackingLeafInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EngagementTrackingLeafInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_leaf_input_kind import EngagementTrackingLeafInput_kind
        from .engagement_tracking_test_input import EngagementTrackingTestInput

        from .engagement_tracking_channel import EngagementTrackingChannel
        from .engagement_tracking_leaf_input_kind import EngagementTrackingLeafInput_kind
        from .engagement_tracking_test_input import EngagementTrackingTestInput

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(EngagementTrackingChannel)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EngagementTrackingLeafInput_kind)),
            "test": lambda n : setattr(self, 'test', n.get_object_value(EngagementTrackingTestInput)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("test", self.test)
    

