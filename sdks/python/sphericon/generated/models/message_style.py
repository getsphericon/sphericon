from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class MessageStyle(AdditionalDataHolder, BackedModel, Parsable):
    """
    The style of an email message (ADR 0218): its colors, fonts and button radius, the Brand kit'smessage fields copied when the message is authored and changed for that message alone, held tothe Brand kit's rules. A write without one takes the Workspace's Brand kit. Every field isrequired.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Color of buttons and links, `#rrggbb`
    accent_color: Optional[str] = None
    # Color behind the message, `#rrggbb`
    background_color: Optional[str] = None
    # Font of body text: a CSS font-family list of web-safe families
    body_font: Optional[str] = None
    # Corner radius of a button in pixels, 0 to 32
    button_radius: Optional[int] = None
    # Color of the text on a button, `#rrggbb`
    button_text_color: Optional[str] = None
    # Font of headings: a CSS font-family list of web-safe families
    heading_font: Optional[str] = None
    # Color of text, `#rrggbb`
    text_color: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MessageStyle:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MessageStyle
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MessageStyle()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "accentColor": lambda n : setattr(self, 'accent_color', n.get_str_value()),
            "backgroundColor": lambda n : setattr(self, 'background_color', n.get_str_value()),
            "bodyFont": lambda n : setattr(self, 'body_font', n.get_str_value()),
            "buttonRadius": lambda n : setattr(self, 'button_radius', n.get_int_value()),
            "buttonTextColor": lambda n : setattr(self, 'button_text_color', n.get_str_value()),
            "headingFont": lambda n : setattr(self, 'heading_font', n.get_str_value()),
            "textColor": lambda n : setattr(self, 'text_color', n.get_str_value()),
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
        writer.write_str_value("accentColor", self.accent_color)
        writer.write_str_value("backgroundColor", self.background_color)
        writer.write_str_value("bodyFont", self.body_font)
        writer.write_int_value("buttonRadius", self.button_radius)
        writer.write_str_value("buttonTextColor", self.button_text_color)
        writer.write_str_value("headingFont", self.heading_font)
        writer.write_str_value("textColor", self.text_color)
        writer.write_additional_data_value(self.additional_data)
    

