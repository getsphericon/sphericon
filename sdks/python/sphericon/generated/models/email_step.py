from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .email_block import EmailBlock
    from .email_step_type import EmailStep_type
    from .entity_id import EntityId
    from .message_style import MessageStyle

@dataclass
class EmailStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that sends an email through the Integration it names
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Email body as HTML, the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null. Binds the Contact's fields plus `event.action` and `event.properties`: the Event the Enrollment began on (the one a Rule fired on, when a Rule enrolled), copied when it began; empty when no Event began it
    body: Optional[str] = None
    # The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written
    doc: Optional[list[EmailBlock]] = None
    # The Step's id
    id: Optional[UUID] = None
    # The Integration the Step sends through, of the email Channel; null is the Channel's default. Each send step names its own, so one automation may send through several (ADR 0081).
    integration_id: Optional[EntityId] = None
    # The line an inbox shows after the subject; empty for none
    preview_text: Optional[str] = None
    # The message's style, copied from the Brand kit when the Step was written without one
    style: Optional[MessageStyle] = None
    # Email subject
    subject: Optional[str] = None
    # The type property
    type: Optional[EmailStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EmailStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EmailStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EmailStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_block import EmailBlock
        from .email_step_type import EmailStep_type
        from .entity_id import EntityId
        from .message_style import MessageStyle

        from .email_block import EmailBlock
        from .email_step_type import EmailStep_type
        from .entity_id import EntityId
        from .message_style import MessageStyle

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "doc": lambda n : setattr(self, 'doc', n.get_collection_of_object_values(EmailBlock)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "previewText": lambda n : setattr(self, 'preview_text', n.get_str_value()),
            "style": lambda n : setattr(self, 'style', n.get_object_value(MessageStyle)),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(EmailStep_type)),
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
        writer.write_str_value("body", self.body)
        writer.write_collection_of_object_values("doc", self.doc)
        writer.write_uuid_value("id", self.id)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_str_value("previewText", self.preview_text)
        writer.write_object_value("style", self.style)
        writer.write_str_value("subject", self.subject)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

