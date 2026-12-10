from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_address import EmailAddress
    from .email_block import EmailBlock
    from .email_broadcast_content_input_channel import EmailBroadcastContentInput_channel
    from .email_broadcast_content_input_from_name import EmailBroadcastContentInput_fromName
    from .message_style_input import MessageStyleInput

@dataclass
class EmailBroadcastContentInput(BackedModel, Parsable):
    """
    Email's content of a Broadcast (ADR 0078). On create an omitted field takes its default; onupdate an omitted field keeps its value and null clears it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel the content is for: the Broadcast's own, which an update cannot change
    channel: Optional[EmailBroadcastContentInput_channel] = None
    # The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. Omitted on update keeps the stored one.
    doc: Optional[list[EmailBlock]] = None
    # Sender email address: a new value must be on a verified Sending domain of the workspace, or the write is a 400. An unchanged one is not re-checked, so a draft whose domain lost verification stays editable. Null or omitted on create means the integration's default, null on update goes back to it.
    from_email: Optional[EmailAddress] = None
    # Sender display name; null or omitted on create means the integration's default, null on update goes back to it
    from_name: Optional[EmailBroadcastContentInput_fromName] = None
    # The line an inbox shows after the subject; empty for none. Omitted on create is none, on update keeps the stored one.
    preview_text: Optional[str] = None
    # The message's style; omitted on create takes the Workspace's Brand kit, on update keeps the stored one
    style: Optional[MessageStyleInput] = None
    # Email subject line
    subject: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailBroadcastContentInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailBroadcastContentInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailBroadcastContentInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_address import EmailAddress
        from .email_block import EmailBlock
        from .email_broadcast_content_input_channel import EmailBroadcastContentInput_channel
        from .email_broadcast_content_input_from_name import EmailBroadcastContentInput_fromName
        from .message_style_input import MessageStyleInput

        from .email_address import EmailAddress
        from .email_block import EmailBlock
        from .email_broadcast_content_input_channel import EmailBroadcastContentInput_channel
        from .email_broadcast_content_input_from_name import EmailBroadcastContentInput_fromName
        from .message_style_input import MessageStyleInput

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(EmailBroadcastContentInput_channel)),
            "doc": lambda n : setattr(self, 'doc', n.get_collection_of_object_values(EmailBlock)),
            "fromEmail": lambda n : setattr(self, 'from_email', n.get_object_value(EmailAddress)),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(EmailBroadcastContentInput_fromName)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_collection_of_object_values("doc", self.doc)
        writer.write_object_value("fromEmail", self.from_email)
        writer.write_object_value("fromName", self.from_name)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_object_value("style", self.style)
        writer.write_str_value("subject", self.subject)
    

