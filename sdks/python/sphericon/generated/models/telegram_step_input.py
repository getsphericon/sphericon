from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .telegram_button_input import TelegramButtonInput
    from .telegram_step_input_type import TelegramStepInput_type

@dataclass
class TelegramStepInput(BackedModel, Parsable):
    """
    A Step that sends a Telegram message, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Up to 8 link buttons under the message, one per row, in order.
    buttons: Optional[list[TelegramButtonInput]] = None
    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # An https image sent with the message; the text becomes its caption. Omitted or empty for a text message.
    image_url: Optional[str] = None
    # The Integration the Step sends through, of the Telegram Channel; null or omitted is the Channel's default
    integration_id: Optional[EntityId] = None
    # Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
    link_preview: Optional[bool] = None
    # The message, as on a stored Telegram Step. Up to 4096 characters as written, or 1024 with an image (its caption): publishing a longer one is refused.
    text: Optional[str] = None
    # The type property
    type: Optional[TelegramStepInput_type] = None
    # The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out; empty or omitted adds no button.
    unsubscribe_button: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .telegram_button_input import TelegramButtonInput
        from .telegram_step_input_type import TelegramStepInput_type

        from .entity_id import EntityId
        from .telegram_button_input import TelegramButtonInput
        from .telegram_step_input_type import TelegramStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "buttons": lambda n : setattr(self, 'buttons', n.get_collection_of_object_values(TelegramButtonInput)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "imageUrl": lambda n : setattr(self, 'image_url', n.get_str_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "linkPreview": lambda n : setattr(self, 'link_preview', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(TelegramStepInput_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_str_value("imageUrl", self.image_url)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_bool_value("linkPreview", self.link_preview)
        writer.write_str_value("text", self.text)
        writer.write_enum_value("type", self.type)
        writer.write_str_value("unsubscribeButton", self.unsubscribe_button)
    

