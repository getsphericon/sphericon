from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .message_style_input import MessageStyleInput

@dataclass
class LintEmailInput(BackedModel, Parsable):
    """
    The message to lint
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The email's document: BlockNote's `Block[]` restricted to the Email blocks, as the JSONSchema `email_schema` returns describes it. It is checked and rendered to HTML with the styleand the preview text as a save would, then linted. A document or a style that cannot berendered is an error finding with the reason.
    doc: Optional[list[EmailBlock]] = None
    # The sender email address the message goes out with (a Broadcast's `fromEmail`, else itsintegration's), checked as a sender: a no-reply address is a warning. Leave it out for aTemplate, whose sender is chosen when it is sent.
    from_email: Optional[str] = None
    # The preview text: the line an inbox shows after the subject, with Liquid merge tags. The bodycarries it as its first, hidden element, which the lint reads as the preheader
    preview_text: Optional[str] = None
    # The message's style. Left out, the Workspace's Brand kit's: what a save without one takes
    style: Optional[MessageStyleInput] = None
    # Subject line, with Liquid merge tags
    subject: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> LintEmailInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: LintEmailInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return LintEmailInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .message_style_input import MessageStyleInput

        from .email_block import EmailBlock
        from .message_style_input import MessageStyleInput

        fields: dict[str, Callable[[Any], None]] = {
            "doc": lambda n : setattr(self, 'doc', n.get_collection_of_object_values(EmailBlock)),
            "fromEmail": lambda n : setattr(self, 'from_email', n.get_str_value()),
            "previewText": lambda n : setattr(self, 'preview_text', n.get_str_value()),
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
        writer.write_str_value("fromEmail", self.from_email)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_object_value("style", self.style)
        writer.write_str_value("subject", self.subject)
    

