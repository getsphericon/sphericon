from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .message_style_input import MessageStyleInput
    from .template_purpose import TemplatePurpose

@dataclass
class CreateTemplateInput(BackedModel, Parsable):
    """
    Request body for creating a template
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
    doc: Optional[list[EmailBlock]] = None
    # Template name
    name: Optional[str] = None
    # The line an inbox shows after the subject; empty for none
    preview_text: Optional[str] = None
    # What the template is for; it cannot be changed afterwards
    purpose: Optional[TemplatePurpose] = None
    # The message's style; without one the template takes the Workspace's Brand kit
    style: Optional[MessageStyleInput] = None
    # Default subject line
    subject: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateTemplateInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateTemplateInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateTemplateInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .message_style_input import MessageStyleInput
        from .template_purpose import TemplatePurpose

        from .email_block import EmailBlock
        from .message_style_input import MessageStyleInput
        from .template_purpose import TemplatePurpose

        fields: dict[str, Callable[[Any], None]] = {
            "doc": lambda n : setattr(self, 'doc', n.get_collection_of_object_values(EmailBlock)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "previewText": lambda n : setattr(self, 'preview_text', n.get_str_value()),
            "purpose": lambda n : setattr(self, 'purpose', n.get_enum_value(TemplatePurpose)),
            "style": lambda n : setattr(self, 'style', n.get_object_value(MessageStyleInput)),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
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
        writer.write_collection_of_object_values("doc", self.doc)
        writer.write_str_value("name", self.name)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_enum_value("purpose", self.purpose)
        writer.write_object_value("style", self.style)
        writer.write_str_value("subject", self.subject)
    

