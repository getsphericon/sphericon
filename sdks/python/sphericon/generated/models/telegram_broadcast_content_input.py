from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .telegram_broadcast_content_input_channel import TelegramBroadcastContentInput_channel
    from .telegram_button_input import TelegramButtonInput

@dataclass
class TelegramBroadcastContentInput(BackedModel, Parsable):
    """
    Telegram's content of a Broadcast (ADR 0078), the same Message content as a Telegram step. Oncreate an omitted field takes its default (an empty text, no image, no buttons, the link previewon, no unsubscribe button); on update an omitted field keeps its value.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Up to 8 link buttons under the message, one per row, in order. An empty list removes them.
    buttons: Optional[list[TelegramButtonInput]] = None
    # The Channel the content is for: the Broadcast's own, which an update cannot change
    channel: Optional[TelegramBroadcastContentInput_channel] = None
    # An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image.
    image_url: Optional[str] = None
    # Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
    link_preview: Optional[bool] = None
    # The message text in Telegram's HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it.
    text: Optional[str] = None
    # The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out. An empty string removes the button.
    unsubscribe_button: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramBroadcastContentInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramBroadcastContentInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramBroadcastContentInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .telegram_broadcast_content_input_channel import TelegramBroadcastContentInput_channel
        from .telegram_button_input import TelegramButtonInput

        from .telegram_broadcast_content_input_channel import TelegramBroadcastContentInput_channel
        from .telegram_button_input import TelegramButtonInput

        fields: dict[str, Callable[[Any], None]] = {
            "buttons": lambda n : setattr(self, 'buttons', n.get_collection_of_object_values(TelegramButtonInput)),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(TelegramBroadcastContentInput_channel)),
            "imageUrl": lambda n : setattr(self, 'image_url', n.get_str_value()),
            "linkPreview": lambda n : setattr(self, 'link_preview', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "unsubscribeButton": lambda n : setattr(self, 'unsubscribe_button', n.get_str_value()),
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
        writer.write_collection_of_object_values("buttons", self.buttons)
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("imageUrl", self.image_url)
        writer.write_bool_value("linkPreview", self.link_preview)
        writer.write_str_value("text", self.text)
        writer.write_str_value("unsubscribeButton", self.unsubscribe_button)
    

