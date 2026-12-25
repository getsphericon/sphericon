from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .lint_finding import LintFinding
    from .timestamp import Timestamp

@dataclass
class BrandKitResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Workspace's Brand kit (ADR 0040): its colors, fonts, logo, website, button style and footer (the paragraphs a new message starts with, ADR 0255).It sets the style a message starts with (ADR 0218): a message written without a `style` takesits colors, fonts and button style.Its values are copied into a message when the message is authored, so saving it never changes amessage already written. A Workspace that has not saved one has the defaults and `saved` false.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Brand color of buttons and links, `#rrggbb`
    accent_color: Optional[str] = None
    # Color of the message background, `#rrggbb`
    background_color: Optional[str] = None
    # Font of body text: a CSS font-family list of web-safe families
    body_font: Optional[str] = None
    # Corner radius of a button in pixels, 0 to 32
    button_radius: Optional[int] = None
    # Color of the text on a button, `#rrggbb`
    button_text_color: Optional[str] = None
    # The default footer, in the Instance's language: what `footer` is while none is set, and what a save restores it to
    default_footer: Optional[list[EmailBlock]] = None
    # The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message's `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country's layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none
    footer: Optional[list[EmailBlock]] = None
    # The lint's warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save
    footer_warnings: Optional[list[LintFinding]] = None
    # Font of headings: a CSS font-family list of web-safe families
    heading_font: Optional[str] = None
    # Address (http or https) of the logo image; empty for none
    logo_url: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1
    revision: Optional[int] = None
    # False until the Brand kit is first saved; the values are then the defaults
    saved: Optional[bool] = None
    # Color of text, `#rrggbb`
    text_color: Optional[str] = None
    # When the Brand kit was last saved; null while it is not saved
    updated_at: Optional[Timestamp] = None
    # Address (https) of the business's website, where the starter Templates' buttons link; empty for none. Link a message there rather than to a placeholder
    website_url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BrandKitResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BrandKitResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BrandKitResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .lint_finding import LintFinding
        from .timestamp import Timestamp

        from .email_block import EmailBlock
        from .lint_finding import LintFinding
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "accentColor": lambda n : setattr(self, 'accent_color', n.get_str_value()),
            "backgroundColor": lambda n : setattr(self, 'background_color', n.get_str_value()),
            "bodyFont": lambda n : setattr(self, 'body_font', n.get_str_value()),
            "buttonRadius": lambda n : setattr(self, 'button_radius', n.get_int_value()),
            "buttonTextColor": lambda n : setattr(self, 'button_text_color', n.get_str_value()),
            "defaultFooter": lambda n : setattr(self, 'default_footer', n.get_collection_of_object_values(EmailBlock)),
            "footer": lambda n : setattr(self, 'footer', n.get_collection_of_object_values(EmailBlock)),
            "footerWarnings": lambda n : setattr(self, 'footer_warnings', n.get_collection_of_object_values(LintFinding)),
            "headingFont": lambda n : setattr(self, 'heading_font', n.get_str_value()),
            "logoUrl": lambda n : setattr(self, 'logo_url', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "saved": lambda n : setattr(self, 'saved', n.get_bool_value()),
            "textColor": lambda n : setattr(self, 'text_color', n.get_str_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_object_value(Timestamp)),
            "websiteUrl": lambda n : setattr(self, 'website_url', n.get_str_value()),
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
        writer.write_collection_of_object_values("defaultFooter", self.default_footer)
        writer.write_collection_of_object_values("footer", self.footer)
        writer.write_collection_of_object_values("footerWarnings", self.footer_warnings)
        writer.write_str_value("headingFont", self.heading_font)
        writer.write_str_value("logoUrl", self.logo_url)
        writer.write_int_value("revision", self.revision)
        writer.write_bool_value("saved", self.saved)
        writer.write_str_value("textColor", self.text_color)
        writer.write_object_value("updatedAt", self.updated_at)
        writer.write_str_value("websiteUrl", self.website_url)
        writer.write_additional_data_value(self.additional_data)
    

