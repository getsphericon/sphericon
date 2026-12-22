from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .suppression_channel import SuppressionChannel
    from .suppression_origin import SuppressionOrigin
    from .suppression_reason import SuppressionReason

@dataclass
class SuppressionWebhookData(AdditionalDataHolder, BackedModel, Parsable):
    """
    An effective transition in the Workspace's Suppression registry.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A Channel a destination can be suppressed on
    channel: Optional[SuppressionChannel] = None
    # Who or what caused this transition.
    origin: Optional[SuppressionOrigin] = None
    # Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
    reason: Optional[SuppressionReason] = None
    # Shared by the addition and lift, including when the lift arrives first.
    suppression_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SuppressionWebhookData:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SuppressionWebhookData
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SuppressionWebhookData()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .suppression_channel import SuppressionChannel
        from .suppression_origin import SuppressionOrigin
        from .suppression_reason import SuppressionReason

        from .suppression_channel import SuppressionChannel
        from .suppression_origin import SuppressionOrigin
        from .suppression_reason import SuppressionReason

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(SuppressionChannel)),
            "origin": lambda n : setattr(self, 'origin', n.get_enum_value(SuppressionOrigin)),
            "reason": lambda n : setattr(self, 'reason', n.get_enum_value(SuppressionReason)),
            "suppressionId": lambda n : setattr(self, 'suppression_id', n.get_str_value()),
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
        writer.write_enum_value("origin", self.origin)
        writer.write_enum_value("reason", self.reason)
        writer.write_str_value("suppressionId", self.suppression_id)
        writer.write_additional_data_value(self.additional_data)
    

