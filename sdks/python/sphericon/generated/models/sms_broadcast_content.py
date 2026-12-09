from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sms_broadcast_content_channel import SmsBroadcastContent_channel

@dataclass
class SmsBroadcastContent(AdditionalDataHolder, BackedModel, Parsable):
    """
    SMS's content of a Broadcast as stored
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel the content is for
    channel: Optional[SmsBroadcastContent_channel] = None
    # Whether each link of the text goes out as a short tracked link
    link_tracking: Optional[bool] = None
    # The text, plain, with Liquid merge tags
    text: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsBroadcastContent:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsBroadcastContent
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsBroadcastContent()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sms_broadcast_content_channel import SmsBroadcastContent_channel

        from .sms_broadcast_content_channel import SmsBroadcastContent_channel

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(SmsBroadcastContent_channel)),
            "linkTracking": lambda n : setattr(self, 'link_tracking', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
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
        writer.write_bool_value("linkTracking", self.link_tracking)
        writer.write_str_value("text", self.text)
        writer.write_additional_data_value(self.additional_data)
    

