from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .telegram_button import TelegramButton
    from .telegram_step_type import TelegramStep_type

@dataclass
class TelegramStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that sends a Telegram message through the Integration it names
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The link buttons under the message, one per row, in order
    buttons: Optional[list[TelegramButton]] = None
    # The Step's id
    id: Optional[UUID] = None
    # The https image sent with the message; empty for a text message
    image_url: Optional[str] = None
    # The Integration the Step sends through, of the Telegram Channel; null is the Channel's default
    integration_id: Optional[EntityId] = None
    # Whether a link in the text unfolds a preview; no effect with an image
    link_preview: Optional[bool] = None
    # The message: Telegram's HTML subset (b, strong, i, em, u, ins, s, strike, del, a with an http(s) href, code, pre, tg-spoiler, blockquote) with Liquid merge tags, whose values are escaped. With an image, its caption.
    text: Optional[str] = None
    # The type property
    type: Optional[TelegramStep_type] = None
    # The label of an unsubscribe button under the message; empty for none
    unsubscribe_button: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TelegramStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TelegramStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TelegramStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .telegram_button import TelegramButton
        from .telegram_step_type import TelegramStep_type

        from .entity_id import EntityId
        from .telegram_button import TelegramButton
        from .telegram_step_type import TelegramStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "buttons": lambda n : setattr(self, 'buttons', n.get_collection_of_object_values(TelegramButton)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "imageUrl": lambda n : setattr(self, 'image_url', n.get_str_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "linkPreview": lambda n : setattr(self, 'link_preview', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(TelegramStep_type)),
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
        writer.write_additional_data_value(self.additional_data)
    

