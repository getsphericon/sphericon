from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .preview_message_button import PreviewMessageButton
    from .preview_send_verdict import PreviewSendVerdict

@dataclass
class PathPreviewSend(AdditionalDataHolder, BackedModel, Parsable):
    """
    The message and sending verdict a send Step would have.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The buttons property
    buttons: Optional[list[PreviewMessageButton]] = None
    # The deferredUntil property
    deferred_until: Optional[datetime.datetime] = None
    # The html property
    html: Optional[str] = None
    # The imageUrl property
    image_url: Optional[str] = None
    # The reason property
    reason: Optional[str] = None
    # The subject property
    subject: Optional[str] = None
    # The text property
    text: Optional[str] = None
    # The verdict property
    verdict: Optional[PreviewSendVerdict] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> PathPreviewSend:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: PathPreviewSend
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return PathPreviewSend()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .preview_message_button import PreviewMessageButton
        from .preview_send_verdict import PreviewSendVerdict

        from .preview_message_button import PreviewMessageButton
        from .preview_send_verdict import PreviewSendVerdict

        fields: dict[str, Callable[[Any], None]] = {
            "buttons": lambda n : setattr(self, 'buttons', n.get_collection_of_object_values(PreviewMessageButton)),
            "deferredUntil": lambda n : setattr(self, 'deferred_until', n.get_datetime_value()),
            "html": lambda n : setattr(self, 'html', n.get_str_value()),
            "imageUrl": lambda n : setattr(self, 'image_url', n.get_str_value()),
            "reason": lambda n : setattr(self, 'reason', n.get_str_value()),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "verdict": lambda n : setattr(self, 'verdict', n.get_enum_value(PreviewSendVerdict)),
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
        writer.write_datetime_value("deferredUntil", self.deferred_until)
        writer.write_str_value("html", self.html)
        writer.write_str_value("imageUrl", self.image_url)
        writer.write_str_value("reason", self.reason)
        writer.write_str_value("subject", self.subject)
        writer.write_str_value("text", self.text)
        writer.write_enum_value("verdict", self.verdict)
        writer.write_additional_data_value(self.additional_data)
    

