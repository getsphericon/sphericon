from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .email_step_input_type import EmailStepInput_type
    from .entity_id import EntityId
    from .message_style_input import MessageStyleInput

@dataclass
class EmailStepInput(BackedModel, Parsable):
    """
    A Step that sends an email, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document, style or preview text refuses the whole save, naming the Step and every reason. Null is as omitted: a Step with nothing written yet.
    doc: Optional[list[EmailBlock]] = None
    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The Integration the Step sends through, of the email Channel; null or omitted is the Channel's default
    integration_id: Optional[EntityId] = None
    # The line an inbox shows after the subject; empty for none
    preview_text: Optional[str] = None
    # The message's style. A Step is written whole: one written without a style takes the Workspace's Brand kit's as it is at that save
    style: Optional[MessageStyleInput] = None
    # Email subject
    subject: Optional[str] = None
    # The type property
    type: Optional[EmailStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .email_step_input_type import EmailStepInput_type
        from .entity_id import EntityId
        from .message_style_input import MessageStyleInput

        from .email_block import EmailBlock
        from .email_step_input_type import EmailStepInput_type
        from .entity_id import EntityId
        from .message_style_input import MessageStyleInput

        fields: dict[str, Callable[[Any], None]] = {
            "doc": lambda n : setattr(self, 'doc', n.get_collection_of_object_values(EmailBlock)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "previewText": lambda n : setattr(self, 'preview_text', n.get_str_value()),
            "style": lambda n : setattr(self, 'style', n.get_object_value(MessageStyleInput)),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EmailStepInput_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_object_value("style", self.style)
        writer.write_str_value("subject", self.subject)
        writer.write_enum_value("type", self.type)
    

