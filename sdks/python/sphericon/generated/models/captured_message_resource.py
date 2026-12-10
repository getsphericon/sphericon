from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .captured_message_header import CapturedMessageHeader
    from .captured_message_resource_from_name import CapturedMessageResource_fromName
    from .captured_message_surface import CapturedMessageSurface
    from .entity_id import EntityId
    from .sending_source import SendingSource

@dataclass
class CapturedMessageResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A message a Test inbox kept instead of sending it out: what the recipient would have received
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the message was captured
    created_at: Optional[datetime.datetime] = None
    # The From address as it was, not rewritten
    from_: Optional[str] = None
    # The From name; null when the message has none
    from_name: Optional[CapturedMessageResource_fromName] = None
    # True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside
    from_unverified: Optional[bool] = None
    # The header lines the message would carry on the wire, in order
    headers: Optional[list[CapturedMessageHeader]] = None
    # The HTML part
    html: Optional[str] = None
    # Unique identifier
    id: Optional[str] = None
    # The Test inbox (Integration) that captured the message
    integration_id: Optional[str] = None
    # The URLs of the links of the HTML part, tracker links as the recipient would get them
    links: Optional[list[str]] = None
    # The Outbound message of the send; null for a Test send, which records none
    outbound_message_id: Optional[EntityId] = None
    # Normalized (lower-cased) recipient address
    recipient: Optional[str] = None
    # The Sending source of a Broadcast or Automation send; null for a Transactional or Test send
    sending_source: Optional[SendingSource] = None
    # The subject
    subject: Optional[str] = None
    # The surface that asked for the send
    surface: Optional[CapturedMessageSurface] = None
    # The text part
    text: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CapturedMessageResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CapturedMessageResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CapturedMessageResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .captured_message_header import CapturedMessageHeader
        from .captured_message_resource_from_name import CapturedMessageResource_fromName
        from .captured_message_surface import CapturedMessageSurface
        from .entity_id import EntityId
        from .sending_source import SendingSource

        from .captured_message_header import CapturedMessageHeader
        from .captured_message_resource_from_name import CapturedMessageResource_fromName
        from .captured_message_surface import CapturedMessageSurface
        from .entity_id import EntityId
        from .sending_source import SendingSource

        fields: dict[str, Callable[[Any], None]] = {
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(CapturedMessageResource_fromName)),
            "fromUnverified": lambda n : setattr(self, 'from_unverified', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(CapturedMessageHeader)),
            "html": lambda n : setattr(self, 'html', n.get_str_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_str_value()),
            "links": lambda n : setattr(self, 'links', n.get_collection_of_primitive_values(str)),
            "outboundMessageId": lambda n : setattr(self, 'outbound_message_id', n.get_object_value(EntityId)),
            "recipient": lambda n : setattr(self, 'recipient', n.get_str_value()),
            "sendingSource": lambda n : setattr(self, 'sending_source', n.get_object_value(SendingSource)),
            "subject": lambda n : setattr(self, 'subject', n.get_str_value()),
            "surface": lambda n : setattr(self, 'surface', n.get_enum_value(CapturedMessageSurface)),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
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
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("from", self.from_)
        writer.write_object_value("fromName", self.from_name)
        writer.write_bool_value("fromUnverified", self.from_unverified)
        writer.write_collection_of_object_values("headers", self.headers)
        writer.write_str_value("html", self.html)
        writer.write_str_value("id", self.id)
        writer.write_str_value("integrationId", self.integration_id)
        writer.write_collection_of_primitive_values("links", self.links)
        writer.write_object_value("outboundMessageId", self.outbound_message_id)
        writer.write_str_value("recipient", self.recipient)
        writer.write_object_value("sendingSource", self.sending_source)
        writer.write_str_value("subject", self.subject)
        writer.write_enum_value("surface", self.surface)
        writer.write_str_value("text", self.text)
        writer.write_additional_data_value(self.additional_data)
    

